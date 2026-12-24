import json

import os
import re
import sys
from copy import deepcopy
from http.client import HTTPException
from pathlib import Path
from time import perf_counter
from urllib.error import HTTPError, URLError
from urllib.request import HTTPRedirectHandler, Request, build_opener

import jsonpatch


class NoRedirect(HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        return None


def local_dataset(opener, base_url, token):
    request = Request(f"{base_url}/search", headers={"Authorization": f"Bearer {token}"})
    try:
        with opener.open(request, timeout=30) as response:
            items = json.load(response)
    except (URLError, OSError, HTTPException, ValueError):
        sys.exit("Could not discover a local dataset for chat eval. Check the local Orchestrator.")

    for item in items:
        if item["type"] == "dataset" and item["status"] == "PUBLISHED":
            return item
    sys.exit("No published dataset found for chat eval. Run make seed-local first.")


def run_case(opener, url, token, case, context):
    context = deepcopy(context)
    history = []
    for index, turn in enumerate(case["turns"], start=1):
        print(f"\n[{case['name']}:{index}] {turn['message']}")
        request = Request(
            url,
            data=json.dumps(
                {
                    "message": turn["message"],
                    "history": history,
                    "context": context,
                    "is_dirty": context["kind"] == "draft",
                }
            ).encode(),
            headers={
                "Authorization": f"Bearer {token}",
                "Accept": "application/json",
                "Content-Type": "application/json",
            },
        )
        start = perf_counter()
        try:
            with opener.open(request, timeout=120) as response:
                status = response.status
                body = response.read()
        except HTTPError as error:
            with error:
                print(f"  HTTP {error.code} ({perf_counter() - start:.2f}s)")
            return "request error"
        except (URLError, OSError, HTTPException) as error:
            reason = error.reason if isinstance(error, URLError) else error
            kind = "timeout" if isinstance(reason, TimeoutError) else "connection error"
            print(f"  {kind} ({perf_counter() - start:.2f}s)")
            return "request error"

        print(f"  HTTP {status} ({perf_counter() - start:.2f}s)")
        if status != 200:
            return "request error"
        try:
            result = json.loads(body)
        except ValueError:
            print("  Invalid JSON response")
            return "request error"

        try:
            reply = check_turn(result, turn, context)
        except ValueError as error:
            print(f"  FAIL: {error}")
            return "failed checks"

        history.extend(
            [
                {"role": "user", "content": turn["message"]},
                {"role": "assistant", "content": reply},
            ]
        )
        print("  Checks passed")
    return "passed checks"


def check_turn(result, turn, context):
    if not isinstance(result, dict):
        raise ValueError("expected a JSON object")
    reply = result.get("message")
    if not isinstance(reply, str) or not reply.strip():
        raise ValueError("missing assistant reply")

    print(f"  Reply: {reply}")
    if "patch" in result:
        print(f"  Patch: {json.dumps(result['patch'], ensure_ascii=False)}")
    for item in turn.get("review", []):
        print(f"  Review: {item}")

    if reply_contains_patch(reply):
        raise ValueError("assistant reply contains raw patch JSON")

    clarification = result.get("clarification")
    expected_clarification = turn.get("expect_clarification")
    if expected_clarification is not None and (clarification is not None) != expected_clarification:
        expected = "a structured clarification" if expected_clarification else "no clarification"
        raise ValueError(f"expected {expected}")
    if clarification is not None:
        if "patch" in result:
            raise ValueError("clarification response also contains a patch")
        options = clarification.get("options") if isinstance(clarification, dict) else None
        if not isinstance(options, list) or not 1 <= len(options) <= 3:
            raise ValueError("clarification must contain one to three options")
        labels = [option.get("label") for option in options if isinstance(option, dict)]
        if len(labels) != len(options) or any(not isinstance(label, str) or not label.strip() for label in labels):
            raise ValueError("clarification options must have nonempty labels")
        if len(set(labels)) != len(labels):
            raise ValueError("clarification option labels must be distinct")
        if sum(option.get("recommended") is True for option in options) > 1:
            raise ValueError("clarification can recommend at most one option")
        print(f"  Clarification options: {labels}")
        return reply

    expected_patch = turn.get("expected_patch")
    if expected_patch is None:
        if "patch" in result:
            raise ValueError("expected a reply without a patch")
        return reply

    patch = result.get("patch")
    if not isinstance(patch, list) or not patch:
        raise ValueError("expected a nonempty patch")

    draft = context["draft"]
    expected = jsonpatch.apply_patch(draft, expected_patch)
    try:
        actual = jsonpatch.apply_patch(draft, patch)
    except (jsonpatch.JsonPatchException, jsonpatch.JsonPointerException, TypeError) as error:
        raise ValueError(f"could not apply returned patch: {error}") from error
    if actual != expected:
        print(f"  Expected changes: {json.dumps(expected_patch, ensure_ascii=False)}")
        raise ValueError("patched draft does not match the expected draft")
    if turn.get("apply", False):
        context["draft"] = actual
    return reply


def reply_contains_patch(reply):
    blocks = re.finditer(r"(?ms)^[ \t]*(`{3,}|~{3,})[^\n]*\n(.*?)^[ \t]*\1[ \t]*$", reply)
    for candidate in [reply, *(block[2] for block in blocks)]:
        try:
            operations = json.loads(candidate)
        except ValueError:
            continue
        if isinstance(operations, dict):
            operations = operations.get("patch")
        if isinstance(operations, list) and operations and all(
            isinstance(operation, dict)
            and operation.get("op") in ("add", "remove", "replace", "move", "copy", "test")
            and isinstance(operation.get("path"), str)
            for operation in operations
        ):
            return True
    return False


def main():
    try:
        credentials = json.load(sys.stdin)
    except ValueError:
        sys.exit("Could not read the local admin token. Check AAI and make get-dev-token.")
    token = credentials.get("access_token") if isinstance(credentials, dict) else None
    if not isinstance(token, str) or not token.strip():
        sys.exit("No local admin token returned. Check AAI and make get-dev-token.")

    base_url = "http://host.docker.internal:33000/v1"
    suite = json.loads(Path(__file__).with_name("cases.json").read_text(encoding="utf-8"))
    selected = os.environ.get("EVAL_CASE")
    cases = [case for case in suite["cases"] if not selected or case["name"] == selected]
    if not cases:
        sys.exit(f"Unknown eval case: {selected}")

    print(f"Backoffice chat eval: {os.environ.get('EVAL_LABEL', 'unlabeled')}")
    opener = build_opener(NoRedirect())
    dataset = local_dataset(opener, base_url, token)
    # Use a real dataset only to resolve its owning group. Eval snapshots stay synthetic.
    for context in suite["contexts"].values():
        if context["kind"] == "draft":
            context.update(resource_id=dataset["resource_id"], version_id=dataset["version_id"])
        else:
            context["version"].update(resource_id=dataset["resource_id"], id=dataset["version_id"])

    counts = {"passed checks": 0, "failed checks": 0, "request error": 0}
    for case in cases:
        outcome = run_case(opener, f"{base_url}/chat/backoffice", token, case, suite["contexts"][case["context"]])
        counts[outcome] += 1

    print(
        f"\nCases: {counts['passed checks']} passed automated checks, "
        f"{counts['failed checks']} failed checks, {counts['request error']} request errors."
    )
    return int(bool(counts["failed checks"] or counts["request error"]))


if __name__ == "__main__":
    sys.exit(main())
