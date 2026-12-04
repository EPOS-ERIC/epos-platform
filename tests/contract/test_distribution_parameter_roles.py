from typing import Any
from uuid import uuid4

from distribution_fixtures import (
    DistributionContractTestCase,
    bbox_parameters,
    child,
    parameter,
    web_distribution,
)
from fixtures import assert_problem, create_group
from test_dynamic_web_services import coordinate, dynamic_distribution
from test_wfs import wfs_distribution


class DistributionParameterRolesContractTest(DistributionContractTestCase):
    def test_all_roles_round_trip(self) -> None:
        """Verify each explicit role survives create, read, and replace."""
        parameters = [
            parameter("format", role="FORMAT", read_only=True, default="json"),
            parameter("start", "DATETIME", position=1, role="START_DATE"),
            parameter("end", "DATETIME", position=2, role="END_DATE"),
            *bbox_parameters(3),
        ]
        distribution = web_distribution(parameters)
        detail = self.create_draft([distribution])
        expected = {
            "format": "FORMAT",
            "start": "START_DATE",
            "end": "END_DATE",
            "west": "MIN_LON",
            "east": "MAX_LON",
            "south": "MIN_LAT",
            "north": "MAX_LAT",
        }
        self.assert_role_metadata(detail, expected)

        response = self.replace_response(
            detail,
            {
                "title": detail["metadata"]["title"],
                "description": detail["metadata"]["description"],
                "distributions": [distribution],
            },
        )
        self.assertEqual(response.status_code, 200)
        updated = self.details(detail["resource_id"], detail["id"])
        self.assert_role_metadata(updated, expected)

    def test_role_can_be_omitted_or_cleared(self) -> None:
        """Verify omitted and null roles remain unset, including after replacement."""
        start = parameter("date", "DATETIME", role="START_DATE")
        end = parameter("end", "DATETIME", position=3, role="END_DATE")
        distribution = web_distribution(
            [
                start,
                parameter("omitted", position=1),
                parameter("null", "FLOAT", position=2, role=None),
                end,
            ]
        )
        detail = self.create_draft([distribution])
        params = self.parameters(detail)
        self.assertEqual(params["date"].get("role"), "START_DATE")
        self.assertIsNone(params["omitted"].get("role"))
        self.assertIsNone(params["null"].get("role"))

        start.pop("role")
        end.pop("role")
        response = self.replace_response(
            detail,
            {
                "title": detail["metadata"]["title"],
                "description": detail["metadata"]["description"],
                "distributions": [distribution],
            },
        )
        self.assertEqual(response.status_code, 200)
        updated = self.details(detail["resource_id"], detail["id"])
        params = self.parameters(updated)
        self.assertIsNone(params["date"].get("role"))
        self.assertFalse(
            updated["metadata"]["distributions"][0]["web_service"][
                "supports_temporal_range"
            ]
        )

    def test_partial_filter_roles_are_rejected_on_each_service(self) -> None:
        """Regression: a single bbox or temporal role must not create a partial filter."""
        for roles in (
            [parameter("start", "DATETIME", role="START_DATE")],
            bbox_parameters()[:1],
        ):
            for distribution in self.service_variants(roles):
                with self.subTest(
                    service=distribution["web_service"]["type"], role=roles[0]["role"]
                ):
                    self.assert_invalid_configuration(distribution)

    def test_capabilities_and_direct_role_assignments(self) -> None:
        """Verify complete groups advertise filters and only semantic fields can bind their roles."""
        roles = [
            *bbox_parameters(),
            parameter("start", "DATETIME", position=4, role="START_DATE"),
            parameter("end", "DATETIME", position=5, role="END_DATE"),
        ]
        distributions = [*self.service_variants(roles), *self.service_variants([])]
        for index, distribution in enumerate(distributions):
            distribution["title"] = f"roles-{index}"
        detail = self.create_draft(distributions)
        for distribution in detail["metadata"]["distributions"]:
            configuration = distribution["web_service"]
            supports_filters = distribution["title"] in (
                "roles-0",
                "roles-1",
                "roles-2",
            )
            with self.subTest(distribution=distribution["title"]):
                self.assertIs(configuration["supports_bbox"], supports_filters)
                self.assertIs(
                    configuration["supports_temporal_range"], supports_filters
                )
                if supports_filters:
                    fields = (
                        {"longitude": 1, "latitude": 2}
                        if configuration["type"] == "DYNAMIC"
                        else {}
                    )
                    for item in configuration["parameters"]:
                        self.assert_prepare_problem(
                            self.prepare_response(
                                distribution, {item["id"]: 1}, fields=fields
                            ),
                            target="parameters[0].id",
                        )

    def test_read_only_filter_roles_are_not_advertised(self) -> None:
        """Regression: a read-only role made a filter appear usable although requests were rejected."""
        for locked in ("bbox", "temporal_range", "both"):
            roles = [
                child(
                    "west",
                    "FLOAT",
                    role="MIN_LON",
                    read_only=locked in ("bbox", "both"),
                    default=-1,
                ),
                child("south", "FLOAT", position=1, role="MIN_LAT", default=-2),
                child("east", "FLOAT", position=2, role="MAX_LON", default=3),
                child("north", "FLOAT", position=3, role="MAX_LAT", default=4),
                child(
                    "start",
                    "DATETIME",
                    position=4,
                    role="START_DATE",
                    read_only=locked in ("temporal_range", "both"),
                    default="2020-01-01T00:00:00Z",
                ),
                child(
                    "end",
                    "DATETIME",
                    position=5,
                    role="END_DATE",
                    default="2021-01-01T00:00:00Z",
                ),
            ]
            template = parameter(
                "filter",
                "TEMPLATE",
                required=True,
                template="{{.west}},{{.south}},{{.east}},{{.north}},{{.start}},{{.end}}",
                parameters=roles,
            )
            distributions = self.service_variants([template])
            for index, distribution in enumerate(distributions):
                distribution["title"] = f"{locked}-{index}"
            detail = self.create_draft(distributions)
            for distribution in detail["metadata"]["distributions"]:
                config = distribution["web_service"]
                fields = (
                    {"longitude": 1, "latitude": 2}
                    if config["type"] == "DYNAMIC"
                    else {}
                )
                with self.subTest(locked=locked, service=config["type"]):
                    self.assertIs(
                        config["supports_bbox"], locked not in ("bbox", "both")
                    )
                    self.assertIs(
                        config["supports_temporal_range"],
                        locked not in ("temporal_range", "both"),
                    )
                    self.prepare(distribution, fields=fields)
                    for field, value in (
                        ("bbox", [-10, -5, 10, 5]),
                        (
                            "temporal_range",
                            {
                                "start": "2020-02-01T00:00:00Z",
                                "end": "2020-03-01T00:00:00Z",
                            },
                        ),
                    ):
                        response = self.prepare_response(
                            distribution, fields={**fields, field: value}
                        )
                        supported = config[
                            (
                                "supports_bbox"
                                if field == "bbox"
                                else "supports_temporal_range"
                            )
                        ]
                        if supported:
                            self.assertEqual(response.status_code, 200)
                        else:
                            self.assert_prepare_problem(response, target=field)

    def service_variants(self, roles: list[dict[str, Any]]) -> list[dict[str, Any]]:
        return [
            web_distribution(roles),
            wfs_distribution(parameters=roles),
            dynamic_distribution(
                [
                    *roles,
                    coordinate("lon", "LONGITUDE", position=len(roles)),
                    coordinate("lat", "LATITUDE", position=len(roles) + 1),
                ]
            ),
        ]

    def assert_invalid_configuration(self, distribution: dict[str, Any]) -> None:
        group_id = create_group(self.orchestrator, f"parameter-roles-{uuid4().hex}")
        response = self.orchestrator.post(
            "/groups/{groupId}/resources",
            groupId=group_id,
            json={
                "resource_type": "dataset",
                "metadata": {
                    "title": f"partial-roles-{uuid4().hex}",
                    "description": "Incomplete filter roles",
                    "distributions": [distribution],
                },
            },
        )
        assert_problem(self, response, 400, "validation_failed")

    def test_invalid_role_values_and_schema_combinations_are_rejected(self) -> None:
        """Verify unknown, duplicate, and schema-incompatible roles fail validation."""
        group_id = create_group(self.orchestrator, f"parameter-roles-{uuid4().hex}")
        duplicate = [
            parameter("start", "DATETIME", role="START_DATE"),
            parameter("other-start", "DATETIME", position=1, role="START_DATE"),
        ]
        cases = [
            ("unknown role", [parameter("unknown", role="UNSUPPORTED")]),
            ("duplicate role", duplicate),
            ("date role requires datetime", [parameter("start", role="START_DATE")]),
            (
                "coordinate role requires numeric",
                [parameter("west", "BOOLEAN", role="MIN_LON")],
            ),
            (
                "coordinate role is scalar",
                [
                    parameter(
                        "west",
                        "FLOAT",
                        role="MIN_LON",
                        multiple_values=True,
                        enum=[{"value": 1.0}],
                    )
                ],
            ),
            (
                "template cannot have role",
                [
                    parameter(
                        "template",
                        "TEMPLATE",
                        role="START_DATE",
                        template="fixed",
                        parameters=[],
                    )
                ],
            ),
        ]
        for name, parameters in cases:
            with self.subTest(case=name):
                response = self.orchestrator.post(
                    "/groups/{groupId}/resources",
                    groupId=group_id,
                    json={
                        "resource_type": "dataset",
                        "metadata": {
                            "title": f"{name}-{uuid4().hex}",
                            "description": "Parameter role validation",
                            "distributions": [web_distribution(parameters)],
                        },
                    },
                )
                assert_problem(self, response, 400, "validation_failed")

    def assert_role_metadata(
        self,
        detail: dict[str, Any],
        expected: dict[str, str],
    ) -> None:
        self.assertEqual(
            {
                item["name"]: item.get("role")
                for item in self.parameters(detail).values()
            },
            expected,
        )

    def parameters(self, detail: dict[str, Any]) -> dict[str, dict[str, Any]]:
        return {
            item["name"]: item
            for item in detail["metadata"]["distributions"][0]["web_service"][
                "parameters"
            ]
        }
