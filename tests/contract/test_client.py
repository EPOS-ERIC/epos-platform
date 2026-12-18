import io
import unittest
from contextlib import redirect_stderr
from unittest.mock import Mock, patch

import requests

from client import OrchestratorClient
from fixtures import admin_client, create_user


class OrchestratorClientTest(unittest.TestCase):
    def test_debug_trace_omits_request_data(self) -> None:
        """Verify debug traces show safe metadata, including validation failures."""
        operation = Mock()
        operation.validate_response.side_effect = ValueError("secret response")
        response = Mock(status_code=400)
        session = requests.Session()
        client = OrchestratorClient(
            {"/resources/{id}": {"GET": operation}},
            "http://orchestrator/v1",
            "secret-token",
            session=session,
        )
        output = io.StringIO()
        with patch.dict("os.environ", {"INTEGRATION_DEBUG": "1"}):
            with patch.object(session, "request", return_value=response):
                with redirect_stderr(output):
                    with self.assertRaises(ValueError):
                        client.get("/resources/{id}", id="secret-id", params={"token": "secret-query"})
        self.assertIn("GET /resources/{id} status=400 schema=FAIL", output.getvalue())
        self.assertNotIn("secret", output.getvalue())

    def test_debug_trace_reports_transport_failure_safely(self) -> None:
        """Verify transport errors are traced without exception details."""
        session = requests.Session()
        client = OrchestratorClient(
            {"/resources": {"GET": Mock()}},
            "http://orchestrator/v1",
            "token",
            session=session,
        )
        output = io.StringIO()
        with patch.dict("os.environ", {"INTEGRATION_DEBUG": "1"}):
            with patch.object(session, "request", side_effect=requests.Timeout("secret")):
                with redirect_stderr(output):
                    with self.assertRaises(requests.Timeout):
                        client.get("/resources")
        self.assertIn("GET /resources transport=Timeout", output.getvalue())
        self.assertNotIn("secret", output.getvalue())

    def test_admin_client_uses_configured_url_and_token(self) -> None:
        """Verify the shared client factory uses configured authentication."""
        with patch.dict("os.environ", {"ORCHESTRATOR_API_URL": "http://example.test/v1"}):
            with patch("fixtures.get_token", return_value="test-token"):
                client = admin_client()
        self.assertEqual(client.base_url, "http://example.test/v1")
        self.assertEqual(client.session.headers["Authorization"], "Bearer test-token")

    def test_create_user_requires_successful_profile(self) -> None:
        """Verify user fixture rejects an unsuccessful self-profile response."""
        response = Mock(status_code=403)
        client = Mock()
        client.get.return_value = response
        credentials = Mock(username="user", password="password")
        with patch("fixtures.register_user", return_value=credentials):
            with patch("fixtures.get_token", return_value="token"):
                with patch("fixtures.OrchestratorClient", return_value=client):
                    with self.assertRaisesRegex(AssertionError, "self profile returned 403"):
                        create_user(name="Test", surname="User", email="test@example.org", password="password")

    def test_request_encodes_path_and_validates_response(self) -> None:
        """Verify path encoding and response validation."""
        operation = Mock()
        response = Mock(spec=requests.Response)
        response.status_code = 200
        schema = {"/resources/{resourceType}/{id}": {"GET": operation}}
        session = requests.Session()

        client = OrchestratorClient(
            schema,
            "http://orchestrator/v1/",
            "token",
            session=session,
        )
        with patch.object(session, "request", return_value=response) as request:
            result = client.get(
                "/resources/{resourceType}/{id}",
                resourceType="software-application",
                id="resource/id",
            )

        self.assertIs(result, response)
        request.assert_called_once_with(
            "GET",
            "http://orchestrator/v1/resources/software-application/resource%2Fid",
            params=None,
            json=None,
            data=None,
            headers=None,
            timeout=30,
        )
        operation.validate_response.assert_called_once_with(response)

    def test_request_rejects_missing_path_parameter(self) -> None:
        """Verify missing path parameters fail before the HTTP request."""
        operation = Mock()
        schema = {"/resources/{id}": {"GET": operation}}
        client = OrchestratorClient(schema, "http://orchestrator/v1", "token")

        with self.assertRaisesRegex(ValueError, "missing path parameter"):
            client.get("/resources/{id}")
