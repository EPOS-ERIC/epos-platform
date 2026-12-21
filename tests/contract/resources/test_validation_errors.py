import os
import unittest
from typing import Any
from uuid import uuid4

from auth import get_token, register_user
from client import SCHEMA, OrchestratorClient
from fixtures import assert_problem, create_group, concept_id


class ValidationErrorsContractTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        cls.orchestrator = OrchestratorClient(
            SCHEMA,
            os.getenv("ORCHESTRATOR_API_URL", "http://localhost:32000/v1"),
            get_token(),
        )

    def create_user(self, suffix: str) -> tuple[OrchestratorClient, str]:
        credentials = register_user(
            name="Validation",
            surname=f"User {suffix}",
            email=f"validation-{uuid4().hex}@example.org",
            password=uuid4().hex,
        )
        client = OrchestratorClient(
            SCHEMA,
            os.getenv("ORCHESTRATOR_API_URL", "http://localhost:32000/v1"),
            get_token(
                username=credentials.username,
                password=credentials.password,
            ),
        )
        profile = client.get("/users/{id}", id="self")
        self.assertEqual(profile.status_code, 200)
        return client, profile.json()["id"]

    def accept_membership(self, client: OrchestratorClient, group_id: str) -> str:
        requested = client.post(
            "/groups/{groupId}/membership-requests",
            groupId=group_id,
            json={"roles": []},
        )
        self.assertEqual(requested.status_code, 201)
        user_id = requested.json()["user"]["id"]

        accepted = self.orchestrator.post(
            "/groups/{groupId}/memberships/{userId}/{decision}",
            groupId=group_id,
            userId=user_id,
            decision="accept",
        )
        self.assertEqual(accepted.status_code, 200)
        self.assertEqual(accepted.json()["status"], "ACTIVE")
        return user_id

    def create_category(self, group_id: str, suffix: str) -> str:
        response = self.orchestrator.post(
            "/groups/{groupId}/categories",
            groupId=group_id,
            json={"name": f"validation-category-{suffix}"},
        )
        self.assertEqual(response.status_code, 201)
        return response.json()["id"]

    def get_version(self, resource_id: str, status: str) -> dict[str, Any]:
        response = self.orchestrator.get(
            "/resources/{resourceType}/{id}/versions",
            resourceType="dataset",
            id=resource_id,
        )
        self.assertEqual(response.status_code, 200)
        matches = [
            version for version in response.json() if version["status"] == status
        ]
        self.assertEqual(len(matches), 1)
        return matches[0]

    def create_draft(self, group_id: str, suffix: str) -> tuple[str, dict[str, Any]]:
        response = self.orchestrator.post(
            "/groups/{groupId}/resources",
            groupId=group_id,
            json={
                "resource_type": "dataset",
                "metadata": {
                    "title": f"validation-draft-{suffix}",
                    "description": "Validation draft description",
                },
            },
        )
        self.assertEqual(response.status_code, 201)
        resource_id = response.json()["id"]
        return resource_id, self.get_version(resource_id, "DRAFT")

    def create_submitted_version(self, group_id: str, suffix: str) -> tuple[str, str]:
        resource_id, draft = self.create_draft(group_id, f"submitted-{suffix}")
        submitted = self.orchestrator.post(
            "/resources/{resourceType}/{id}/versions/{versionId}/submit",
            resourceType="dataset",
            id=resource_id,
            versionId=draft["id"],
        )
        self.assertEqual(submitted.status_code, 200)
        submitted_version = self.get_version(resource_id, "SUBMITTED")
        return resource_id, submitted_version["id"]

    def assert_bad_request(self, response: Any) -> None:
        assert_problem(self, response, 400, "validation_failed")

    def assert_unsupported_media_type(self, response: Any) -> None:
        assert_problem(self, response, 415, "unsupported_media_type")

    def test_dataset_source_date_order(self) -> None:
        """Reject reversed source dates on create and replacement; previously both were accepted."""
        suffix = uuid4().hex
        group_id = create_group(self.orchestrator, f"source-dates-{suffix}")
        early = "2024-01-01T00:00:00Z"
        late = "2024-01-02T00:00:00Z"
        cases = (
            ("earlier", {"created": early, "updated": late}, True),
            ("equal", {"created": early, "updated": early}, True),
            ("created only", {"created": early}, True),
            ("updated only", {"updated": late}, True),
            ("missing", {}, True),
            ("reversed", {"created": late, "updated": early}, False),
        )
        resource_id, draft = self.create_draft(group_id, suffix)
        for name, dates, valid in cases:
            with self.subTest(case=name):
                metadata = {
                    "title": f"source-dates-{suffix}-{name}",
                    "description": "Dataset source date validation",
                    **dates,
                }
                created = self.orchestrator.post(
                    "/groups/{groupId}/resources",
                    groupId=group_id,
                    json={"resource_type": "dataset", "metadata": metadata},
                )
                replaced = self.orchestrator.put(
                    "/resources/{id}/versions/{versionId}/draft",
                    id=resource_id,
                    versionId=draft["id"],
                    json={
                        "resource_type": "dataset",
                        "revision": draft["revision"],
                        "metadata": metadata,
                    },
                )
                if valid:
                    self.assertEqual(created.status_code, 201)
                    self.assertEqual(replaced.status_code, 200)
                    draft = self.get_version(resource_id, "DRAFT")
                else:
                    for response in (created, replaced):
                        problem = assert_problem(self, response, 400, "validation_failed")
                        self.assertEqual(problem["target"], "metadata.updated")

    def test_request_shape_validation(self) -> None:
        """Verify representative JSON body and path validation errors."""

        suffix = uuid4().hex
        group_id = create_group(self.orchestrator, f"validation-{suffix}")
        membership_group_id = create_group(self.orchestrator, f"membership-{suffix}")
        category_id = self.create_category(group_id, suffix)
        ordinary, ordinary_id = self.create_user(suffix)
        self.assertEqual(self.accept_membership(ordinary, group_id), ordinary_id)
        draft_resource_id, draft = self.create_draft(group_id, suffix)
        submitted_resource_id, submitted_version_id = self.create_submitted_version(
            group_id,
            suffix,
        )
        for field in ("spatial_resolution_in_meters", "temporal_resolution"):
            with self.subTest(operation="createResource", case=f"negative {field}"):
                self.assert_bad_request(
                    self.orchestrator.post(
                        "/groups/{groupId}/resources",
                        groupId=group_id,
                        json={
                            "resource_type": "dataset",
                            "metadata": {
                                "title": "Invalid resolution",
                                "description": "Negative resolution must be rejected",
                                field: -1,
                            },
                        },
                    )
                )
        foreign_category_id = self.create_category(
            membership_group_id, f"foreign-{suffix}"
        )
        with self.subTest(operation="createResource", case="foreign dataset category"):
            self.assert_bad_request(
                self.orchestrator.post(
                    "/groups/{groupId}/resources",
                    groupId=group_id,
                    json={
                        "resource_type": "dataset",
                        "metadata": {
                            "title": "Invalid category",
                            "description": "Category must belong to dataset group",
                            "categories": [foreign_category_id],
                        },
                    },
                )
            )

        with self.subTest(operation="createGroup", case="wrong media type"):
            self.assert_unsupported_media_type(
                self.orchestrator.post(
                    "/groups",
                    data="name=invalid",
                    headers={"Content-Type": "text/plain"},
                )
            )
        with self.subTest(operation="createGroup", case="missing field"):
            self.assert_bad_request(
                self.orchestrator.post(
                    "/groups", json={"concept_id": concept_id(self.orchestrator, "Data")}
                )
            )
        with self.subTest(operation="createGroup", case="unknown field"):
            self.assert_bad_request(
                self.orchestrator.post(
                    "/groups",
                    json={
                        "name": f"validation-unknown-{suffix}",
                        "concept_id": concept_id(self.orchestrator, "Data"),
                        "unexpected": True,
                    },
                )
            )
        with self.subTest(operation="createGroup", case="blank name"):
            self.assert_bad_request(
                self.orchestrator.post(
                    "/groups",
                    json={"name": " ", "concept_id": concept_id(self.orchestrator, "Data")},
                )
            )
        with self.subTest(operation="createGroup", case="invalid concept UUID"):
            self.assert_bad_request(
                self.orchestrator.post(
                    "/groups",
                    json={
                        "name": f"validation-enum-{suffix}",
                        "concept_id": "INVALID",
                    },
                )
            )

        with self.subTest(operation="createGroupCategory", case="malformed UUID"):
            self.assert_bad_request(
                self.orchestrator.post(
                    "/groups/{groupId}/categories",
                    groupId="not-a-uuid",
                    json={"name": f"validation-path-{suffix}"},
                )
            )
        with self.subTest(operation="createGroupCategory", case="missing field"):
            self.assert_bad_request(
                self.orchestrator.post(
                    "/groups/{groupId}/categories",
                    groupId=group_id,
                    json={},
                )
            )
        with self.subTest(operation="createGroupCategory", case="unknown field"):
            self.assert_bad_request(
                self.orchestrator.post(
                    "/groups/{groupId}/categories",
                    groupId=group_id,
                    json={
                        "name": f"validation-unknown-category-{suffix}",
                        "unexpected": True,
                    },
                )
            )
        with self.subTest(operation="createGroupCategory", case="blank name"):
            self.assert_bad_request(
                self.orchestrator.post(
                    "/groups/{groupId}/categories",
                    groupId=group_id,
                    json={"name": " "},
                )
            )

        with self.subTest(operation="replaceGroupCategory", case="missing field"):
            self.assert_bad_request(
                self.orchestrator.put(
                    "/groups/{groupId}/categories/{categoryId}",
                    groupId=group_id,
                    categoryId=category_id,
                    json={"name": f"validation-replace-{suffix}"},
                )
            )
        with self.subTest(operation="replaceGroupCategory", case="blank name"):
            self.assert_bad_request(
                self.orchestrator.put(
                    "/groups/{groupId}/categories/{categoryId}",
                    groupId=group_id,
                    categoryId=category_id,
                    json={"name": " ", "parent_category_id": None},
                )
            )

        with self.subTest(operation="createOrganization", case="unknown field"):
            self.assert_bad_request(
                self.orchestrator.post(
                    "/organizations",
                    json={"name": f"validation-org-{suffix}", "unexpected": True},
                )
            )
        with self.subTest(operation="createOrganization", case="blank name"):
            self.assert_bad_request(
                self.orchestrator.post("/organizations", json={"name": " "})
            )
        with self.subTest(operation="createOrganization", case="invalid email"):
            self.assert_bad_request(
                self.orchestrator.post(
                    "/organizations",
                    json={
                        "name": f"validation-email-{suffix}",
                        "email": "not-an-email",
                    },
                )
            )
        with self.subTest(operation="createOrganization", case="invalid URI"):
            self.assert_bad_request(
                self.orchestrator.post(
                    "/organizations",
                    json={
                        "name": f"validation-uri-{suffix}",
                        "page_url": "not a uri",
                    },
                )
            )
        with self.subTest(operation="createOrganization", case="malformed UUID"):
            self.assert_bad_request(
                self.orchestrator.post(
                    "/organizations",
                    json={
                        "name": f"validation-parent-{suffix}",
                        "parents": ["not-a-uuid"],
                    },
                )
            )

        with self.subTest(operation="createContactPoint", case="missing field"):
            self.assert_bad_request(
                self.orchestrator.post(
                    "/contact-points",
                    json={},
                )
            )
        with self.subTest(operation="createContactPoint", case="unknown field"):
            self.assert_bad_request(
                self.orchestrator.post(
                    "/contact-points",
                    json={
                        "email": f"unknown-{suffix}@example.org",
                        "role": "validation",
                    },
                )
            )
        with self.subTest(operation="createContactPoint", case="blank email"):
            self.assert_bad_request(
                self.orchestrator.post(
                    "/contact-points",
                    json={"email": " "},
                )
            )
        with self.subTest(operation="createContactPoint", case="invalid email"):
            self.assert_bad_request(
                self.orchestrator.post(
                    "/contact-points",
                    json={"email": "not-an-email"},
                )
            )

        valid_draft_payload = {
            "resource_type": "dataset",
            "revision": draft["revision"],
            "metadata": {
                "title": f"validation-replace-{suffix}",
                "description": "Valid replacement description",
            },
        }
        with self.subTest(
            operation="replaceResourceDraftVersion", case="missing revision"
        ):
            payload = dict(valid_draft_payload)
            payload.pop("revision")
            self.assert_bad_request(
                self.orchestrator.put(
                    "/resources/{id}/versions/{versionId}/draft",
                    id=draft_resource_id,
                    versionId=draft["id"],
                    json=payload,
                )
            )
        with self.subTest(
            operation="replaceResourceDraftVersion", case="unknown field"
        ):
            payload = dict(valid_draft_payload)
            payload["unexpected"] = True
            self.assert_bad_request(
                self.orchestrator.put(
                    "/resources/{id}/versions/{versionId}/draft",
                    id=draft_resource_id,
                    versionId=draft["id"],
                    json=payload,
                )
            )
        with self.subTest(
            operation="replaceResourceDraftVersion", case="invalid discriminator"
        ):
            payload = dict(valid_draft_payload)
            payload["resource_type"] = "invalid"
            self.assert_bad_request(
                self.orchestrator.put(
                    "/resources/{id}/versions/{versionId}/draft",
                    id=draft_resource_id,
                    versionId=draft["id"],
                    json=payload,
                )
            )
        with self.subTest(
            operation="replaceResourceDraftVersion", case="blank metadata"
        ):
            payload = dict(valid_draft_payload)
            payload["metadata"] = {
                "title": " ",
                "description": "Valid replacement description",
            }
            self.assert_bad_request(
                self.orchestrator.put(
                    "/resources/{id}/versions/{versionId}/draft",
                    id=draft_resource_id,
                    versionId=draft["id"],
                    json=payload,
                )
            )

        with self.subTest(operation="rejectResourceVersion", case="missing note"):
            self.assert_bad_request(
                self.orchestrator.post(
                    "/resources/{resourceType}/{id}/versions/{versionId}/reject",
                    resourceType="dataset",
                    id=submitted_resource_id,
                    versionId=submitted_version_id,
                    json={},
                )
            )
        with self.subTest(operation="rejectResourceVersion", case="empty note"):
            self.assert_bad_request(
                self.orchestrator.post(
                    "/resources/{resourceType}/{id}/versions/{versionId}/reject",
                    resourceType="dataset",
                    id=submitted_resource_id,
                    versionId=submitted_version_id,
                    json={"note": " "},
                )
            )
        with self.subTest(operation="rejectResourceVersion", case="unknown field"):
            self.assert_bad_request(
                self.orchestrator.post(
                    "/resources/{resourceType}/{id}/versions/{versionId}/reject",
                    resourceType="dataset",
                    id=submitted_resource_id,
                    versionId=submitted_version_id,
                    json={"note": "valid note", "unexpected": True},
                )
            )

        with self.subTest(operation="requestGroupMembership", case="missing field"):
            self.assert_bad_request(
                ordinary.post(
                    "/groups/{groupId}/membership-requests",
                    groupId=membership_group_id,
                    json={},
                )
            )
        with self.subTest(operation="requestGroupMembership", case="unknown field"):
            self.assert_bad_request(
                ordinary.post(
                    "/groups/{groupId}/membership-requests",
                    groupId=membership_group_id,
                    json={"roles": [], "unexpected": True},
                )
            )
        with self.subTest(operation="requestGroupMembership", case="invalid enum"):
            self.assert_bad_request(
                ordinary.post(
                    "/groups/{groupId}/membership-requests",
                    groupId=membership_group_id,
                    json={"roles": ["INVALID"]},
                )
            )

        with self.subTest(operation="requestGroupRole", case="missing field"):
            self.assert_bad_request(
                ordinary.post(
                    "/groups/{groupId}/role-requests",
                    groupId=group_id,
                    json={},
                )
            )
        with self.subTest(operation="requestGroupRole", case="unknown field"):
            self.assert_bad_request(
                ordinary.post(
                    "/groups/{groupId}/role-requests",
                    groupId=group_id,
                    json={"role": "EDITOR", "unexpected": True},
                )
            )
        with self.subTest(operation="requestGroupRole", case="invalid enum"):
            self.assert_bad_request(
                ordinary.post(
                    "/groups/{groupId}/role-requests",
                    groupId=group_id,
                    json={"role": "INVALID"},
                )
            )

    def test_discovery_query_validation(self) -> None:
        """Verify discovery rejects malformed and inconsistent query filters."""

        cases = [
            {"groupId": "not-a-uuid"},
            {"dateFrom": "not-a-date"},
            {
                "dateFrom": "2021-01-01T00:00:00Z",
                "dateTo": "2020-01-01T00:00:00Z",
            },
        ]
        for params in cases:
            with self.subTest(params=params):
                self.assert_bad_request(self.orchestrator.get("/search", params=params))
