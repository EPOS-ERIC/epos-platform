from typing import Any
from urllib.parse import parse_qs, urlsplit
from uuid import uuid4

from distribution_fixtures import (
    DistributionContractTestCase,
    bbox_parameters,
    child,
    parameter,
    web_distribution,
)
from fixtures import assert_problem, create_group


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


class WFSContractTest(DistributionContractTestCase):
    def wfs_prepare(
        self, distribution: dict[str, Any], **fields: Any
    ) -> dict[str, Any]:
        prepared = self.prepare(distribution, fields=fields)
        self.assertEqual(prepared["method"], "GET")
        self.assertEqual(prepared["headers"], {})
        self.assertIsNone(prepared["body"])
        return prepared

    def test_metadata_create_read_replace_and_optional_limit(self) -> None:
        """Verify fixed format and custom bbox roles survive replacement and draft copy."""
        source = wfs_distribution()
        detail = self.create_draft([source])
        distribution = detail["metadata"]["distributions"][0]
        stored = distribution["web_service"]
        for field, expected in source["web_service"].items():
            with self.subTest(field=field):
                self.assertEqual(stored[field], expected)
        self.assertFalse(stored["supports_bbox"])
        self.assertFalse(stored["supports_temporal_range"])
        self.assert_prepare_problem(
            self.prepare_response(distribution, fields={"bbox": [1, 2, 3, 4]}),
            target="bbox",
        )
        self.assertCountEqual(
            [
                (item["kind"], item["output_format"], item["label"])
                for item in distribution["web_service"]["available_formats"]
            ],
            [("ORIGINAL", "GEOJSON", "GEOJSON")],
        )
        replacement = wfs_distribution(
            default_feature_type="example:quakes",
            format="csv",
            parameters=[
                parameter(
                    "BBOX",
                    "TEMPLATE",
                    template="{{.west}},{{.south}},{{.east}},{{.north}}",
                    parameters=[
                        child("west", "FLOAT", role="MIN_LON", default=-10),
                        child("south", "FLOAT", position=1, role="MIN_LAT", default=20),
                        child("east", "FLOAT", position=2, role="MAX_LON", default=30),
                        child("north", "FLOAT", position=3, role="MAX_LAT", default=40),
                    ],
                )
            ],
        )
        metadata = {
            "title": detail["metadata"]["title"],
            "description": "Replace WFS defaults",
            "distributions": [replacement],
        }
        self.assertEqual(self.replace_response(detail, metadata).status_code, 200)
        updated = self.details(detail["resource_id"], detail["id"])
        self.assertEqual(updated["revision"], detail["revision"] + 1)
        distribution = updated["metadata"]["distributions"][0]
        stored = distribution["web_service"]
        self.assertTrue(stored["supports_bbox"])
        self.assertFalse(stored["supports_temporal_range"])
        self.assertEqual(stored["default_feature_type"], "example:quakes")
        self.assertEqual(stored["format"], "csv")
        query = parse_qs(urlsplit(self.wfs_prepare(distribution)["url"]).query)
        self.assertEqual(query["typeNames"], ["example:quakes"])
        self.assertNotIn("outputFormat", query)
        self.assertNotIn("count", query)
        self.assertNotIn("maxFeatures", query)
        self.assertEqual(query["BBOX"], ["-10,20,30,40"])
        selected = self.wfs_prepare(distribution, output_format="csv")
        self.assertNotIn("outputFormat", parse_qs(urlsplit(selected["url"]).query))
        for action in ("submit", "publish"):
            self.transition(updated, action)
        drafted = self.orchestrator.post(
            "/resources/{resourceType}/{id}/draft-from-publication",
            resourceType="dataset",
            id=detail["resource_id"],
        )
        self.assertEqual(drafted.status_code, 201)
        revision = self.version(detail["resource_id"], "DRAFT")
        copied = self.details(detail["resource_id"], revision["id"])["metadata"][
            "distributions"
        ][0]
        self.assertEqual(copied["web_service"]["format"], "csv")
        self.assertTrue(copied["web_service"]["supports_bbox"])

    def test_versions_defaults_selections_and_encoding_without_provider_call(
        self,
    ) -> None:
        """Verify WFS versions prepare defaults, four-coordinate bounds and escaped custom values offline."""
        distributions = []
        for version in ("1.1.0", "2.0.0"):
            distribution = wfs_distribution(
                version=version,
                get_feature_template_url="https://provider.invalid/{workspace}/ows",
                parameters=[
                    parameter(
                        "workspace", location="PATH", required=True, default="a/b"
                    ),
                    parameter("custom", position=1, default="a & b"),
                    parameter(
                        "outputFormat",
                        position=2,
                        role="FORMAT",
                        read_only=True,
                        default="GEOJSON",
                        enum=[{"value": "GEOJSON"}, {"value": "csv"}],
                    ),
                    parameter(
                        "BBOX",
                        "TEMPLATE",
                        position=3,
                        template="{{.west}},{{.south}},{{.east}},{{.north}}",
                        parameters=[
                            child("west", "FLOAT", role="MIN_LON", default=-1),
                            child(
                                "south", "FLOAT", position=1, role="MIN_LAT", default=-2
                            ),
                            child(
                                "east", "FLOAT", position=2, role="MAX_LON", default=3
                            ),
                            child(
                                "north", "FLOAT", position=3, role="MAX_LAT", default=4
                            ),
                        ],
                    ),
                ],
            )
            distribution["title"] = version
            distributions.append(distribution)
        detail = self.create_draft(distributions)
        for distribution in detail["metadata"]["distributions"]:
            version = distribution["title"]
            feature_key = "typeName" if version == "1.1.0" else "typeNames"
            other_key = "typeNames" if version == "1.1.0" else "typeName"
            for explicit in (False, True):
                with self.subTest(version=version, explicit=explicit):
                    fields = (
                        {
                            "feature_type": "example:quakes",
                            "output_format": "csv",
                            "bbox": [-10.0, 20.0, 30.0, 40.0],
                        }
                        if explicit
                        else {}
                    )
                    url = urlsplit(self.wfs_prepare(distribution, **fields)["url"])
                    query = parse_qs(url.query)
                    self.assertEqual(url.hostname, "provider.invalid")
                    self.assertEqual(url.path, "/a%2Fb/ows")
                    self.assertEqual(query["custom"], ["a & b"])
                    self.assertEqual(query["SERVICE"], ["WFS"])
                    self.assertEqual(query["REQUEST"], ["GetFeature"])
                    self.assertEqual(query["VERSION"], [version])
                    self.assertEqual(
                        query[feature_key],
                        ["example:quakes" if explicit else "example:faults"],
                    )
                    self.assertNotIn(other_key, query)
                    self.assertEqual(
                        query["outputFormat"], ["csv" if explicit else "GEOJSON"]
                    )
                    self.assertNotIn("srsname", {key.lower() for key in query})
                    self.assertNotIn("count", query)
                    self.assertNotIn("maxFeatures", query)
                    if explicit:
                        self.assertEqual(query["BBOX"], ["-10,20,30,40"])
                    else:
                        self.assertEqual(query["BBOX"], ["-1,-2,3,4"])

    def test_fixed_and_editable_optional_limits(self) -> None:
        """Verify version-specific limits are ordinary parameters with defaults and constraints."""
        distributions = []
        for version in ("1.1.0", "2.0.0"):
            key = "maxFeatures" if version == "1.1.0" else "count"
            distribution = wfs_distribution(
                version=version,
                parameters=[
                    parameter(key, "INTEGER", default=50, minimum=1, maximum=100),
                ],
            )
            distribution["title"] = version
            distributions.append(distribution)
        detail = self.create_draft(distributions)
        for distribution in detail["metadata"]["distributions"]:
            config = distribution["web_service"]
            key = "maxFeatures" if config["version"] == "1.1.0" else "count"
            identifier = config["parameters"][0]["id"]
            for supplied in (None, 75, 0):
                with self.subTest(service=distribution["title"], supplied=supplied):
                    values = {} if supplied is None else {identifier: supplied}
                    response = self.prepare_response(distribution, values)
                    if supplied == 0:
                        self.assert_prepare_problem(response, target="parameters[0]")
                        continue
                    self.assertEqual(response.status_code, 200)
                    query = parse_qs(urlsplit(response.json()["url"]).query)
                    self.assertEqual(
                        query[key], [str(supplied if supplied is not None else 50)]
                    )
                    self.assertNotIn(
                        "count" if key == "maxFeatures" else "maxFeatures", query
                    )
            for endpoint in ("prepare", "access"):
                response = self.orchestrator.post(
                    "/distributions/{distributionId}/" + endpoint,
                    distributionId=distribution["id"],
                    json={"type": "WFS", "parameters": [], "result_limit": 50},
                )
                self.assert_prepare_problem(response)

    def test_request_discriminator_and_invalid_selections(self) -> None:
        """Verify typed requests reject missing/mismatched types and undeclared WFS selections."""
        detail = self.create_draft([wfs_distribution(), web_distribution()])
        by_title = {item["title"]: item for item in detail["metadata"]["distributions"]}
        for title, body, target in (
            ("WFS", {"parameters": []}, None),
            ("WFS", {"type": "HTTP", "parameters": []}, "type"),
            ("prepared-service", {"type": "WFS", "parameters": []}, "type"),
            (
                "WFS",
                {"type": "WFS", "feature_type": "unknown", "parameters": []},
                "feature_type",
            ),
            (
                "WFS",
                {"type": "WFS", "output_format": "unknown", "parameters": []},
                "output_format",
            ),
        ):
            with self.subTest(title=title, body=body):
                response = self.orchestrator.post(
                    "/distributions/{distributionId}/prepare",
                    distributionId=by_title[title]["id"],
                    json=body,
                )
                self.assert_prepare_problem(response, target=target)

    def test_platform_owned_query_keys_and_conflicting_roles_are_rejected(self) -> None:
        """Verify platform-owned keys are reserved and outputFormat requires the FORMAT role."""
        group_id = create_group(self.orchestrator, f"wfs-validation-{uuid4().hex}")
        cases = [
            (
                "output format without role",
                wfs_distribution(
                    parameters=[parameter("outputFormat", default="json")]
                ),
            ),
        ]
        for key in (
            "service",
            "rEquest",
            "version",
            "typeName",
            "typeNames",
        ):
            cases.extend(
                [
                    (
                        f"configured {key}",
                        wfs_distribution(parameters=[parameter(key, default="custom")]),
                    ),
                    (
                        f"URL {key}",
                        wfs_distribution(
                            get_feature_template_url=f"https://provider.invalid/ows?{key}=custom"
                        ),
                    ),
                ]
            )
        for name, distribution in cases:
            with self.subTest(case=name):
                response = self.orchestrator.post(
                    "/groups/{groupId}/resources",
                    groupId=group_id,
                    json={
                        "resource_type": "dataset",
                        "metadata": {
                            "title": f"wfs-validation-{uuid4().hex}",
                            "description": name,
                            "distributions": [distribution],
                        },
                    },
                )
                assert_problem(self, response, 400, "validation_failed")

    def test_provider_owned_query_keys_are_preserved(self) -> None:
        """Regression: provider filter, sorting, property and CRS settings were reserved."""
        detail = self.create_draft(
            [
                wfs_distribution(
                    parameters=[
                        parameter("FILTER", default="provider-filter"),
                        parameter("PROPERTYNAME", position=1, default="date"),
                        parameter("srsName", position=2, default="EPSG:4326"),
                        parameter("FILTER_LANGUAGE", position=3, default="ogc"),
                        parameter("sortBy", position=4, default="date"),
                    ],
                )
            ]
        )
        distribution = detail["metadata"]["distributions"][0]
        query = parse_qs(urlsplit(self.wfs_prepare(distribution)["url"]).query)
        for key, value in {
            "FILTER": "provider-filter",
            "FILTER_LANGUAGE": "ogc",
            "sortBy": "date",
            "PROPERTYNAME": "date",
            "srsName": "EPSG:4326",
        }.items():
            self.assertEqual(query[key], [value])
