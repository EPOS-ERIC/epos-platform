import os
import unittest
from typing import Any

from auth import get_token, register_user
from client import SCHEMA, OrchestratorClient


def admin_client() -> OrchestratorClient:
    return OrchestratorClient(
        SCHEMA,
        os.getenv("ORCHESTRATOR_API_URL", "http://localhost:32000/v1"),
        get_token(),
    )


def create_user(
    *, name: str, surname: str, email: str, password: str
) -> tuple[OrchestratorClient, str]:
    credentials = register_user(
        name=name, surname=surname, email=email, password=password
    )
    client = OrchestratorClient(
        SCHEMA,
        os.getenv("ORCHESTRATOR_API_URL", "http://localhost:32000/v1"),
        get_token(username=credentials.username, password=credentials.password),
    )
    response = client.get("/users/{id}", id="self")
    if response.status_code != 200:
        raise AssertionError(f"self profile returned {response.status_code}, want 200")
    return client, response.json()["id"]


def assert_problem(
    test_case: unittest.TestCase,
    response: Any,
    status: int,
    code: str,
) -> dict[str, Any]:
    test_case.assertEqual(response.status_code, status)
    problem = response.json()
    test_case.assertEqual(problem["status"], status)
    test_case.assertEqual(problem["type"], code)
    return problem


def concept_id(orchestrator: OrchestratorClient, name: str) -> str:
    response = orchestrator.get("/concepts")
    if response.status_code != 200:
        raise AssertionError(f"listing concepts returned {response.status_code}: {response.text}")
    for concept in response.json():
        if concept["name"].casefold() == name.casefold():
            return concept["id"]
    raise AssertionError(f"concept {name!r} not found")


def create_group(
    orchestrator: OrchestratorClient,
    name: str,
    concept: str = "DATA",
) -> str:
    response = orchestrator.post(
        "/groups",
        json={"name": name, "concept_id": concept_id(orchestrator, concept)},
    )
    if response.status_code != 201:
        raise AssertionError(
            f"group creation returned {response.status_code}, want 201: {response.text}"
        )
    return response.json()["id"]


def create_organization(orchestrator: OrchestratorClient, suffix: str) -> dict[str, Any]:
    payload = {
        "name": f"Contract Organization {suffix}",
        "address": {
            "street": "Via di Vigna Murata 605",
            "locality": "Rome",
            "postal_code": "00143",
            "country": "IT",
        },
        "identifiers": [{"type": "pic", "value": f"contract-{suffix}"}],
        "parents": [],
    }
    response = orchestrator.post("/organizations", json=payload)
    if response.status_code != 201:
        raise AssertionError(f"organization creation returned {response.status_code}, want 201")
    return response.json()


def create_contact_point(orchestrator: OrchestratorClient, suffix: str) -> dict[str, Any]:
    response = orchestrator.post(
        "/contact-points", json={"email": f"contract-{suffix}@example.org"}
    )
    if response.status_code != 201:
        raise AssertionError(f"contact point creation returned {response.status_code}, want 201")
    return response.json()
