import json
from uuid import uuid4

from distribution_fixtures import (
    DistributionContractTestCase,
    bbox_parameters,
    parameter,
    web_distribution,
)


class DistributionRequestValidationContractTest(DistributionContractTestCase):
    def test_request_shape_and_parameter_assignment_validation(self) -> None:
        """Verify JSON shape and assignment errors are rejected before rendering."""
        foreign_service = web_distribution([parameter("foreign")])
        foreign_service["title"] = "foreign"
        detail = self.create_draft(
            [
                web_distribution(
                    [
                        parameter(required=True, default="default"),
                        parameter(
                            "locked", position=1, read_only=True, default="fixed"
                        ),
                        parameter(
                            "rendered",
                            "TEMPLATE",
                            position=2,
                            template="fixed",
                            parameters=[],
                        ),
                    ]
                ),
                foreign_service,
            ]
        )
        by_title = {item["title"]: item for item in detail["metadata"]["distributions"]}
        distribution, other = by_title["prepared-service"], by_title["foreign"]
        parameters = {
            item["name"]: item for item in distribution["web_service"]["parameters"]
        }
        identifier = parameters["value"]["id"]
        self.assertIn("value=default", self.prepare(distribution)["url"])
        malformed = [
            ("missing body", ""),
            ("invalid JSON", "{"),
            ("null body", "null"),
            ("array body", "[]"),
            ("missing parameters", "{}"),
            ("wrong parameters type", '{"type":"HTTP","parameters":"wrong"}'),
            ("null parameters", '{"type":"HTTP","parameters":null}'),
            ("object parameters", '{"type":"HTTP","parameters":{}}'),
            ("unknown property", '{"type":"HTTP","parameters":[],"extra":true}'),
        ]
        invalid_assignments = [
            ("missing ID", [{"value": "value"}]),
            ("invalid ID", [{"id": "bad", "value": "value"}]),
            ("null ID", [{"id": None, "value": "value"}]),
            ("null assignment", [None]),
            ("non-object assignment", ["value"]),
            ("missing value", [{"id": identifier}]),
            ("null", [{"id": identifier, "value": None}]),
            ("object", [{"id": identifier, "value": {"key": "value"}}]),
            ("nested array", [{"id": identifier, "value": [["value"]]}]),
            ("empty array", [{"id": identifier, "value": []}]),
            ("wrong ID type", [{"id": 123, "value": "value"}]),
            (
                "unknown assignment property",
                [{"id": identifier, "value": "value", "extra": 1}],
            ),
        ]
        malformed.extend(
            (name, json.dumps({"type": "HTTP", "parameters": assignments}))
            for name, assignments in invalid_assignments
        )
        for name, body in malformed:
            with self.subTest(case=name):
                response = self.orchestrator.post(
                    "/distributions/{distributionId}/prepare",
                    distributionId=distribution["id"],
                    data=body,
                    headers={"Content-Type": "application/json"},
                )
                self.assert_prepare_problem(response)

        foreign = other["web_service"]["parameters"][0]["id"]
        for name, assignments, target in (
            (
                "unknown ID",
                [{"id": str(uuid4()), "value": "value"}],
                "parameters[0].id",
            ),
            ("foreign ID", [{"id": foreign, "value": "value"}], "parameters[0].id"),
            (
                "duplicate",
                [{"id": identifier, "value": "a"}, {"id": identifier, "value": "b"}],
                "parameters[1].id",
            ),
            (
                "read only",
                [{"id": parameters["locked"]["id"], "value": "changed"}],
                "parameters[0].id",
            ),
            (
                "template",
                [{"id": parameters["rendered"]["id"], "value": "changed"}],
                "parameters[0].id",
            ),
        ):
            with self.subTest(case=name):
                response = self.orchestrator.post(
                    "/distributions/{distributionId}/prepare",
                    distributionId=distribution["id"],
                    json={"type": "HTTP", "parameters": assignments},
                )
                self.assert_prepare_problem(response, target=target)

    def test_filter_shape_constraints_and_support(self) -> None:
        """Verify semantic fields reject malformed filters, unsupported filters and invalid provider values."""
        bounds = bbox_parameters()
        bounds[0]["minimum"] = -20
        bounds[2]["enum"] = [{"value": 20}]
        bounds[3].update(read_only=True, default=[30])
        supported = web_distribution(
            [
                *bounds,
                parameter(
                    "start",
                    "DATETIME",
                    position=4,
                    role="START_DATE",
                    minimum="2020-01-01T00:00:00Z",
                ),
                parameter("end", "DATETIME", position=5, role="END_DATE"),
            ]
        )
        supported["title"] = "filtered"
        detail = self.create_draft([supported, web_distribution()])
        distributions = {
            distribution["title"]: distribution
            for distribution in detail["metadata"]["distributions"]
        }
        filtered = distributions["filtered"]
        start, end = "2021-01-01T00:00:00Z", "2021-01-02T00:00:00Z"
        for fields, target in (
            ({"bbox": []}, "bbox"),
            ({"bbox": [1, 2, 3]}, "bbox"),
            ({"bbox": [1, 2, 3, 4, 5]}, "bbox"),
            ({"bbox": [1, "2", 3, 4]}, "bbox"),
            ({"bbox": [-10, 0, 20.5, 30]}, "bbox[2]"),
            ({"bbox": [-21, 0, 20, 30]}, "bbox[0]"),
            ({"bbox": [-10, 0, 19, 30]}, "bbox[2]"),
            ({"bbox": [-10, 0, 20, 30]}, "bbox[3]"),
            ({"temporal_range": {"start": start}}, "temporal_range.end"),
            (
                {"temporal_range": {"start": "2021-01-01", "end": end}},
                "temporal_range.start",
            ),
            (
                {"temporal_range": {"start": "2019-01-01T00:00:00Z", "end": end}},
                "temporal_range.start",
            ),
            ({"temporal_range": {"start": end, "end": start}}, "temporal_range.start"),
        ):
            with self.subTest(fields=fields):
                self.assert_prepare_problem(
                    self.prepare_response(filtered, fields=fields), target=target
                )

        unsupported = distributions["prepared-service"]
        for field, value in (
            ("bbox", [-10, 0, 20, 30]),
            ("temporal_range", {"start": start, "end": end}),
        ):
            with self.subTest(unsupported=field):
                self.assert_prepare_problem(
                    self.prepare_response(unsupported, fields={field: value}),
                    target=field,
                )

    def test_invalid_bearer_token_is_rejected_even_for_public_distribution(
        self,
    ) -> None:
        """Verify an invalid supplied token cannot fall back to anonymous preparation."""
        detail = self.create_draft([web_distribution()])
        distribution = detail["metadata"]["distributions"][0]
        for state in ("DRAFT", "PUBLISHED"):
            with self.subTest(state=state):
                if state == "PUBLISHED":
                    for action in ("submit", "publish"):
                        self.transition(detail, action)
                self.assert_prepare_problem(
                    self.prepare_response(
                        distribution,
                        headers={"Authorization": "Bearer invalid-contract-token"},
                    ),
                    401,
                    "unauthenticated",
                    secrets=("invalid-contract-token",),
                )
