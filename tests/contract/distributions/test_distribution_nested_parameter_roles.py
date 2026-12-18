from urllib.parse import parse_qs, urlsplit

from distribution_fixtures import (
    DistributionContractTestCase,
    child,
    parameter,
    web_distribution,
)
from distribution_fixtures import wfs_distribution


class DistributionNestedParameterRolesContractTest(DistributionContractTestCase):
    def test_http_and_wfs_filter_templates_bind_semantic_values(self) -> None:
        """Regression: custom WFS and HTTP filters render nested roles from semantic fields."""
        children = [
            child("minlongitude", "FLOAT", role="MIN_LON", default=-180),
            child("minlatitude", "FLOAT", position=1, role="MIN_LAT", default=-90),
            child("maxlongitude", "FLOAT", position=2, role="MAX_LON", default=180),
            child("maxlatitude", "FLOAT", position=3, role="MAX_LAT", default=90),
            child("minmagnitude", "FLOAT", position=4),
            child(
                "startdate",
                "DATETIME",
                position=5,
                role="START_DATE",
                layout="YYYY-MM-DD",
                default="1970-01-01T00:00:00Z",
            ),
            child(
                "enddate",
                "DATETIME",
                position=6,
                role="END_DATE",
                layout="YYYY-MM-DD",
                default="2020-01-01T00:00:00Z",
            ),
        ]
        template = (
            "<ogc:Filter><ogc:And><ogc:BBOX><ogc:PropertyName>the_geom</ogc:PropertyName>"
            "<gml:Envelope srsName='EPSG:4326'><gml:lowerCorner>{{.minlongitude}} {{.minlatitude}}"
            "</gml:lowerCorner><gml:upperCorner>{{.maxlongitude}} {{.maxlatitude}}</gml:upperCorner>"
            "</gml:Envelope></ogc:BBOX><ogc:PropertyIsGreaterThanOrEqualTo>"
            "<ogc:PropertyName>magnitude</ogc:PropertyName><ogc:Literal>{{.minmagnitude}}</ogc:Literal>"
            "</ogc:PropertyIsGreaterThanOrEqualTo><ogc:PropertyIsGreaterThanOrEqualTo>"
            "<ogc:PropertyName>date</ogc:PropertyName><ogc:Literal>{{.startdate}}</ogc:Literal>"
            "</ogc:PropertyIsGreaterThanOrEqualTo><ogc:PropertyIsLessThanOrEqualTo>"
            "<ogc:PropertyName>date</ogc:PropertyName><ogc:Literal>{{.enddate}}</ogc:Literal>"
            "</ogc:PropertyIsLessThanOrEqualTo></ogc:And></ogc:Filter>"
        )
        parameters = [
            parameter("FILTER", "TEMPLATE", template=template, parameters=children)
        ]
        detail = self.create_draft(
            [web_distribution(parameters), wfs_distribution(parameters=parameters)]
        )
        fields = {
            "bbox": [-26, 30, 46, 90],
            "temporal_range": {
                "start": "2000-01-01T00:00:00Z",
                "end": "2014-12-30T23:00:00-02:00",
            },
        }
        expected = (
            template.replace("{{.minlongitude}}", "-26")
            .replace("{{.minlatitude}}", "30")
            .replace("{{.maxlongitude}}", "46")
            .replace("{{.maxlatitude}}", "90")
            .replace("{{.minmagnitude}}", "1.5")
            .replace("{{.startdate}}", "2000-01-01")
            .replace("{{.enddate}}", "2014-12-31")
        )
        for distribution in detail["metadata"]["distributions"]:
            configuration = distribution["web_service"]
            with self.subTest(service=configuration["type"]):
                self.assertTrue(configuration["supports_bbox"])
                self.assertTrue(configuration["supports_temporal_range"])
                stored = {
                    item["name"]: item
                    for item in configuration["parameters"][0]["parameters"]
                }
                for source in children:
                    self.assertEqual(
                        stored[source["name"]].get("role"), source.get("role")
                    )
                    self.assertNotIn("property", stored[source["name"]])
                self.assertNotIn(
                    "FILTER",
                    parse_qs(urlsplit(self.prepare(distribution)["url"]).query),
                )
                self.assert_prepare_problem(
                    self.prepare_response(distribution, fields=fields),
                    target="parameters",
                )
                self.assert_prepare_problem(
                    self.prepare_response(
                        distribution, {stored["minlongitude"]["id"]: -26}, fields=fields
                    ),
                    target="parameters[0].id",
                )
                prepared = self.prepare(
                    distribution,
                    values={stored["minmagnitude"]["id"]: 1.5},
                    fields=fields,
                )
                query = parse_qs(urlsplit(prepared["url"]).query)
                self.assertEqual(query["FILTER"], [expected])
                self.assertNotIn("BBOX", query)
                if configuration["type"] == "WFS":
                    self.assertEqual(query["REQUEST"], ["GetFeature"])

    def test_temporal_range_activates_optional_http_body(self) -> None:
        """Verify request-body roles use UTC layout and count as supplied for optional bodies."""
        detail = self.create_draft(
            [
                web_distribution(
                    method="POST",
                    body_content_type="text/plain",
                    body_required=False,
                    body_template="{{.start}}/{{.end}}/{{.magnitude}}",
                    body_parameters=[
                        child(
                            "start", "DATETIME", role="START_DATE", layout="YYYY-MM-DD"
                        ),
                        child(
                            "end",
                            "DATETIME",
                            position=1,
                            role="END_DATE",
                            layout="YYYY-MM-DD",
                        ),
                        child("magnitude", "FLOAT", position=2),
                    ],
                )
            ]
        )
        distribution = detail["metadata"]["distributions"][0]
        fields = {
            "temporal_range": {
                "start": "2022-01-01T02:00:00+05:00",
                "end": "2022-01-02T00:00:00Z",
            }
        }
        stored = {
            item["name"]: item["id"]
            for item in distribution["web_service"]["body_parameters"]
        }
        self.assertIsNone(self.prepare(distribution)["body"])
        self.assert_prepare_problem(
            self.prepare_response(distribution, fields=fields), target="parameters"
        )
        self.assert_prepare_problem(
            self.prepare_response(
                distribution, {stored["start"]: fields["temporal_range"]["start"]}
            ),
            target="parameters[0].id",
        )
        self.assertEqual(
            self.prepare(
                distribution, values={stored["magnitude"]: 1.5}, fields=fields
            )["body"],
            "2021-12-31/2022-01-02/1.5",
        )

    def test_format_selection_in_template_and_body(self) -> None:
        """Regression: nested format roles select output in query templates and request bodies."""
        format_child = child(
            "format",
            role="FORMAT",
            read_only=True,
            default="xml",
            enum=[{"value": "xml"}, {"value": "json"}],
        )
        query = web_distribution(
            [
                parameter(
                    "filter",
                    "TEMPLATE",
                    required=True,
                    template="format={{.format}}",
                    parameters=[format_child],
                )
            ]
        )
        query["title"] = "query"
        body = web_distribution(
            method="POST",
            body_content_type="text/plain",
            body_required=True,
            body_template="format={{.format}}",
            body_parameters=[format_child],
        )
        body["title"] = "body"
        detail = self.create_draft([query, body])
        for distribution in detail["metadata"]["distributions"]:
            config = distribution["web_service"]
            stored = (
                config["parameters"][0]["parameters"][0]
                if distribution["title"] == "query"
                else config["body_parameters"][0]
            )
            self.assertEqual(stored["role"], "FORMAT")
            self.assertNotIn("property", stored)
            for selected in (None, "json"):
                with self.subTest(location=distribution["title"], selected=selected):
                    fields = {} if selected is None else {"output_format": selected}
                    prepared = self.prepare(distribution, fields=fields)
                    expected = "format=" + (selected or "xml")
                    if distribution["title"] == "query":
                        self.assertEqual(
                            parse_qs(urlsplit(prepared["url"]).query)["filter"],
                            [expected],
                        )
                    else:
                        self.assertEqual(prepared["body"], expected)
