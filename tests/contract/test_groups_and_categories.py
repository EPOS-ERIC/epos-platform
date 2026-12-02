import os
import unittest
from uuid import uuid4

from auth import get_token
from client import SCHEMA, OrchestratorClient
from fixtures import assert_problem, concept_id as find_concept_id


class GroupAndCategoryContractTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        cls.orchestrator = OrchestratorClient(
            SCHEMA,
            os.getenv("ORCHESTRATOR_API_URL", "http://localhost:32000/v1"),
            get_token(),
        )

    def test_concept_crud_and_group_reference(self) -> None:
        """Verify dynamic concepts are referenced by groups and protected from deletion."""
        name = f"Contract Concept {uuid4()}"
        defaults = self.orchestrator.get("/concepts")
        self.assertEqual(defaults.status_code, 200)
        self.assertTrue({"Data", "Facilities", "Software"}.issubset({v["name"] for v in defaults.json()}))
        created = self.orchestrator.post("/concepts", json={"name": name})
        self.assertEqual(created.status_code, 201)
        concept_id = created.json()["id"]
        group = self.orchestrator.post("/groups", json={"name": name, "concept_id": concept_id})
        self.assertEqual(group.status_code, 201)
        self.assertEqual(group.json()["concept_id"], concept_id)
        conflict = self.orchestrator.delete("/concepts/{conceptId}", conceptId=concept_id)
        self.assertEqual(conflict.status_code, 409)
        renamed = self.orchestrator.put("/concepts/{conceptId}", conceptId=concept_id, json={"name": name + " updated"})
        self.assertEqual(renamed.status_code, 200)
        self.assertEqual(renamed.json()["name"], name + " updated")
        fetched = self.orchestrator.get("/concepts/{conceptId}", conceptId=concept_id)
        self.assertEqual(fetched.json()["name"], name + " updated")
        self.assertEqual(self.orchestrator.delete("/groups/{groupId}", groupId=group.json()["id"]).status_code, 204)
        self.assertEqual(self.orchestrator.delete("/concepts/{conceptId}", conceptId=concept_id).status_code, 204)

    def test_top_concept_create_update_list_delete(self) -> None:
        """Verify top concepts can be created, updated, listed, and deleted."""
        name = f"Contract Top Concept {uuid4()}"
        created = self.orchestrator.post("/concepts", json={"name": name})
        self.assertEqual(created.status_code, 201)
        concept_id = created.json()["id"]
        self.assertEqual(created.json()["name"], name)

        listed = self.orchestrator.get("/concepts")
        self.assertEqual(listed.status_code, 200)
        self.assertIn(
            {"id": concept_id, "name": name},
            [{"id": concept["id"], "name": concept["name"]} for concept in listed.json()],
        )

        updated_name = f"{name} updated"
        updated = self.orchestrator.put(
            "/concepts/{conceptId}",
            conceptId=concept_id,
            json={"name": updated_name},
        )
        self.assertEqual(updated.status_code, 200)
        self.assertEqual(updated.json()["id"], concept_id)
        self.assertEqual(updated.json()["name"], updated_name)

        listed = self.orchestrator.get("/concepts")
        self.assertEqual(listed.status_code, 200)
        self.assertIn(
            {"id": concept_id, "name": updated_name},
            [{"id": concept["id"], "name": concept["name"]} for concept in listed.json()],
        )

        deleted = self.orchestrator.delete("/concepts/{conceptId}", conceptId=concept_id)
        self.assertEqual(deleted.status_code, 204)
        listed = self.orchestrator.get("/concepts")
        self.assertEqual(listed.status_code, 200)
        self.assertNotIn(concept_id, {concept["id"] for concept in listed.json()})

    def test_group_resource_in_new_top_concept(self) -> None:
        """Verify a new top concept can own a group with a resource."""
        suffix = str(uuid4())
        concept = self.orchestrator.post(
            "/concepts",
            json={"name": f"Contract Resource Concept {suffix}"},
        )
        self.assertEqual(concept.status_code, 201)
        concept_id = concept.json()["id"]

        group = self.orchestrator.post(
            "/groups",
            json={"name": f"contract-resource-group-{suffix}", "concept_id": concept_id},
        )
        self.assertEqual(group.status_code, 201)
        group_id = group.json()["id"]
        self.assertEqual(group.json()["concept_id"], concept_id)

        title = f"contract-resource-{suffix}"
        resource = self.orchestrator.post(
            "/groups/{groupId}/resources",
            groupId=group_id,
            json={
                "resource_type": "dataset",
                "metadata": {
                    "title": title,
                    "description": "Resource in a newly created top concept",
                    "keywords": [],
                },
            },
        )
        self.assertEqual(resource.status_code, 201)
        resource_id = resource.json()["id"]

        versions = self.orchestrator.get(
            "/resources/{resourceType}/{id}/versions",
            resourceType="dataset",
            id=resource_id,
        )
        self.assertEqual(versions.status_code, 200)
        drafts = [version for version in versions.json() if version["status"] == "DRAFT"]
        self.assertEqual(len(drafts), 1)

        details = self.orchestrator.get(
            "/resources/{resourceType}/{id}/versions/{versionId}",
            resourceType="dataset",
            id=resource_id,
            versionId=drafts[0]["id"],
        )
        self.assertEqual(details.status_code, 200)
        self.assertEqual(details.json()["group_id"], group_id)
        self.assertEqual(details.json()["metadata"]["title"], title)

    def test_group_and_category_crud(self) -> None:
        """Verify admin group/category CRUD, normalization, and cascade deletion."""

        suffix = str(uuid4())
        group_name = f"contract-group-{suffix}"
        updated_group_name = f"{group_name}-updated"
        group_description = "Contract test group"
        updated_group_description = "Updated contract test group"
        concept_id = find_concept_id(self.orchestrator, "Data")

        created_group_response = self.orchestrator.post(
            "/groups",
            json={
                "name": group_name,
                "description": group_description,
                "concept_id": concept_id,
                "position": 743,
            },
        )
        self.assertEqual(created_group_response.status_code, 201)
        created_group = created_group_response.json()
        self.assertEqual(created_group["name"], group_name)
        self.assertEqual(created_group["description"], group_description)
        self.assertEqual(created_group["concept_id"], concept_id)
        group_id = created_group["id"]

        groups_response = self.orchestrator.get("/groups")
        self.assertEqual(groups_response.status_code, 200)
        groups = groups_response.json()
        self.assertIsInstance(groups, list)
        matching_groups = [
            group
            for group in groups
            if isinstance(group, dict) and group.get("id") == group_id
        ]
        self.assertEqual(len(matching_groups), 1)
        self.assertEqual(matching_groups[0]["name"], group_name)

        for params in (
            {"conceptId": concept_id},
            {"name": group_name[-12:].upper()},
            {"position": 743},
            {
                "conceptId": concept_id,
                "name": group_name[-12:].upper(),
                "position": 743,
            },
        ):
            filtered_groups_response = self.orchestrator.get("/groups", params=params)
            self.assertEqual(filtered_groups_response.status_code, 200)
            filtered_ids = {group["id"] for group in filtered_groups_response.json()}
            self.assertIn(group_id, filtered_ids)

        group_response = self.orchestrator.get(
            "/groups/{groupId}",
            groupId=group_id,
        )
        self.assertEqual(group_response.status_code, 200)
        self.assertEqual(group_response.json()["id"], group_id)
        self.assertEqual(group_response.json()["name"], group_name)

        updated_group_response = self.orchestrator.put(
            "/groups/{groupId}",
            groupId=group_id,
            json={
                "name": updated_group_name,
                "description": updated_group_description,
                "concept_id": concept_id,
            },
        )
        self.assertEqual(updated_group_response.status_code, 200)
        updated_group = updated_group_response.json()
        self.assertEqual(updated_group["id"], group_id)
        self.assertEqual(updated_group["name"], updated_group_name)
        self.assertEqual(updated_group["description"], updated_group_description)

        root_name = f"contract-root-{suffix}"
        root_response = self.orchestrator.post(
            "/groups/{groupId}/categories",
            groupId=group_id,
            json={"name": root_name},
        )
        self.assertEqual(root_response.status_code, 201)
        root = root_response.json()
        self.assertEqual(root["group_id"], group_id)
        self.assertIsNone(root["parent_category_id"])
        self.assertEqual(root["name"], root_name)
        root_id = root["id"]

        child_name = f"contract-child-{suffix}"
        child_response = self.orchestrator.post(
            "/groups/{groupId}/categories",
            groupId=group_id,
            json={
                "name": child_name,
                "parent_category_id": root_id,
            },
        )
        self.assertEqual(child_response.status_code, 201)
        child = child_response.json()
        self.assertEqual(child["group_id"], group_id)
        self.assertEqual(child["parent_category_id"], root_id)
        self.assertEqual(child["name"], child_name)
        child_id = child["id"]

        categories_response = self.orchestrator.get(
            "/groups/{groupId}/categories",
            groupId=group_id,
        )
        self.assertEqual(categories_response.status_code, 200)
        categories = categories_response.json()
        self.assertIsInstance(categories, list)
        categories_by_id = {
            category["id"]: category
            for category in categories
            if isinstance(category, dict)
        }
        self.assertEqual(
            set(categories_by_id),
            {root_id, child_id},
        )
        self.assertIsNone(categories_by_id[root_id]["parent_category_id"])
        self.assertEqual(categories_by_id[child_id]["parent_category_id"], root_id)

        name_filter_response = self.orchestrator.get(
            "/groups/{groupId}/categories",
            groupId=group_id,
            params={"name": "CHILD-"},
        )
        self.assertEqual(name_filter_response.status_code, 200)
        self.assertEqual(
            [category["id"] for category in name_filter_response.json()],
            [child_id],
        )

        parent_filter_response = self.orchestrator.get(
            "/groups/{groupId}/categories",
            groupId=group_id,
            params={"parentCategoryId": root_id},
        )
        self.assertEqual(parent_filter_response.status_code, 200)
        self.assertEqual(
            [category["id"] for category in parent_filter_response.json()],
            [child_id],
        )

        combined_filter_response = self.orchestrator.get(
            "/groups/{groupId}/categories",
            groupId=group_id,
            params={
                "name": "CHILD-",
                "parentCategoryId": root_id,
            },
        )
        self.assertEqual(combined_filter_response.status_code, 200)
        self.assertEqual(
            [category["id"] for category in combined_filter_response.json()],
            [child_id],
        )

        for category_id, name, parent_id in (
            (root_id, root_name, None),
            (child_id, child_name, root_id),
        ):
            category_response = self.orchestrator.get(
                "/groups/{groupId}/categories/{categoryId}",
                groupId=group_id,
                categoryId=category_id,
            )
            self.assertEqual(category_response.status_code, 200)
            category = category_response.json()
            self.assertEqual(category["id"], category_id)
            self.assertEqual(category["group_id"], group_id)
            self.assertEqual(category["parent_category_id"], parent_id)
            self.assertEqual(category["name"], name)

        updated_child_name = f"{child_name}-updated"
        updated_child_response = self.orchestrator.put(
            "/groups/{groupId}/categories/{categoryId}",
            groupId=group_id,
            categoryId=child_id,
            json={
                "name": updated_child_name,
                "parent_category_id": root_id,
            },
        )
        self.assertEqual(updated_child_response.status_code, 200)
        updated_child = updated_child_response.json()
        self.assertEqual(updated_child["id"], child_id)
        self.assertEqual(updated_child["group_id"], group_id)
        self.assertEqual(updated_child["parent_category_id"], root_id)
        self.assertEqual(updated_child["name"], updated_child_name)

        duplicate_response = self.orchestrator.post(
            "/groups/{groupId}/categories",
            groupId=group_id,
            json={"name": root_name.upper()},
        )
        assert_problem(self, duplicate_response, 409, "conflict")

        deleted_root_response = self.orchestrator.delete(
            "/groups/{groupId}/categories/{categoryId}",
            groupId=group_id,
            categoryId=root_id,
        )
        self.assertEqual(deleted_root_response.status_code, 204)

        for category_id in (root_id, child_id):
            deleted_category_response = self.orchestrator.get(
                "/groups/{groupId}/categories/{categoryId}",
                groupId=group_id,
                categoryId=category_id,
            )
            self.assertEqual(deleted_category_response.status_code, 404)

        empty_categories_response = self.orchestrator.get(
            "/groups/{groupId}/categories",
            groupId=group_id,
        )
        self.assertEqual(empty_categories_response.status_code, 200)
        self.assertEqual(empty_categories_response.json(), [])

        deleted_group_response = self.orchestrator.delete(
            "/groups/{groupId}",
            groupId=group_id,
        )
        self.assertEqual(deleted_group_response.status_code, 204)

        deleted_group_get_response = self.orchestrator.get(
            "/groups/{groupId}",
            groupId=group_id,
        )
        self.assertEqual(deleted_group_get_response.status_code, 404)
