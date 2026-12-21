import json
import sys
from pathlib import Path
from urllib.error import HTTPError, URLError
from urllib.parse import urlencode
from urllib.request import Request, urlopen

API_URL = "http://host.docker.internal:33000/v1"
FIXTURES = Path(__file__).with_suffix(".json")
STATUSES = "PUBLISHED,DRAFT,SUBMITTED,REJECTED,ARCHIVED"


class SeedError(Exception):
    pass


class Catalog:
    def __init__(self, token):
        self.token = token

    def request(self, path, *, method="GET", query=None, body=None):
        url = API_URL + path
        if query:
            url += "?" + urlencode(query)
        headers = {"Authorization": f"Bearer {self.token}"}
        data = None
        if body is not None:
            headers["Content-Type"] = "application/json"
            data = json.dumps(body).encode()
        try:
            with urlopen(
                Request(url, data=data, headers=headers, method=method), timeout=30
            ) as response:
                return json.load(response)
        except HTTPError as error:
            with error:
                try:
                    problem = json.load(error)
                    detail = problem.get("detail") or problem.get("title", "")
                    if problem.get("target"):
                        detail = f"{problem['target']}: {detail}"
                except (ValueError, AttributeError):
                    detail = ""
            raise SeedError(
                f"{method} {path}: HTTP {error.code} {detail}".rstrip()
            ) from None
        except (URLError, TimeoutError, ValueError):
            raise SeedError(
                f"{method} {path}: no usable response; check local stack and rerun"
            ) from None

    def ensure(self, path, label, matches, body):
        found = unique(label, matches)
        if found is not None:
            print(f"Skipped {label}: already exists")
            return found["id"]
        created = self.request(path, method="POST", body=body)
        print(f"Created {label}")
        return created["id"]

    def versions(self, group_id):
        results = self.request(
            "/search", query={"groupId": group_id, "versioningStatus": STATUSES}
        )
        versions = {}
        for result in results:
            kind = result["type"]
            detail = self.request(
                f"/resources/{kind}/{result['resource_id']}/versions/{result['version_id']}"
            )
            for identifier in detail["metadata"].get(identifier_field(kind), []):
                if identifier["type"] == "local-dev-seed":
                    versions.setdefault(identifier["value"], []).append(detail)
        return versions


def unique(label, matches):
    matches = list(matches)
    if len(matches) > 1:
        raise SeedError(
            f"multiple matches for {label}; resolve duplicates before retrying"
        )
    return matches[0] if matches else None


def identifier_field(kind):
    return "persistent_identifiers" if kind == "dataset" else "identifiers"


def matches_payload(expected, actual):
    if isinstance(expected, dict):
        return isinstance(actual, dict) and all(
            key in actual and matches_payload(value, actual[key])
            for key, value in expected.items()
        )
    if isinstance(expected, list):
        return (
            isinstance(actual, list)
            and len(expected) == len(actual)
            and all(
                matches_payload(left, right) for left, right in zip(expected, actual)
            )
        )
    return expected == actual


def seed_resource(
    catalog, group_path, resource, versions, provider_id, contact_id, category_id
):
    kind = resource["resource_type"]
    relation = "providers" if kind == "dataset" else "creators"
    metadata = {
        **resource["metadata"],
        relation: [provider_id],
        "contact_points": [contact_id],
        "categories": [category_id],
    }
    key = metadata[identifier_field(kind)][0]["value"]
    label = metadata["title" if kind == "dataset" else "name"]
    if len({version["resource_id"] for version in versions}) > 1:
        raise SeedError(
            f"multiple resources use seed identifier {key}; resolve duplicates before retrying"
        )

    if not versions:
        created = catalog.request(
            f"{group_path}/resources",
            method="POST",
            body={"resource_type": kind, "metadata": metadata},
        )
        print(f"Created {label}")
        path = f"/resources/{kind}/{created['id']}/versions"
        version = unique(
            f"{label} draft",
            (v for v in catalog.request(path) if v["status"] == "DRAFT"),
        )
        if version is None:
            raise SeedError(f"{label}: newly created draft was not found")
    elif any(
        version["status"] in {"PUBLISHED", "ARCHIVED", "REJECTED"}
        for version in versions
    ):
        print(f"Skipped {label}: already exists")
        return
    else:
        version = unique(f"{label} unfinished version", versions)
        if version is None:
            raise SeedError(f"{label}: unfinished version was not found")
        expected = {
            **metadata,
            relation: [{"id": provider_id}],
            "categories": [{"id": category_id}],
        }
        if version["revision"] != 1 or not matches_payload(
            expected, version["metadata"]
        ):
            raise SeedError(f"{label}: unfinished version changed; left untouched")
        path = f"/resources/{kind}/{version['resource_id']}/versions"

    if version["status"] == "DRAFT":
        catalog.request(f"{path}/{version['id']}/submit", method="POST")
    catalog.request(f"{path}/{version['id']}/publish", method="POST")
    print(f"Published {label}")


def seed(catalog, fixtures):
    concept = unique(
        fixtures["concept"],
        (
            row
            for row in catalog.request("/concepts")
            if row["name"].casefold() == fixtures["concept"].casefold()
        ),
    )
    if concept is None:
        raise SeedError(
            f"missing catalog concept {fixtures['concept']}; check local stack"
        )

    group = fixtures["group"]
    groups = catalog.request("/groups", query={"conceptId": concept["id"]})
    group_id = catalog.ensure(
        "/groups",
        group["name"],
        (row for row in groups if row["name"] == group["name"]),
        {**group, "concept_id": concept["id"]},
    )
    group_path = f"/groups/{group_id}"
    categories = catalog.request(f"{group_path}/categories")
    category_ids = {
        name: catalog.ensure(
            f"{group_path}/categories",
            name,
            (
                row
                for row in categories
                if row["name"].casefold() == name.casefold()
                and not row.get("parent_category_id")
            ),
            {"name": name},
        )
        for name in fixtures["categories"]
    }

    provider = fixtures["provider"]
    provider_id = catalog.ensure(
        "/organizations",
        provider["name"],
        (
            row
            for row in catalog.request("/organizations")
            if any(
                matches_payload(provider["identifiers"][0], identifier)
                for identifier in row["identifiers"]
            )
        ),
        provider,
    )
    contact = fixtures["contact_point"]
    contacts = catalog.request("/contact-points", query=contact)
    contact_id = catalog.ensure(
        "/contact-points",
        contact["email"],
        (
            row
            for row in contacts
            if row["email"].casefold() == contact["email"].casefold()
        ),
        contact,
    )

    versions = catalog.versions(group_id)
    for resource in fixtures["resources"]:
        key = resource["metadata"][identifier_field(resource["resource_type"])][0][
            "value"
        ]
        seed_resource(
            catalog,
            group_path,
            resource,
            versions.get(key, []),
            provider_id,
            contact_id,
            category_ids[resource["category"]],
        )


def main():
    try:
        token = json.load(sys.stdin).get("access_token")
        if not token:
            raise SeedError("no local admin token; check AAI and make get-dev-token")
        seed(Catalog(token), json.loads(FIXTURES.read_text()))
    except (AttributeError, json.JSONDecodeError):
        print(
            "Seed failed: could not read JSON from local admin token or fixtures",
            file=sys.stderr,
        )
        return 1
    except SeedError as error:
        print(f"Seed failed: {error}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
