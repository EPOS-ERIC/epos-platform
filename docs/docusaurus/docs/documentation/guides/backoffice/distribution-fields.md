---
title: Dataset distribution and web service fields
---

A distribution describes one way to access a dataset. Use **Distributions -> Distribution type -> Add distribution** to add one. Select the distribution you want to edit.

URLs, formats, and layer names in this guide are examples. Use values supported by your service.

## Distribution fields {/* #distribution-fields */}

Choose **Distribution type** <span id="distribution-type"> </span>: **Web service** for an API or **Downloadable file** for a direct download. Give the option a required **Title** <span id="distribution-title"> </span>, such as `Volcanic eruption images from Iceland`, and a required **Description** <span id="distribution-description"> </span> explaining what it provides. **License** <span id="distribution-license"> </span> states the usage terms, such as `https://creativecommons.org/licenses/by-sa/4.0/`. Enter **Byte size** <span id="distribution-byte-size"> </span> as an approximate number of bytes when known, for example `1048576` for 1 MiB.

## Downloadable file {/* #downloadable-file */}

Enter a required **URL** <span id="file-url"> </span> for the direct download, such as `https://example.org/observations.csv`. **Format** <span id="file-format"> </span> is the required file format, such as `text/csv`.

![Full Backoffice dataset page with Distributions selected and the Downloadable file type and Add distribution action highlighted](/img/backoffice/backoffice-guide-downloadable-file-context.png)

![Downloadable file form with example title, URL, and format filled in](/img/backoffice/backoffice-guide-downloadable-file-full.png)

## Web service {/* #web-service */}

Select **Web service type** <span id="web-service-type"> </span> to match the endpoint. For a custom API, **HTTP** is usually the right choice. Choose **WFS** when the endpoint provides OGC feature data, **WMS** when it provides map images, or **WMTS** when it provides tiled map images. If you are unsure, check the service documentation or ask its maintainer.

### Dynamic web service {/* #dynamic-web-service */}

For HTTP endpoints that accept one coordinate pair, enable **Dynamic web service**. Configure one required, editable, single-value `FLOAT` parameter for longitude and one for latitude. Give each a default; do not set allowed values or enable **Explode**. Do not enable this option for a bounding-box input.

### Choose where the service appears {/* #visible-on */}

Under **Visible on**, choose which views the Platform should offer on the service card: **MAP**, **TABLE**, or **GRAPH**. This setting describes how users can access the service; it does not change or convert the response. The Platform can display results only when the response format is supported by the selected view. For example, choose **MAP** and **TABLE** for the Iceland GeoJSON service.

Optionally add a **Documentation URI** <span id="documentation-uri"> </span>, such as `https://example.org/api/docs`.

## HTTP configuration {/* #http-configuration */}

![Full Backoffice draft page with HTTP request URL, method, format, and section navigation](/img/backoffice/backoffice-guide-http-service-editing.png)

![Close-up of the HTTP template URL, request method, and response format fields](/img/backoffice/backoffice-guide-http-request-fields.png)

Set **Template URL** <span id="template-url"> </span> to the required request URL, such as `https://api.vedur.is/epos/volcano/monitoring-data/eruption-images`. A template URL is the address the Platform calls; placeholders insert configured parameter values into it. Add placeholders only when they match configured request parameters. Choose **Method** <span id="http-method"> </span> (`GET`, `POST`, `PUT`, or `DELETE`) according to the service contract; the Iceland example uses `GET`. **Format** <span id="response-format"> </span> is the required response media type, such as `application/geo+json`. It is independent of text sent in a query parameter, such as `format_type=GeoJSON`.

### Request Body {/* #request-body */}

Request bodies are supported for `POST` and `PUT`. Configure a **Content type** <span id="body-content-type"> </span>, such as `application/json`, and a **Body template** <span id="body-template"> </span>, such as `{"limit": {{.limit}}}`. Use placeholders for the configured **Scalar parameters** <span id="body-scalar-parameters"> </span>, for example an `INTEGER` named `limit` with default `100`. Enable **Body required** <span id="body-required"> </span> when the service requires the body.

## WFS configuration {/* #wfs-configuration */}

Configure the required **GetFeature template URL** <span id="getfeature-template-url"> </span>, such as `https://example.org/wfs?service=WFS&request=GetFeature`. Choose the **Version** <span id="wfs-version"> </span> supported by the service: `1.1.0` or `2.0.0`.

Enter the required comma-separated **Feature types** <span id="feature-types"> </span> supported by the endpoint, such as `observations, stations`. **Default feature type** <span id="default-feature-type"> </span> must match one of them. Set **Format** <span id="wfs-format"> </span> to a response format supported by GetFeature, such as `application/geo+json`.

Use **Parameters** to describe additional inputs for GetFeature.

## WMS and WMTS configuration {/* #wms-wmts-configuration */}

![Full Backoffice dataset page with a WMS distribution selected and its service type and capabilities URL visible](/img/backoffice/backoffice-guide-wms-context.png)

![WMS configuration with the default layer and layer name filled in](/img/backoffice/backoffice-guide-wms-layers-context.png)

Set the required **Capabilities URL** <span id="capabilities-url"> </span>, such as `https://example.org/wms?service=WMS&request=GetCapabilities`. Add a **Default layer** <span id="default-layer"> </span> under **Layers** for requests that do not name a layer. Each **Layer name** <span id="layer-name"> </span> must match an identifier in the service's capabilities document.

