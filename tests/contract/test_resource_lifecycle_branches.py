import os
import unittest
from typing import Any
from uuid import uuid4

from auth import get_token, register_user
from client import SCHEMA, OrchestratorClient
from fixtures import assert_problem, create_group


class ResourceLifecycleBranchesContractTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        cls.orchestrator = OrchestratorClient(
            SCHEMA,
            os.getenv("ORCHESTRATOR_API_URL", "http://localhost:32000/v1"),
            get_token(),
        )

    def create_user(self, label: str, suffix: str) -> tuple[OrchestratorClient, str]:
        email = f"rl-{uuid4().hex}@example.org"
        password = uuid4().hex
        credentials = register_user(
            name="Lifecycle",
            surname=f"{label.title()} {suffix}",
            email=email,
            password=password,
        )
        client = OrchestratorClient(
            SCHEMA,
            os.getenv("ORCHESTRATOR_API_URL", "http://localhost:32000/v1"),
            get_token(
                username=credentials.username,
                password=credentials.password,
            ),
        )
        response = client.get("/users/{id}", id="self")
        self.assertEqual(response.status_code, 200)
        return client, response.json()["id"]

    def accept_membership(self, client: OrchestratorClient, group_id: str) -> str:
        request = client.post(
            "/groups/{groupId}/membership-requests",
            groupId=group_id,
            json={"roles": []},
        )
        self.assertEqual(request.status_code, 201)
        user_id = request.json()["user"]["id"]
        response = self.orchestrator.post(
            "/groups/{groupId}/memberships/{userId}/{decision}",
            groupId=group_id,
            userId=user_id,
            decision="accept",
        )
        self.assertEqual(response.status_code, 200)
        self.assertEqual(response.json()["status"], "ACTIVE")
        return user_id

    def assign_role(self, group_id: str, user_id: str, role: str) -> None:
        response = self.orchestrator.put(
            "/groups/{groupId}/memberships/{userId}/roles/{role}",
            groupId=group_id,
            userId=user_id,
            role=role,
        )
        self.assertEqual(response.status_code, 204)

    def get_version(self, resource_id: str, status: str) -> dict[str, Any]:
        response = self.orchestrator.get(
            "/resources/{resourceType}/{id}/versions",
            resourceType="dataset",
            id=resource_id,
        )
        self.assertEqual(response.status_code, 200)
        matches = [version for version in response.json() if version["status"] == status]
        self.assertEqual(len(matches), 1)
        return matches[0]

    def assert_conflict(self, response: Any) -> None:
        assert_problem(self, response, 409, "conflict")

    def test_draft_from_archive_with_current_publication(self) -> None:
        """Catch wrong archive selection and false conflict during dataset rollback."""
        group_id = create_group(self.orchestrator, f"contract-archive-{uuid4()}")
        title = f"archived-{uuid4()}"
        created = self.orchestrator.post(
            "/groups/{groupId}/resources",
            groupId=group_id,
            json={
                "resource_type": "dataset",
                "metadata": {"title": title, "description": "Archive regression"},
            },
        )
        self.assertEqual(created.status_code, 201)
        resource_id = created.json()["id"]
        archived_id = self.get_version(resource_id, "DRAFT")["id"]

        def publish(version_id: str) -> None:
            for action in ("submit", "publish"):
                response = self.orchestrator.post(
                    "/resources/{resourceType}/{id}/versions/{versionId}/" + action,
                    resourceType="dataset",
                    id=resource_id,
                    versionId=version_id,
                )
                self.assertEqual(response.status_code, 200, response.text)

        publish(archived_id)
        next_draft = self.orchestrator.post(
            "/resources/{resourceType}/{id}/draft-from-publication",
            resourceType="dataset",
            id=resource_id,
        )
        self.assertEqual(next_draft.status_code, 201, next_draft.text)
        current_draft = self.get_version(resource_id, "DRAFT")
        replaced = self.orchestrator.put(
            "/resources/{id}/versions/{versionId}/draft",
            id=resource_id,
            versionId=current_draft["id"],
            json={
                "resource_type": "dataset",
                "revision": current_draft["revision"],
                "metadata": {"title": f"{title}-current", "description": "Current publication"},
            },
        )
        self.assertEqual(replaced.status_code, 200, replaced.text)
        publish(current_draft["id"])
        response = self.orchestrator.post(
            "/resources/{resourceType}/{id}/draft-from-publication",
            resourceType="dataset",
            id=resource_id,
        )
        self.assertEqual(response.status_code, 201, response.text)
        latest_draft = self.get_version(resource_id, "DRAFT")
        publish(latest_draft["id"])
        self.assertEqual(self.get_version(resource_id, "PUBLISHED")["id"], latest_draft["id"])
        versions = self.orchestrator.get(
            "/resources/{resourceType}/{id}/versions",
            resourceType="dataset",
            id=resource_id,
        )
        self.assertEqual(versions.status_code, 200)
        self.assertNotIn("DRAFT", [version["status"] for version in versions.json()])
        self.assertEqual(
            {version["id"] for version in versions.json() if version["status"] == "ARCHIVED"},
            {archived_id, current_draft["id"]},
        )
        invalid = self.orchestrator.post(
            "/resources/{resourceType}/{id}/versions/{versionId}/draft-from-archive",
            resourceType="dataset",
            id=resource_id,
            versionId=latest_draft["id"],
        )
        self.assert_conflict(invalid)
        missing = self.orchestrator.post(
            "/resources/{resourceType}/{id}/versions/{versionId}/draft-from-archive",
            resourceType="dataset",
            id=resource_id,
            versionId=str(uuid4()),
        )
        assert_problem(self, missing, 404, "not_found")
        other = self.orchestrator.post(
            "/groups/{groupId}/resources",
            groupId=group_id,
            json={
                "resource_type": "dataset",
                "metadata": {"title": f"other-{uuid4()}", "description": "Unrelated resource"},
            },
        )
        self.assertEqual(other.status_code, 201)
        other_version = self.get_version(other.json()["id"], "DRAFT")["id"]
        foreign = self.orchestrator.post(
            "/resources/{resourceType}/{id}/versions/{versionId}/draft-from-archive",
            resourceType="dataset",
            id=resource_id,
            versionId=other_version,
        )
        assert_problem(self, foreign, 404, "not_found")

        drafted = self.orchestrator.post(
            "/resources/{resourceType}/{id}/versions/{versionId}/draft-from-archive",
            resourceType="dataset",
            id=resource_id,
            versionId=archived_id,
        )
        self.assertEqual(drafted.status_code, 201, drafted.text)
        draft = self.get_version(resource_id, "DRAFT")
        details = self.orchestrator.get(
            "/resources/{resourceType}/{id}/versions/{versionId}",
            resourceType="dataset",
            id=resource_id,
            versionId=draft["id"],
        )
        self.assertEqual(details.status_code, 200)
        self.assertEqual(details.json()["metadata"]["title"], title)
        self.assertEqual(self.get_version(resource_id, "PUBLISHED")["id"], latest_draft["id"])
        duplicate = self.orchestrator.post(
            "/resources/{resourceType}/{id}/versions/{versionId}/draft-from-archive",
            resourceType="dataset",
            id=resource_id,
            versionId=archived_id,
        )
        self.assert_conflict(duplicate)
        publish(draft["id"])
        self.assertEqual(self.get_version(resource_id, "PUBLISHED")["id"], draft["id"])
        versions = self.orchestrator.get(
            "/resources/{resourceType}/{id}/versions",
            resourceType="dataset",
            id=resource_id,
        )
        self.assertEqual(versions.status_code, 200)
        self.assertEqual(
            {version["id"] for version in versions.json() if version["status"] == "ARCHIVED"},
            {archived_id, current_draft["id"], latest_draft["id"]},
        )

    def test_resource_lifecycle_branches(self) -> None:
        """Verify lifecycle branches, version invariants, and discarded changes."""

        suffix = str(uuid4())
        group_id = create_group(self.orchestrator, f"contract-lifecycle-branches-{suffix}")
        editor, editor_id = self.create_user("editor", suffix)
        reviewer, reviewer_id = self.create_user("reviewer", suffix)
        self.accept_membership(editor, group_id)
        self.accept_membership(reviewer, group_id)
        self.assign_role(group_id, editor_id, "EDITOR")
        self.assign_role(group_id, reviewer_id, "REVIEWER")
        unpublish_permission = self.orchestrator.put(
            "/groups/{groupId}/memberships/{userId}/permissions/{permission}",
            groupId=group_id,
            userId=reviewer_id,
            permission="group.resource.unpublish",
        )
        self.assertEqual(unpublish_permission.status_code, 204)

        title = f"contract-lifecycle-branches-{suffix}"
        created = editor.post(
            "/groups/{groupId}/resources",
            groupId=group_id,
            json={
                "resource_type": "dataset",
                "metadata": {
                    "title": title,
                    "description": "Lifecycle branch description",
                },
            },
        )
        self.assertEqual(created.status_code, 201)
        resource_id = created.json()["id"]
        draft = self.get_version(resource_id, "DRAFT")
        version_id = draft["id"]
        self.assertEqual(draft["resource_id"], resource_id)
        self.assertEqual(draft["revision"], 1)

        draft_details = editor.get(
            "/resources/{resourceType}/{id}/versions/{versionId}",
            resourceType="dataset",
            id=resource_id,
            versionId=version_id,
        )
        self.assertEqual(draft_details.status_code, 200)
        self.assertEqual(draft_details.json()["group_id"], group_id)
        self.assertEqual(draft_details.json()["metadata"]["title"], title)
        self.assertNotIn("rejected_by", draft_details.json())
        self.assertNotIn("rejected_at", draft_details.json())

        updated_title = f"{title}-updated"
        replace_payload = {
            "resource_type": "dataset",
            "revision": draft["revision"],
            "metadata": {
                "title": updated_title,
                "description": "Lifecycle branch description",
                "keywords": ["lifecycle", "branches"],
            },
        }
        replaced = editor.put(
            "/resources/{id}/versions/{versionId}/draft",
            id=resource_id,
            versionId=version_id,
            json=replace_payload,
        )
        self.assertEqual(replaced.status_code, 200)
        draft = self.get_version(resource_id, "DRAFT")
        self.assertEqual(draft["revision"], 2)
        version_id = draft["id"]
        draft_details = editor.get(
            "/resources/{resourceType}/{id}/versions/{versionId}",
            resourceType="dataset",
            id=resource_id,
            versionId=version_id,
        ).json()
        self.assertEqual(draft_details["metadata"]["title"], updated_title)
        self.assertEqual(
            draft_details["metadata"]["description"],
            "Lifecycle branch description",
        )
        self.assertEqual(
            draft_details["metadata"]["keywords"],
            ["lifecycle", "branches"],
        )

        submitted = editor.post(
            "/resources/{resourceType}/{id}/versions/{versionId}/submit",
            resourceType="dataset",
            id=resource_id,
            versionId=version_id,
        )
        self.assertEqual(submitted.status_code, 200)
        submitted_version = self.get_version(resource_id, "SUBMITTED")
        self.assertEqual(submitted_version["id"], version_id)
        self.assertEqual(submitted_version["submitted_by"], editor_id)
        self.assertIsNotNone(submitted_version["submitted_at"])

        withdrawn = editor.post(
            "/resources/{resourceType}/{id}/versions/{versionId}/withdraw",
            resourceType="dataset",
            id=resource_id,
            versionId=version_id,
        )
        self.assertEqual(withdrawn.status_code, 200)
        self.assertEqual(self.get_version(resource_id, "DRAFT")["id"], version_id)

        self.assertEqual(
            editor.post(
                "/resources/{resourceType}/{id}/versions/{versionId}/submit",
                resourceType="dataset",
                id=resource_id,
                versionId=version_id,
            ).status_code,
            200,
        )
        rejection_note = "Please add the missing provenance."
        rejected = reviewer.post(
            "/resources/{resourceType}/{id}/versions/{versionId}/reject",
            resourceType="dataset",
            id=resource_id,
            versionId=version_id,
            json={"note": rejection_note},
        )
        self.assertEqual(rejected.status_code, 200)
        rejected_version = self.get_version(resource_id, "REJECTED")
        self.assertEqual(rejected_version["id"], version_id)
        self.assertEqual(rejected_version["rejected_by"], reviewer_id)
        self.assertIsNotNone(rejected_version["rejected_at"])
        self.assertEqual(rejected_version["rejection_note"], rejection_note)
        rejected_details = reviewer.get(
            "/resources/{resourceType}/{id}/versions/{versionId}",
            resourceType="dataset",
            id=resource_id,
            versionId=version_id,
        )
        self.assertEqual(rejected_details.status_code, 200)
        self.assertEqual(rejected_details.json()["rejected_by"], reviewer_id)
        self.assertIsNotNone(rejected_details.json()["rejected_at"])

        reopened = editor.post(
            "/resources/{resourceType}/{id}/versions/{versionId}/reopen",
            resourceType="dataset",
            id=resource_id,
            versionId=version_id,
        )
        self.assertEqual(reopened.status_code, 200)
        reopened_version = self.get_version(resource_id, "DRAFT")
        self.assertEqual(reopened_version["id"], version_id)
        self.assertEqual(reopened_version["rejection_note"], rejection_note)

        self.assertEqual(
            editor.post(
                "/resources/{resourceType}/{id}/versions/{versionId}/submit",
                resourceType="dataset",
                id=resource_id,
                versionId=version_id,
            ).status_code,
            200,
        )
        published = reviewer.post(
            "/resources/{resourceType}/{id}/versions/{versionId}/publish",
            resourceType="dataset",
            id=resource_id,
            versionId=version_id,
        )
        self.assertEqual(published.status_code, 200)
        published_version = self.get_version(resource_id, "PUBLISHED")
        self.assertEqual(published_version["id"], version_id)
        self.assertEqual(published_version["published_by"], reviewer_id)
        self.assertIsNotNone(published_version["published_at"])
        self.assertIsNone(published_version["rejected_by"])
        self.assertIsNone(published_version["rejected_at"])
        self.assertIsNone(published_version["rejection_note"])

        immutable_edit = editor.put(
            "/resources/{id}/versions/{versionId}/draft",
            id=resource_id,
            versionId=version_id,
            json={
                "resource_type": "dataset",
                "revision": published_version["revision"],
                "metadata": {
                    "title": "must remain immutable",
                    "description": "Immutable edit description",
                },
            },
        )
        self.assert_conflict(immutable_edit)

        from_publication = editor.post(
            "/resources/{resourceType}/{id}/draft-from-publication",
            resourceType="dataset",
            id=resource_id,
        )
        self.assertEqual(from_publication.status_code, 201)
        self.assertEqual(from_publication.json()["id"], resource_id)
        self.assertEqual(from_publication.json()["status"], "DRAFT")
        publication_draft = self.get_version(resource_id, "DRAFT")
        self.assertNotEqual(publication_draft["id"], version_id)
        self.assertEqual(publication_draft["revision"], 1)
        publication_draft_details = editor.get(
            "/resources/{resourceType}/{id}/versions/{versionId}",
            resourceType="dataset",
            id=resource_id,
            versionId=publication_draft["id"],
        ).json()
        self.assertEqual(
            publication_draft_details["metadata"]["title"],
            updated_title,
        )
        self.assertEqual(
            publication_draft_details["metadata"]["description"],
            "Lifecycle branch description",
        )
        repeated_publication_draft = editor.post(
            "/resources/{resourceType}/{id}/draft-from-publication",
            resourceType="dataset",
            id=resource_id,
        )
        self.assert_conflict(repeated_publication_draft)
        discarded_publication_draft = editor.delete(
            "/resources/{resourceType}/{id}/versions/{versionId}/draft",
            resourceType="dataset",
            id=resource_id,
            versionId=publication_draft["id"],
        )
        self.assertEqual(discarded_publication_draft.status_code, 204)

        unpublished = reviewer.post(
            "/resources/{resourceType}/{id}/versions/{versionId}/unpublish",
            resourceType="dataset",
            id=resource_id,
            versionId=version_id,
        )
        self.assertEqual(unpublished.status_code, 200)
        archived_version = self.get_version(resource_id, "ARCHIVED")
        self.assertEqual(archived_version["id"], version_id)
        self.assertEqual(archived_version["archived_by"], reviewer_id)
        self.assertIsNotNone(archived_version["archived_at"])

        from_archive = editor.post(
            "/resources/{resourceType}/{id}/versions/{versionId}/draft-from-archive",
            resourceType="dataset",
            id=resource_id,
            versionId=version_id,
        )
        self.assertEqual(from_archive.status_code, 201)
        self.assertEqual(from_archive.json()["id"], resource_id)
        self.assertEqual(from_archive.json()["status"], "DRAFT")
        archive_draft = self.get_version(resource_id, "DRAFT")
        self.assertNotEqual(archive_draft["id"], version_id)
        archive_draft_details = editor.get(
            "/resources/{resourceType}/{id}/versions/{versionId}",
            resourceType="dataset",
            id=resource_id,
            versionId=archive_draft["id"],
        ).json()
        self.assertEqual(archive_draft_details["metadata"]["title"], updated_title)

        rejected_resource = editor.post(
            "/groups/{groupId}/resources",
            groupId=group_id,
            json={
                "resource_type": "dataset",
                "metadata": {
                    "title": f"rejected-discard-{suffix}",
                    "description": "Rejected discard description",
                },
            },
        )
        self.assertEqual(rejected_resource.status_code, 201)
        rejected_id = rejected_resource.json()["id"]
        rejected_version_id = self.get_version(rejected_id, "DRAFT")["id"]
        self.assertEqual(
            editor.post(
                "/resources/{resourceType}/{id}/versions/{versionId}/submit",
                resourceType="dataset",
                id=rejected_id,
                versionId=rejected_version_id,
            ).status_code,
            200,
        )
        self.assertEqual(
            reviewer.post(
                "/resources/{resourceType}/{id}/versions/{versionId}/reject",
                resourceType="dataset",
                id=rejected_id,
                versionId=rejected_version_id,
                json={"note": "discard rejected change"},
            ).status_code,
            200,
        )
        discarded_rejected = editor.delete(
            "/resources/{resourceType}/{id}/versions/{versionId}/draft",
            resourceType="dataset",
            id=rejected_id,
            versionId=rejected_version_id,
        )
        self.assertEqual(discarded_rejected.status_code, 204)
        deleted_rejected = editor.get(
            "/resources/{resourceType}/{id}/versions/{versionId}",
            resourceType="dataset",
            id=rejected_id,
            versionId=rejected_version_id,
        )
        self.assertEqual(deleted_rejected.status_code, 404)

        draft_resource = editor.post(
            "/groups/{groupId}/resources",
            groupId=group_id,
            json={
                "resource_type": "dataset",
                "metadata": {
                    "title": f"draft-discard-{suffix}",
                    "description": "Draft discard description",
                },
            },
        )
        self.assertEqual(draft_resource.status_code, 201)
        draft_resource_id = draft_resource.json()["id"]
        draft_resource_version_id = self.get_version(draft_resource_id, "DRAFT")["id"]
        discarded_draft = editor.delete(
            "/resources/{resourceType}/{id}/versions/{versionId}/draft",
            resourceType="dataset",
            id=draft_resource_id,
            versionId=draft_resource_version_id,
        )
        self.assertEqual(discarded_draft.status_code, 204)
        deleted_draft = editor.get(
            "/resources/{resourceType}/{id}/versions/{versionId}",
            resourceType="dataset",
            id=draft_resource_id,
            versionId=draft_resource_version_id,
        )
        self.assertEqual(deleted_draft.status_code, 404)

        for resource_type, metadata in (
            (
                "software-application",
                {
                    "name": f"Application {suffix}",
                    "description": "Rejection detail integration case",
                },
            ),
            (
                "software-source-code",
                {
                    "name": f"Source code {suffix}",
                    "description": "Rejection detail integration case",
                },
            ),
        ):
            created = editor.post(
                "/groups/{groupId}/resources",
                groupId=group_id,
                json={"resource_type": resource_type, "metadata": metadata},
            )
            self.assertEqual(created.status_code, 201)
            resource_id = created.json()["id"]
            versions = editor.get(
                "/resources/{resourceType}/{id}/versions",
                resourceType=resource_type,
                id=resource_id,
            )
            self.assertEqual(versions.status_code, 200)
            drafts = [
                version for version in versions.json() if version["status"] == "DRAFT"
            ]
            self.assertEqual(len(drafts), 1)
            version_id = drafts[0]["id"]
            details_path = "/resources/{resourceType}/{id}/versions/{versionId}"
            draft_details = editor.get(
                details_path,
                resourceType=resource_type,
                id=resource_id,
                versionId=version_id,
            )
            self.assertEqual(draft_details.status_code, 200)
            self.assertNotIn("rejected_by", draft_details.json())
            self.assertNotIn("rejected_at", draft_details.json())
            submitted = editor.post(
                "/resources/{resourceType}/{id}/versions/{versionId}/submit",
                resourceType=resource_type,
                id=resource_id,
                versionId=version_id,
            )
            self.assertEqual(submitted.status_code, 200)
            rejected = reviewer.post(
                "/resources/{resourceType}/{id}/versions/{versionId}/reject",
                resourceType=resource_type,
                id=resource_id,
                versionId=version_id,
                json={"note": "Please update metadata."},
            )
            self.assertEqual(rejected.status_code, 200)
            details = reviewer.get(
                details_path,
                resourceType=resource_type,
                id=resource_id,
                versionId=version_id,
            )
            self.assertEqual(details.status_code, 200)
            self.assertEqual(details.json()["rejected_by"], reviewer_id)
            self.assertIsNotNone(details.json()["rejected_at"])
