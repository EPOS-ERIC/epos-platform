import unittest
from typing import Any
from uuid import uuid4

from auth import get_token, register_user
from client import SCHEMA, OrchestratorClient
from fixtures import admin_client, assert_problem, create_group


def parameter(
    name: str = "value", kind: str = "STRING", **fields: Any
) -> dict[str, Any]:
    result = {
        "kind": kind,
        "position": 0,
        "name": name,
        "label": name,
        "required": False,
        "read_only": False,
        "location": "QUERY",
        "explode": False,
    }
    if kind not in ("BOOLEAN", "DATETIME", "TEMPLATE"):
        result["multiple_values"] = False
    result.update(fields)
    if kind in ("STRING", "INTEGER", "FLOAT") and "default" in result:
        if result["default"] is not None and not isinstance(result["default"], list):
            result["default"] = [result["default"]]
    return result


def child(name: str = "value", kind: str = "STRING", **fields: Any) -> dict[str, Any]:
    result = parameter(name, kind, **fields)
    for field in ("location", "explode", "multiple_values"):
        result.pop(field, None)
    return result


def bbox_parameters(position: int = 0) -> list[dict[str, Any]]:
    return [
        parameter("west", "FLOAT", position=position, role="MIN_LON"),
        parameter("south", "FLOAT", position=position + 1, role="MIN_LAT"),
        parameter("east", "INTEGER", position=position + 2, role="MAX_LON"),
        parameter("north", "INTEGER", position=position + 3, role="MAX_LAT"),
    ]


def web_distribution(
    parameters: list[dict[str, Any]] | None = None,
    **service: Any,
) -> dict[str, Any]:
    return {
        "title": "prepared-service",
        "description": "Synthetic preparation contract",
        "type": "WEB_SERVICE",
        "web_service": {
            "template_url": "https://provider.invalid/query",
            "method": "GET",
            "type": "HTTP",
            "format": "application/json",
            "parameters": parameters or [],
            **service,
        },
    }


def coordinate(name: str, role: str, **fields: Any) -> dict[str, Any]:
    return parameter(
        name, "FLOAT", role=role, required=True, **{"default": 0.0, **fields}
    )


def dynamic_distribution(
    parameters: list[dict[str, Any]], **configuration: Any
) -> dict[str, Any]:
    return web_distribution(parameters, type="DYNAMIC", **configuration)


def wfs_distribution(**configuration: Any) -> dict[str, Any]:
    return {
        "type": "WEB_SERVICE",
        "title": "WFS",
        "description": "Synthetic WFS contract",
        "web_service": {
            "type": "WFS",
            "get_feature_template_url": "https://provider.invalid/ows",
            "version": "2.0.0",
            "feature_types": ["example:faults", "example:quakes"],
            "default_feature_type": "example:faults",
            "format": "GEOJSON",
            "parameters": [],
            **configuration,
        },
    }


class DistributionContractTestCase(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        cls.orchestrator = admin_client()

    def create_draft(
        self,
        distributions: list[dict[str, Any]],
    ) -> dict[str, Any]:
        group_id = create_group(self.orchestrator, f"prepare-{uuid4().hex}")
        response = self.orchestrator.post(
            "/groups/{groupId}/resources",
            groupId=group_id,
            json={
                "resource_type": "dataset",
                "metadata": {
                    "title": f"prepare-{uuid4().hex}",
                    "description": "Synthetic preparation contract",
                    "distributions": distributions,
                },
            },
        )
        self.assertEqual(response.status_code, 201)
        resource_id = response.json()["id"]
        return self.details(resource_id, self.version(resource_id, "DRAFT")["id"])

    def version(self, resource_id: str, status: str) -> dict[str, Any]:
        response = self.orchestrator.get(
            "/resources/{resourceType}/{id}/versions",
            resourceType="dataset",
            id=resource_id,
        )
        self.assertEqual(response.status_code, 200)
        matches = [item for item in response.json() if item["status"] == status]
        self.assertEqual(len(matches), 1)
        return matches[0]

    def details(self, resource_id: str, version_id: str) -> dict[str, Any]:
        response = self.orchestrator.get(
            "/resources/{resourceType}/{id}/versions/{versionId}",
            resourceType="dataset",
            id=resource_id,
            versionId=version_id,
        )
        self.assertEqual(response.status_code, 200)
        return response.json()

    def replace_response(self, detail: dict[str, Any], metadata: dict[str, Any]) -> Any:
        return self.orchestrator.put(
            "/resources/{id}/versions/{versionId}/draft",
            id=detail["resource_id"],
            versionId=detail["id"],
            json={
                "resource_type": "dataset",
                "revision": detail["revision"],
                "metadata": metadata,
            },
        )

    def transition(self, detail: dict[str, Any], action: str, **kwargs: Any) -> None:
        response = self.orchestrator.post(
            "/resources/{resourceType}/{id}/versions/{versionId}/" + action,
            resourceType="dataset",
            id=detail["resource_id"],
            versionId=detail["id"],
            **kwargs,
        )
        self.assertEqual(response.status_code, 200)

    def prepare_response(
        self,
        distribution: dict[str, Any],
        values: dict[str, Any] | None = None,
        *,
        fields: dict[str, Any] | None = None,
        orchestrator: OrchestratorClient | None = None,
        **kwargs: Any,
    ) -> Any:
        return (orchestrator or self.orchestrator).post(
            "/distributions/{distributionId}/prepare",
            distributionId=distribution["id"],
            json={
                "type": (distribution.get("web_service") or {}).get("type", "HTTP"),
                "parameters": [
                    {"id": key, "value": value} for key, value in (values or {}).items()
                ],
                **(fields or {}),
            },
            **kwargs,
        )

    def prepare(self, distribution: dict[str, Any], **kwargs: Any) -> dict[str, Any]:
        response = self.prepare_response(distribution, **kwargs)
        self.assertEqual(response.status_code, 200)
        self.assertEqual(response.headers.get("Cache-Control"), "no-store")
        self.assertEqual(
            response.headers["Content-Type"].split(";")[0], "application/json"
        )
        result = response.json()
        self.assertEqual(set(result), {"method", "url", "headers", "body"})
        return result

    def assert_prepare_problem(
        self,
        response: Any,
        status: int = 400,
        code: str = "validation_failed",
        *,
        target: str | None = None,
        secrets: tuple[str, ...] = (),
    ) -> dict[str, Any]:
        problem = assert_problem(self, response, status, code)
        self.assertEqual(
            response.headers["Content-Type"].split(";")[0], "application/problem+json"
        )
        self.assertTrue(problem.get("instance"))
        self.assertTrue(problem.get("detail"))
        self.assertNotIn("upstream_response", problem)
        self.assertNotIn("retrieval_id", problem)
        if target is not None:
            self.assertTrue(problem.get("target", "").startswith(target), problem)
        for text in ("rpc error", "dial tcp", "SQLSTATE", *secrets):
            self.assertNotIn(text, problem["detail"])
        return problem

    def create_user(self, label: str) -> tuple[OrchestratorClient, str]:
        credentials = register_user(
            name="Preparation",
            surname=label,
            email=f"prepare-{uuid4().hex}@example.org",
            password=uuid4().hex,
        )
        orchestrator = OrchestratorClient(
            SCHEMA,
            self.orchestrator.base_url,
            get_token(username=credentials.username, password=credentials.password),
        )
        response = orchestrator.get("/users/{id}", id="self")
        self.assertEqual(response.status_code, 200)
        return orchestrator, response.json()["id"]
