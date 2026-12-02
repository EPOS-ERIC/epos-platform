import os
import unittest
from uuid import uuid4

from auth import get_token
from client import SCHEMA, OrchestratorClient
from fixtures import assert_problem


class OrganizationsAndContactPointsContractTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        cls.orchestrator = OrchestratorClient(
            SCHEMA,
            os.getenv("ORCHESTRATOR_API_URL", "http://localhost:32000/v1"),
            get_token(),
        )

    def test_imported_organization_and_contact_point_reads(self) -> None:
        """Verify imported organization and contact-point records can be read."""

        public_headers = {"Authorization": ""}
        organizations_response = self.orchestrator.get(
            "/organizations",
            headers=public_headers,
        )
        self.assertEqual(organizations_response.status_code, 200)
        organizations = organizations_response.json()
        self.assertIsInstance(organizations, list)
        organization_matches = [
            organization
            for organization in organizations
            if isinstance(organization, dict)
            and organization.get("name")
            == "INGV - Istituto Nazionale di Geofisica e Vulcanologia"
        ]
        self.assertEqual(len(organization_matches), 1)
        organization = organization_matches[0]
        organization_id = organization["id"]
        self.assertEqual(organization["address"]["street"], "Via di Vigna Murata 605")
        self.assertEqual(organization["address"]["locality"], "Rome")
        self.assertEqual(organization["address"]["postal_code"], "00143")
        self.assertEqual(organization["address"]["country"], "IT")
        identifier_matches = [
            identifier
            for identifier in organization["identifiers"]
            if identifier.get("type") == "pic"
        ]
        self.assertEqual(len(identifier_matches), 1)
        self.assertEqual(identifier_matches[0]["value"], "999472675")

        organization_response = self.orchestrator.get(
            "/organizations/{organizationId}",
            organizationId=organization_id,
            headers=public_headers,
        )
        self.assertEqual(organization_response.status_code, 200)
        organization_by_id = organization_response.json()
        self.assertEqual(organization_by_id["id"], organization_id)
        self.assertEqual(
            organization_by_id["name"],
            "INGV - Istituto Nazionale di Geofisica e Vulcanologia",
        )

        contact_points_response = self.orchestrator.get("/contact-points")
        self.assertEqual(contact_points_response.status_code, 200)
        contact_points = contact_points_response.json()
        self.assertIsInstance(contact_points, list)
        contact_matches = [
            contact_point
            for contact_point in contact_points
            if isinstance(contact_point, dict)
            and contact_point.get("email") == "andrea.rovida@ingv.it"
        ]
        self.assertEqual(len(contact_matches), 1)
        contact_point_id = contact_matches[0]["id"]

        contact_point_response = self.orchestrator.get(
            "/contact-points/{contactPointId}",
            contactPointId=contact_point_id,
        )
        self.assertEqual(contact_point_response.status_code, 200)
        contact_point = contact_point_response.json()
        self.assertEqual(contact_point["id"], contact_point_id)
        self.assertEqual(contact_point["email"], "andrea.rovida@ingv.it")

    def test_organization_list_filters(self) -> None:
        """Verify organization list filters match names and country codes."""

        suffix = str(uuid4())
        name = f"contract-filter-{suffix}"
        create_response = self.orchestrator.post(
            "/organizations",
            json={
                "name": name,
                "address": {
                    "street": None,
                    "locality": None,
                    "postal_code": None,
                    "country": "ZZ",
                },
                "identifiers": [],
                "parents": [],
            },
        )
        self.assertEqual(create_response.status_code, 201, create_response.text)
        organization_id = create_response.json()["id"]

        public_headers = {"Authorization": ""}
        name_response = self.orchestrator.get(
            "/organizations",
            params={"name": name[-12:].upper()},
            headers=public_headers,
        )
        self.assertEqual(name_response.status_code, 200)
        name_results = name_response.json()
        self.assertEqual([organization["id"] for organization in name_results], [organization_id])

        country_response = self.orchestrator.get(
            "/organizations",
            params={"countryCode": "zz"},
            headers=public_headers,
        )
        self.assertEqual(country_response.status_code, 200)
        country_results = country_response.json()
        self.assertIn(organization_id, {organization["id"] for organization in country_results})

        combined_response = self.orchestrator.get(
            "/organizations",
            params={"name": name[-12:].upper(), "countryCode": "zz"},
            headers=public_headers,
        )
        self.assertEqual(combined_response.status_code, 200)
        self.assertEqual(
            [organization["id"] for organization in combined_response.json()],
            [organization_id],
        )

        no_match_response = self.orchestrator.get(
            "/organizations",
            params={"name": str(uuid4())},
            headers=public_headers,
        )
        self.assertEqual(no_match_response.status_code, 200)
        self.assertEqual(no_match_response.json(), [])

        wildcard_response = self.orchestrator.get(
            "/organizations",
            params={"name": "%"},
            headers=public_headers,
        )
        self.assertEqual(wildcard_response.status_code, 200)
        self.assertEqual(wildcard_response.json(), [])

    def test_contact_point_list_email_filter(self) -> None:
        """Verify contact-point email filter matches case-insensitive substrings."""

        email = f"contract-filter-{uuid4()}@example.org"
        create_response = self.orchestrator.post(
            "/contact-points",
            json={"email": email},
        )
        self.assertEqual(create_response.status_code, 201)
        contact_point_id = create_response.json()["id"]

        filter_value = email.split("@")[0][-12:].upper()
        response = self.orchestrator.get(
            "/contact-points",
            params={"email": filter_value},
        )
        self.assertEqual(response.status_code, 200)
        self.assertIn(contact_point_id, {item["id"] for item in response.json()})

        no_match_response = self.orchestrator.get(
            "/contact-points",
            params={"email": str(uuid4())},
        )
        self.assertEqual(no_match_response.status_code, 200)
        self.assertEqual(no_match_response.json(), [])

    def test_organization_and_contact_point_crud(self) -> None:
        """Verify organization hierarchy and contact point CRUD."""

        suffix = str(uuid4())
        contact_payload = {"email": f"contract-{suffix}@example.org"}
        created_contact_response = self.orchestrator.post(
            "/contact-points",
            json=contact_payload,
        )
        self.assertEqual(created_contact_response.status_code, 201)
        created_contact = created_contact_response.json()
        self.assertEqual(created_contact["email"], contact_payload["email"])
        contact_point_id = created_contact["id"]

        duplicate_contact_response = self.orchestrator.post(
            "/contact-points",
            json=contact_payload,
        )
        assert_problem(self, duplicate_contact_response, 409, "conflict")

        parent_name = f"contract-parent-{suffix}"
        parent_payload = {
            "name": parent_name,
            "address": {
                "street": "Contract Street 1",
                "locality": "Rome",
                "postal_code": "00100",
                "country": "IT",
            },
            "identifiers": [
                {"type": "contract-test", "value": f"parent-{suffix}"}
            ],
            "parents": [],
        }
        created_parent_response = self.orchestrator.post(
            "/organizations",
            json=parent_payload,
        )
        self.assertEqual(created_parent_response.status_code, 201)
        created_parent = created_parent_response.json()
        self.assertEqual(created_parent["name"], parent_name)
        self.assertEqual(created_parent["parents"], [])
        parent_id = created_parent["id"]

        duplicate_parent_response = self.orchestrator.post(
            "/organizations",
            json=parent_payload,
        )
        assert_problem(self, duplicate_parent_response, 409, "conflict")

        child_name = f"contract-child-{suffix}"
        child_payload = {
            "name": child_name,
            "address": {
                "street": "Contract Street 2",
                "locality": "Rome",
                "postal_code": "00101",
                "country": "IT",
            },
            "identifiers": [
                {"type": "contract-test", "value": f"child-{suffix}"}
            ],
            "parents": [parent_id],
        }
        created_child_response = self.orchestrator.post(
            "/organizations",
            json=child_payload,
        )
        self.assertEqual(created_child_response.status_code, 201)
        created_child = created_child_response.json()
        self.assertEqual(created_child["parents"], [parent_id])
        child_id = created_child["id"]

        child_response = self.orchestrator.get(
            "/organizations/{organizationId}",
            organizationId=child_id,
        )
        self.assertEqual(child_response.status_code, 200)
        child = child_response.json()
        self.assertEqual(child["id"], child_id)
        self.assertEqual(child["parents"], [parent_id])

        updated_contact_payload = {"email": f"updated-{suffix}@example.org"}
        updated_contact_response = self.orchestrator.put(
            "/contact-points/{contactPointId}",
            contactPointId=contact_point_id,
            json=updated_contact_payload,
        )
        self.assertEqual(updated_contact_response.status_code, 200)
        updated_contact = updated_contact_response.json()
        self.assertEqual(updated_contact["id"], contact_point_id)
        self.assertEqual(updated_contact["email"], updated_contact_payload["email"])

        updated_child_name = f"{child_name}-updated"
        updated_child_payload = {
            "name": updated_child_name,
            "address": child_payload["address"],
            "logo_url": None,
            "page_url": None,
            "email": None,
            "identifiers": child_payload["identifiers"],
            "parents": [parent_id],
        }
        updated_child_response = self.orchestrator.put(
            "/organizations/{organizationId}",
            organizationId=child_id,
            json=updated_child_payload,
        )
        self.assertEqual(updated_child_response.status_code, 200)
        updated_child = updated_child_response.json()
        self.assertEqual(updated_child["id"], child_id)
        self.assertEqual(updated_child["name"], updated_child_name)
        self.assertEqual(updated_child["parents"], [parent_id])

        deleted_parent_response = self.orchestrator.delete(
            "/organizations/{organizationId}",
            organizationId=parent_id,
        )
        self.assertEqual(deleted_parent_response.status_code, 204)

        deleted_parent_get_response = self.orchestrator.get(
            "/organizations/{organizationId}",
            organizationId=parent_id,
        )
        self.assertEqual(deleted_parent_get_response.status_code, 404)
        child_after_parent_response = self.orchestrator.get(
            "/organizations/{organizationId}",
            organizationId=child_id,
        )
        self.assertEqual(child_after_parent_response.status_code, 200)
        self.assertEqual(child_after_parent_response.json()["parents"], [])

        deleted_contact_response = self.orchestrator.delete(
            "/contact-points/{contactPointId}",
            contactPointId=contact_point_id,
        )
        self.assertEqual(deleted_contact_response.status_code, 204)

        deleted_contact_get_response = self.orchestrator.get(
            "/contact-points/{contactPointId}",
            contactPointId=contact_point_id,
        )
        self.assertEqual(deleted_contact_get_response.status_code, 404)

        deleted_child_response = self.orchestrator.delete(
            "/organizations/{organizationId}",
            organizationId=child_id,
        )
        self.assertEqual(deleted_child_response.status_code, 204)

        deleted_child_get_response = self.orchestrator.get(
            "/organizations/{organizationId}",
            organizationId=child_id,
        )
        self.assertEqual(deleted_child_get_response.status_code, 404)
