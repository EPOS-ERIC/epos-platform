import unittest
from typing import Any
from uuid import uuid4

from fixtures import admin_client, assert_problem, create_group


class ResourceLifecycleContractTest(unittest.TestCase):
    # TODO: Once an upstream mock service is available, test submission checks
    # for successful, failed, and empty distribution responses, including that
    # failures leave the dataset draft unsubmitted.
    @classmethod
    def setUpClass(cls) -> None:
        cls.orchestrator = admin_client()

    def test_dataset_create_replace_submit_publish(self) -> None:
        """Verify an admin can create, edit, submit, and publish a dataset."""

        group_id = create_group(self.orchestrator, f"contract-lifecycle-{uuid4()}")
        groups_response = self.orchestrator.get("/groups")
        self.assertEqual(groups_response.status_code, 200)
        groups = groups_response.json()
        self.assertIsInstance(groups, list)

        matches = [
            group
            for group in groups
            if isinstance(group, dict) and group.get("id") == group_id
        ]
        self.assertEqual(
            len(matches),
            1,
            "expected exactly one test group",
        )
        group = matches[0]
        group_id = group["id"]

        title = f"contract-test-{uuid4()}"
        quality_url = "https://example.org/quality"
        created = self.orchestrator.post(
            "/groups/{groupId}/resources",
            groupId=group_id,
            json={
                "resource_type": "dataset",
                "metadata": {
                    "title": title,
                    "description": "Contract lifecycle description",
                    "quality_annotation": quality_url,
                    "geological_temporal_coverage": {
                        "start_mya": 251.902,
                        "end_mya": 201.4,
                    },
                },
            },
        )
        self.assertEqual(created.status_code, 201)
        created_result = created.json()
        self.assertEqual(created_result["resourceType"], "dataset")
        self.assertEqual(created_result["status"], "DRAFT")
        resource_id = created_result["id"]

        def get_version(status: str) -> dict[str, Any]:
            response = self.orchestrator.get(
                "/resources/{resourceType}/{id}/versions",
                resourceType="dataset",
                id=resource_id,
            )
            self.assertEqual(response.status_code, 200)
            versions = response.json()
            self.assertIsInstance(versions, list)

            matches = [
                version
                for version in versions
                if isinstance(version, dict) and version.get("status") == status
            ]
            self.assertEqual(
                len(matches),
                1,
                f"expected exactly one {status} version",
            )
            return matches[0]

        draft = get_version("DRAFT")
        self.assertEqual(draft["resource_id"], resource_id)
        version_id = draft["id"]
        initial_revision = draft["revision"]

        draft_details_response = self.orchestrator.get(
            "/resources/{resourceType}/{id}/versions/{versionId}",
            resourceType="dataset",
            id=resource_id,
            versionId=version_id,
        )
        self.assertEqual(draft_details_response.status_code, 200)
        draft_details = draft_details_response.json()
        self.assertEqual(draft_details["resource_id"], resource_id)
        self.assertEqual(draft_details["id"], version_id)
        self.assertEqual(draft_details["status"], "DRAFT")
        self.assertEqual(draft_details["group_id"], group_id)
        self.assertEqual(draft_details["metadata"]["resource_type"], "dataset")
        self.assertEqual(draft_details["metadata"]["title"], title)
        self.assertEqual(draft_details["metadata"]["quality_annotation"], quality_url)
        self.assertEqual(
            draft_details["metadata"]["geological_temporal_coverage"],
            {"start_mya": 251.902, "end_mya": 201.4},
        )
        self.assertNotIn("temporal_coverage", draft_details["metadata"])

        updated_title = f"{title}-updated"
        updated_annotation = "https://example.org/quality"
        for invalid_annotation, valid_uri in (
            ("https://example.org/%zz", False),
            (" ", False),
            ("../quality", False),
            ("ftp://example.org/quality", True),
            ("https:quality", True),
        ):
            with self.subTest(quality_annotation=invalid_annotation):
                invalid = self.orchestrator.put(
                    "/resources/{id}/versions/{versionId}/draft",
                    id=resource_id,
                    versionId=version_id,
                    json={
                        "resource_type": "dataset",
                        "revision": initial_revision,
                        "metadata": {
                            "title": updated_title,
                            "description": "Invalid quality annotation",
                            "quality_annotation": invalid_annotation,
                        },
                    },
                )
                problem = assert_problem(self, invalid, 400, "validation_failed")
                if valid_uri:
                    self.assertEqual(problem["target"], "metadata.quality_annotation")
        replaced = self.orchestrator.put(
            "/resources/{id}/versions/{versionId}/draft",
            id=resource_id,
            versionId=version_id,
            json={
                "resource_type": "dataset",
                "revision": initial_revision,
                "metadata": {
                    "title": updated_title,
                    "description": "Updated contract lifecycle description",
                    "quality_annotation": updated_annotation,
                    "geological_temporal_coverage": {
                        "start_mya": 251.902,
                        "end_mya": 201.4,
                    },
                },
            },
        )
        self.assertEqual(replaced.status_code, 200)
        replaced_result = replaced.json()
        self.assertEqual(replaced_result["resourceType"], "dataset")
        self.assertEqual(replaced_result["id"], resource_id)
        self.assertEqual(replaced_result["status"], "DRAFT")

        replaced_details_response = self.orchestrator.get(
            "/resources/{resourceType}/{id}/versions/{versionId}",
            resourceType="dataset",
            id=resource_id,
            versionId=version_id,
        )
        self.assertEqual(replaced_details_response.status_code, 200)
        self.assertEqual(
            replaced_details_response.json()["metadata"]["geological_temporal_coverage"],
            {"start_mya": 251.902, "end_mya": 201.4},
        )

        draft = get_version("DRAFT")
        self.assertEqual(draft["resource_id"], resource_id)
        self.assertEqual(draft["revision"], initial_revision + 1)
        version_id = draft["id"]

        stale = self.orchestrator.put(
            "/resources/{id}/versions/{versionId}/draft",
            id=resource_id,
            versionId=version_id,
            json={
                "resource_type": "dataset",
                "revision": initial_revision,
                "metadata": {
                    "title": updated_title,
                    "description": "Updated contract lifecycle description",
                },
            },
        )
        assert_problem(self, stale, 409, "conflict")

        submitted = self.orchestrator.post(
            "/resources/{resourceType}/{id}/versions/{versionId}/submit",
            resourceType="dataset",
            id=resource_id,
            versionId=version_id,
        )
        self.assertEqual(submitted.status_code, 200)
        submitted_result = submitted.json()
        self.assertEqual(submitted_result["resourceType"], "dataset")
        self.assertEqual(submitted_result["id"], resource_id)
        self.assertEqual(submitted_result["status"], "SUBMITTED")

        submitted_version = get_version("SUBMITTED")
        self.assertEqual(submitted_version["resource_id"], resource_id)
        self.assertEqual(submitted_version["id"], version_id)
        self.assertTrue(submitted_version["submitted_by"])
        self.assertIsNotNone(submitted_version["submitted_at"])

        published = self.orchestrator.post(
            "/resources/{resourceType}/{id}/versions/{versionId}/publish",
            resourceType="dataset",
            id=resource_id,
            versionId=version_id,
        )
        self.assertEqual(published.status_code, 200)
        published_result = published.json()
        self.assertEqual(published_result["resourceType"], "dataset")
        self.assertEqual(published_result["id"], resource_id)
        self.assertEqual(published_result["status"], "PUBLISHED")

        published_version = get_version("PUBLISHED")
        self.assertEqual(published_version["resource_id"], resource_id)
        self.assertEqual(published_version["id"], version_id)
        self.assertTrue(published_version["published_by"])
        self.assertIsNotNone(published_version["published_at"])

        published_details_response = self.orchestrator.get(
            "/resources/{resourceType}/{id}/versions/{versionId}",
            resourceType="dataset",
            id=resource_id,
            versionId=version_id,
        )
        self.assertEqual(published_details_response.status_code, 200)
        published_details = published_details_response.json()
        self.assertEqual(published_details["resource_id"], resource_id)
        self.assertEqual(published_details["id"], version_id)
        self.assertEqual(published_details["status"], "PUBLISHED")
        self.assertEqual(published_details["group_id"], group_id)
        self.assertEqual(published_details["metadata"]["resource_type"], "dataset")
        self.assertEqual(published_details["metadata"]["title"], updated_title)
        self.assertEqual(published_details["metadata"]["quality_annotation"], updated_annotation)
        self.assertEqual(
            published_details["metadata"]["geological_temporal_coverage"],
            {"start_mya": 251.902, "end_mya": 201.4},
        )

        discovery = self.orchestrator.get(
            "/search", params={"type": "dataset", "q": title}
        )
        self.assertEqual(discovery.status_code, 200)
        self.assertEqual(len(discovery.json()), 1)
        self.assertNotIn("geological_temporal_coverage", discovery.json()[0])