Choose a supported **Default style** <span id="default-style"> </span> when the service exposes one. **Styles** <span id="layer-styles"> </span> lists comma-separated style identifiers supported by the layer, such as `default, outline`. For WMS, enable **Transparency editable** <span id="transparency-editable"> </span> if viewers may change transparency, and set **Default transparency** <span id="default-transparency"> </span> to the initial value.

Use **GetMap parameters** for WMS or **GetTile parameters** for WMTS. Both offer **GetFeatureInfo parameters** for requests that inspect a feature.

## Parameters {/* #parameters */}

Add a parameter to describe an input the Platform can send to the API. A scalar parameter is one individual input value, such as a date or a latitude. Check the actual request produced by your service configuration.

### Define the input

Choose **Parameter type** <span id="parameter-type"> </span>: `STRING` for text, `BOOLEAN` for true/false, `INTEGER` for whole numbers, `FLOAT` for decimals, `DATETIME` for dates or times, or `TEMPLATE` to assemble a value from scalar inputs. **Name** <span id="parameter-name"> </span> is the unique request key or template variable, such as `volcano_name`; use exactly what the service expects. **Label** <span id="parameter-label"> </span> is shown to users, such as `Volcano name`. Add an optional **Description** <span id="parameter-description"> </span> to explain the input.

Set **Semantic role** <span id="semantic-role"> </span> when the Platform needs to recognize the value's meaning, such as **Format**, **Start date**, or **Minimum latitude**. This tells the Platform how to use the value; it does not rename the request key. **Location** <span id="parameter-location"> </span> determines where a top-level value is sent: `QUERY`, `PATH`, or `HEADER`. Nested scalar inputs do not have their own location. **Position** <span id="parameter-position"> </span> sets the order in the editor, starting at `1`.

### Validate values

Enable **Required** <span id="parameter-required"> </span> when every request needs a value, as with the Iceland API's `bbox`. **Read only** <span id="parameter-read-only"> </span> keeps a parameter from appearing as an editable field on the Platform service card; the Platform can still use its configured value internally. Parameters with the **Format** semantic role should be read-only so the Platform, not the user, manages requests for supported output formats and can display multiple formats in compatible views. For other parameters, enable it when users should not change the configured value. **Multiple values** <span id="parameter-multiple-values"> </span> allows several values when the service supports them; **Explode** <span id="parameter-explode"> </span> sends supported multi-value query parameters as repeated pairs, such as `station=A&station=B`. Neither setting applies to `TEMPLATE`.

Use **Minimum** <span id="parameter-minimum"> </span> and **Maximum** <span id="parameter-maximum"> </span> to constrain numeric or date/time values. Latitude, for example, ranges from `-90` to `90`. Enter date/time bounds in UTC. **Default** <span id="parameter-default"> </span> is used when the caller provides no value. A `BOOLEAN` accepts **True**, **False**, or **No default**. Other types use a matching value, such as `GeoJSON`, `63`, or `1996-01-01 00:00` UTC. If you set **Allowed values** <span id="parameter-allowed-values"> </span>, the default must be one of them. Each allowed **Value** <span id="parameter-allowed-value"> </span> must match what the API expects; an optional **Label** <span id="parameter-allowed-label"> </span> can show a clearer name, such as `GeoJSON map data`. **Pattern** <span id="parameter-pattern"> </span> accepts an optional regular expression for `STRING` values; `^[A-Z]{3}$` accepts exactly three uppercase letters.

### Format date values {/* #date-layout */}

For `DATETIME`, **Layout** <span id="parameter-layout"> </span> controls how the date selected by a user is serialized into the request value. For example, if the user selects 13 March 2016 and the layout is `YYYY-MM`, the API receives `2016-03`, not the full date. Use a layout that matches the API's expected value. This Iceland API uses `YYYY-MM-DD`, so its default `1996-01-01 00:00` UTC is sent as `1996-01-01`.

### Build composite values

For `TEMPLATE`, enter a **Template** <span id="parameter-template"> </span> that combines named inputs into one request value, such as `{{.minlatitude}},{{.minlongitude}},{{.maxlatitude}},{{.maxlongitude}}`. Under **Scalar parameters** <span id="parameter-scalar-parameters"> </span>, add the individual typed inputs referenced by the template. The Platform reads each scalar as an individual parameter, so semantic roles can connect them to its built-in controls, such as map bounds or date filters. When it sends the request, it substitutes those values into the template in order. For `bbox`, each coordinate is a `FLOAT` with its own semantic role, bounds, and default.

See the [publishing walkthrough](./publish-a-dataset.md#add-query-parameters) for a working set of query parameters.

## Conversions {/* #conversions */}

Conversions can provide additional output formats for a saved distribution. Configure a conversion only when the matching converter is available.

**Input format** <span id="conversion-input-format"> </span> selects the native format a converter consumes. **Output MIME type** <span id="conversion-output-format"> </span> names the conversion result, such as `application/json`. A conversion request also specifies **Visualizations** <span id="conversion-visualizations"> </span> that need the result, such as **Map**, and a **Message** <span id="conversion-message"> </span> describing the requested transformation.

## Other web service details

Under **Provider** <span id="web-service-provider"> </span>, choose the organization responsible for this service. This is separate from the [dataset provider](./resource-fields.md#providers). Under **Contact Points** <span id="web-service-contact-points"> </span>, add existing contacts for questions about the endpoint. See [resource contact points](./resource-fields.md#contact-points).
