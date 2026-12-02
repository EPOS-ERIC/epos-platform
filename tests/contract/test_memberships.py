import os
import unittest
from uuid import uuid4

from auth import get_token, register_user
from client import SCHEMA, OrchestratorClient
from fixtures import assert_problem, concept_id


class MembershipContractTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        cls.orchestrator = OrchestratorClient(
            SCHEMA,
            os.getenv("ORCHESTRATOR_API_URL", "http://localhost:32000/v1"),
            get_token(),
        )

    def test_membership_request_and_decision(self) -> None:
        """Verify membership requests and decisions enforce their lifecycle rules."""

        suffix = str(uuid4())
        created_group_response = self.orchestrator.post(
            "/groups",
            json={
                "name": f"contract-membership-group-{suffix}",
                "concept_id": concept_id(self.orchestrator, "Data"),
            },
        )
        self.assertEqual(created_group_response.status_code, 201)
        group = created_group_response.json()
        group_id = group["id"]

        email = f"contract-applicant-{suffix}@example.org"
        password = uuid4().hex
        credentials = register_user(
            name="Membership",
            surname=f"Applicant {suffix}",
            email=email,
            password=password,
        )
        applicant = OrchestratorClient(
            SCHEMA,
            os.getenv("ORCHESTRATOR_API_URL", "http://localhost:32000/v1"),
            get_token(
                username=credentials.username,
                password=credentials.password,
            ),
        )

        membership_request_response = applicant.post(
            "/groups/{groupId}/membership-requests",
            groupId=group_id,
            json={"roles": []},
        )
        self.assertEqual(membership_request_response.status_code, 201)
        membership = membership_request_response.json()
        self.assertEqual(membership["status"], "PENDING")
        self.assertEqual(membership["roles"], [])
        self.assertEqual(membership["granted_permissions"], [])
        self.assertEqual(membership["role_permissions"], [])
        self.assertEqual(membership["role_requests"], [])
        self.assertEqual(membership["user"]["email"], email)
        user_id = membership["user"]["id"]
        self.assertIsInstance(user_id, str)
        self.assertTrue(user_id)

        duplicate_request_response = applicant.post(
            "/groups/{groupId}/membership-requests",
            groupId=group_id,
            json={"roles": []},
        )
        assert_problem(self, duplicate_request_response, 409, "conflict")

        self_decision_response = applicant.post(
            "/groups/{groupId}/memberships/{userId}/{decision}",
            groupId=group_id,
            userId=user_id,
            decision="accept",
        )
        assert_problem(self, self_decision_response, 403, "permission_denied")

        rejected_response = self.orchestrator.post(
            "/groups/{groupId}/memberships/{userId}/{decision}",
            groupId=group_id,
            userId=user_id,
            decision="reject",
        )
        self.assertEqual(rejected_response.status_code, 200)
        rejected_membership = rejected_response.json()
        self.assertEqual(rejected_membership["user"]["id"], user_id)
        self.assertEqual(rejected_membership["status"], "REJECTED")

        retry_request_response = applicant.post(
            "/groups/{groupId}/membership-requests",
            groupId=group_id,
            json={"roles": []},
        )
        self.assertEqual(retry_request_response.status_code, 201)
        retry_membership = retry_request_response.json()
        self.assertEqual(retry_membership["user"]["id"], user_id)
        self.assertEqual(retry_membership["status"], "PENDING")
        self.assertEqual(retry_membership["roles"], [])
        self.assertEqual(retry_membership["granted_permissions"], [])
        self.assertEqual(retry_membership["role_permissions"], [])
        self.assertEqual(retry_membership["role_requests"], [])

        accepted_response = self.orchestrator.post(
            "/groups/{groupId}/memberships/{userId}/{decision}",
            groupId=group_id,
            userId=user_id,
            decision="accept",
        )
        self.assertEqual(accepted_response.status_code, 200)
        accepted_membership = accepted_response.json()
        self.assertEqual(accepted_membership["user"]["id"], user_id)
        self.assertEqual(accepted_membership["status"], "ACTIVE")
        self.assertEqual(accepted_membership["roles"], [])
        self.assertEqual(accepted_membership["granted_permissions"], [])
        self.assertEqual(accepted_membership["role_permissions"], [])
        self.assertEqual(accepted_membership["role_requests"], [])

        repeated_accept_response = self.orchestrator.post(
            "/groups/{groupId}/memberships/{userId}/{decision}",
            groupId=group_id,
            userId=user_id,
            decision="accept",
        )
        assert_problem(self, repeated_accept_response, 409, "conflict")

        user_response = applicant.get(
            "/users/{id}",
            id="self",
        )
        self.assertEqual(user_response.status_code, 200)
        user = user_response.json()
        self.assertEqual(user["id"], user_id)
        self.assertEqual(user["email"], email)
        memberships = user["memberships"]
        self.assertEqual(len(memberships), 1)
        membership_summary = memberships[0]
        self.assertEqual(membership_summary["group"]["id"], group_id)
        self.assertEqual(membership_summary["status"], "ACTIVE")
        self.assertEqual(membership_summary["roles"], [])
        self.assertEqual(membership_summary["granted_permissions"], [])
        self.assertEqual(membership_summary["role_permissions"], [])
        self.assertEqual(membership_summary["role_requests"], [])
