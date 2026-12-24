---
title: Dataset distribution and web service fields
---

A distribution describes one way to access a dataset. Add one under **Distributions**, choose **Web service** or **Downloadable file**, then select it to edit. A dataset can have multiple distributions.

URLs, formats, and layer names below are examples. Use values supported by your service.

## Distribution fields

### Distribution type

Choose **Web service** when users access data through an API or OGC endpoint; choose **Downloadable file** when the URL points directly to a file users can retrieve. This choice controls which fields appear and how the access option is configured. It is not a separate EPOS-DCAT-AP property: the dataset associates each option through [`dcat:distribution`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#dataset.distribution).
![Backoffice Distribution type field highlighted](/img/backoffice/distribution-field-distribution-type.png)

### Title

Enter a short, recognizable name so users can distinguish this access option from other distributions on the dataset. For example, use `Volcanic eruption images — WMS` for a map service and `Volcanic eruption images — GeoTIFF` for a downloadable file. This required value maps to [`dct:title`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#distribution.title) on `dcat:Distribution`.
![Backoffice Title field highlighted](/img/backoffice/distribution-field-title.png)

### Description

Explain what users can access through this particular option and any important limits or prerequisites. For example: `View the observation locations as a map; use the WMS endpoint to request map images.` Avoid repeating only the title. This required text maps to [`dct:description`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#distribution.description).
![Backoffice Description field highlighted](/img/backoffice/distribution-field-description.png)

### License

Enter the license or terms that apply to this distribution. Prefer a stable license URI, for example `https://creativecommons.org/licenses/by/4.0/`, and make sure it matches the rights granted for the data. This maps to [`dct:license`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#distribution.license).
![Backoffice License field highlighted](/img/backoffice/distribution-field-license.png)

### Byte size

Enter the distribution's size as a number of bytes when known; do not enter a unit or formatted text. For example, `1048576` means 1 MiB. Leave it empty if size is unknown or not meaningful for this access option. It maps to [`dcat:byteSize`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#distribution.bytesize).
![Backoffice Byte size field highlighted](/img/backoffice/distribution-field-byte-size.png)

## Web service

### Web service type

Choose the protocol the endpoint actually implements: **HTTP** for a custom HTTP API, **WFS** for geographic features, **WMS** for rendered map images, or **WMTS** for tiled map images. The choice changes the request fields Backoffice shows, so it must match the service endpoint; it does not itself map to a separate EPOS-DCAT-AP property.
![Backoffice Web service type field highlighted](/img/backoffice/distribution-field-web-service-type.png)

### Dynamic web service

Enable **Dynamic web service** only when an HTTP endpoint is queried at one point using separate longitude and latitude inputs. Configure exactly one required, editable `FLOAT` scalar parameter for each coordinate, give each an appropriate default, and leave **Multiple values**, **Explode**, and allowed values disabled. Do not use this mode for a bounding box or an endpoint that does not accept point coordinates; switching this option also selects the dynamic HTTP configuration. This Platform behavior has no separate EPOS-DCAT-AP property.
![Backoffice Dynamic web service field highlighted](/img/backoffice/distribution-field-dynamic-web-service.png)

### Visible on

Select **MAP**, **TABLE**, or **GRAPH** only when the Platform can display the service's response in that view. If the response format or structure is unknown, leave **Visible on** empty until you can preview a compatible result. This setting controls where the Platform offers the service and has no separate DCAT-AP mapping.

**Ordinary JSON is not a visualization format.** If the API returns `application/json` containing ordinary objects or arrays, leave all views unselected unless you have configured a compatible [conversion](#conversions). An array of records doesn't automatically become a table, and a time series doesn't automatically become a graph. Keep `application/json` in **Format** if that's what the service returns.

Use **MAP** for WMS map images or WMTS tiles. A [GeoJSON feature collection](../../system-reference/data-formats/geojson.md) can support **MAP** when its features have geometry and **TABLE** when they have properties to display. Use **GRAPH** for a [CoverageJSON response supported by the graph view](../../system-reference/data-formats/coveragejson/index.md). Check the payload, not just its media type: a service may label a supported structure `application/json`, and tools such as the [dynamic paleolatitude map tool](./configure-dynamic-http.md#check-the-dynamic-graph-response) have their own specific response contract. Preview the actual result in each view you select.
![Backoffice Visible on field highlighted](/img/backoffice/distribution-field-visible-on.png)

### HTTP configuration

#### Template URL

Enter the HTTPS endpoint URL. It may contain fixed path segments and path placeholders such as `https://example.org/stations/{station_id}`. Add a matching `PATH` parameter named `station_id` for each placeholder. Do not include a query string, fragment, or percent-encoded characters in this field; configure query values separately under **Parameters**. This is the service access URL and maps to [`dcat:endpointURL`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#dataservice.endpointurl) on `dcat:DataService`.
![Backoffice Template URL field highlighted](/img/backoffice/distribution-field-http-template-url.png)

#### Method

Choose the HTTP method the endpoint expects for this operation. Use `GET` for retrieval when the service contract specifies it; use `POST` or `PUT` when the service expects submitted request content. `DELETE` is only appropriate when the endpoint defines that operation. A request body can be configured only for `POST` and `PUT`. This invocation setting has no separate profile-property mapping.
![Backoffice Method field highlighted](/img/backoffice/distribution-field-http-method.png)

#### Format

Enter the media type the endpoint returns, such as `application/geo+json` or `application/json`, not a filename extension or the value of a request parameter. It describes the response format so the Platform can interpret the result; it is distinct from a query parameter such as `format_type=GeoJSON`. This HTTP configuration value has no separate profile-property mapping.
![Backoffice Format field highlighted](/img/backoffice/distribution-field-http-format.png)

### Request body

Configure these fields only when the endpoint accepts a request body. Backoffice supports bodies for `POST` and `PUT`; both **Content type** and **Body template** are required when a body is configured. Match the body exactly to the API contract. These request settings have no direct profile-property mapping.

#### Content type

Enter the media type of the body being sent, not the response format. For JSON requests use `application/json`; use another type, such as `application/xml`, only if the endpoint expects it. This must agree with the body syntax and the service contract.
![Backoffice Content type field highlighted](/img/backoffice/distribution-field-body-content-type.png)

#### Body template

Enter the body content in the syntax expected by the endpoint, then insert placeholders for values configured under **Scalar parameters**. For example, a JSON API might use `{"limit": {{.limit}}}`. Ensure substituted values produce valid request content; use quoting and escaping required by the API.
![Backoffice Body template field highlighted](/img/backoffice/distribution-field-body-template.png)

#### Scalar parameters

Add one typed scalar input for each placeholder used in the body template, using the same parameter name (for example, `limit` for `{{.limit}}`). Set labels, constraints, and defaults to guide Platform users and ensure valid requests. These values are inserted into the body rather than sent as separate query/path/header parameters.
![Backoffice Scalar parameters field highlighted](/img/backoffice/distribution-field-body-scalar-parameters.png)

#### Body required

Enable this when the endpoint requires clients to send the configured body; leave it disabled only when the API permits the body to be omitted. This flag does not create body content: configure **Content type**, **Body template**, and any referenced scalar parameters as well.
![Backoffice Body required field highlighted](/img/backoffice/distribution-field-body-required.png)

### WFS configuration

#### GetFeature template URL

Enter the HTTPS WFS GetFeature endpoint URL, without a query string, fragment, or percent-encoded characters. Configure additional request inputs under **Parameters**. Use this endpoint—not the GetCapabilities URL—when the Platform requests feature data, and confirm its WFS query syntax and parameters against the service. It maps to [`dcat:endpointURL`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#dataservice.endpointurl) on `dcat:DataService`.
![Backoffice GetFeature template URL field highlighted](/img/backoffice/distribution-field-wfs-getfeature-template-url.png)

#### Version

Choose the WFS protocol version the endpoint supports: `1.1.0` or `2.0.0`. Check the service's capabilities document or provider documentation; choosing the wrong version can make requests fail. This request setting has no separate profile-property mapping.
![Backoffice Version field highlighted](/img/backoffice/distribution-field-wfs-version.png)

#### Feature types

Enter the exact WFS feature type names advertised by the endpoint, separated by commas, for example `observations, stations`. These identifiers are case-sensitive service names, not display labels. Use only types users should be able to query. This request setting has no separate profile-property mapping.
![Backoffice Feature types field highlighted](/img/backoffice/distribution-field-wfs-feature-types.png)

#### Default feature type

Enter one feature type exactly as listed in **Feature types**. The Platform uses it as the initial/default type when a user has not selected another one; it must be supported by this WFS. This request setting has no separate profile-property mapping.
![Backoffice Default feature type field highlighted](/img/backoffice/distribution-field-wfs-default-feature-type.png)

#### Format

Enter a response media type that this WFS supports for GetFeature, such as `application/geo+json` when the service offers GeoJSON. Check the service capabilities or provider documentation rather than assuming a format is available. This request setting has no separate profile-property mapping.
![Backoffice Format field highlighted](/img/backoffice/distribution-field-wfs-format.png)

Use **Parameters** to describe additional GetFeature inputs.

### WMS and WMTS configuration

#### Capabilities URL

Enter the URL that returns the service's GetCapabilities document. The Platform uses that document to discover service metadata; this is not the URL for a GetMap/GetTile image request. Use the exact endpoint provided by the service and verify it is reachable. It maps to [`dcat:endpointURL`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#dataservice.endpointurl) on `dcat:DataService`.
![Backoffice Capabilities URL field highlighted](/img/backoffice/distribution-field-wms-capabilities-url.png)

#### Default layer

Enter the exact identifier of one configured layer. The Platform uses it as the initial layer when no other layer is selected, so it must match a **Layer name** below. This field is required.
![Backoffice Default layer field highlighted](/img/backoffice/distribution-field-wms-default-layer.png)

#### Layer name

Add each layer users may access and enter its exact identifier from the service's capabilities document (not its human-readable title). For example, use `observations:stations` only if that is the advertised layer name. Names must match the service exactly; the **Default layer** must be one of these configured names.
![Backoffice Layer name field highlighted](/img/backoffice/distribution-field-wms-layer-name.png)

#### Default style

For this layer, enter one of its supported style identifiers as the style used initially. Leave it empty if the service has no default style or expects its own default; otherwise copy the identifier from the capabilities document. It must match one of the layer's supported **Styles**, when those are listed.
![Backoffice Default style field highlighted](/img/backoffice/distribution-field-wms-default-style.png)

#### Styles

List the style identifiers this layer supports, separated by commas, for example `default, outline`. Copy exact identifiers from the service capabilities; these are not descriptive style names unless the service uses them as identifiers. Set **Default style** to one listed value when you want a specific initial style.
![Backoffice Styles field highlighted](/img/backoffice/distribution-field-wms-styles.png)

#### Transparency editable

For WMS, enable this if users should be able to change the transparency of rendered map images in the Platform. Leave it disabled when the service should always use its configured transparency. This controls the Platform interface; it does not change which transparency values the WMS itself supports.
![Backoffice Transparency editable field highlighted](/img/backoffice/distribution-field-wms-transparency-editable.png)

#### Default transparency

For WMS, choose the transparency state the Platform should use initially. This is the starting setting, not permission for users to change it; enable **Transparency editable** separately if they should be able to adjust it.
![Backoffice Default transparency field highlighted](/img/backoffice/distribution-field-wms-default-transparency.png)

#### GetMap parameters

Add request parameters the WMS requires or supports for GetMap, beyond the standard values managed by the Platform. Match each parameter's name, location, type, and accepted values to the service contract. Use this section for map-image requests, not feature-information queries.
![Backoffice GetMap parameters field highlighted](/img/backoffice/distribution-field-wms-getmap-parameters.png)

#### GetTile parameters

Add request parameters required by this WMTS for GetTile requests. Match names and values to the endpoint's capabilities/documentation; these are tile-request inputs, distinct from **GetFeatureInfo parameters**.
![Backoffice GetTile parameters field highlighted](/img/backoffice/distribution-field-wmts-gettile-parameters.png)

#### GetFeatureInfo parameters

Add parameters required by the service's GetFeatureInfo operation for WMS or WMTS. Configure them to match that operation's request contract; do not put GetMap or GetTile-only inputs here. These are Platform protocol settings, not separate profile properties.
![Backoffice GetFeatureInfo parameters field highlighted](/img/backoffice/distribution-field-wms-getfeatureinfo-parameters.png)
![Backoffice GetFeatureInfo parameters field for WMTS highlighted](/img/backoffice/distribution-field-wmts-getfeatureinfo-parameters.png)

### Documentation URI

Optionally enter a URL to user-facing documentation for this service, such as an API reference or usage guide at `https://example.org/api/docs`. Link to documentation, not the service endpoint itself; the endpoint is configured separately. This field has no direct EPOS-DCAT-AP v3 mapping.
![Backoffice Documentation URI field highlighted](/img/backoffice/distribution-field-documentation-uri.png)

## Parameters

Parameters describe inputs the Platform sends with service requests. Configure them to match the service contract, then check the resulting request. They are Backoffice service configuration, not direct EPOS-DCAT-AP properties.

For an HTTP service, these examples show how parameter locations affect a request. Values may be URL-encoded; these examples use simple values for clarity.

| Configuration                                                                                                                                       | Prepared request                                                |
| --------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------- |
| URL `https://example.org/stations`, `QUERY` parameter `limit` with value `10`                                                                       | `GET https://example.org/stations?limit=10`                     |
| URL `https://example.org/stations/{station_id}`, `PATH` parameter `station_id` with value `ABC`                                                     | `GET https://example.org/stations/ABC`                          |
| URL `https://example.org/stations`, `HEADER` parameter `api-version` with value `1`                                                                 | `GET https://example.org/stations` with header `Api-Version: 1` |
| URL `https://example.org/stations`, `QUERY` template parameter `bbox` with template `{{.west}},{{.south}}` and scalar values `west=-25`, `south=63` | `GET https://example.org/stations?bbox=-25%2C63`                |

Query and header parameters are added separately; do not put their placeholders in the URL. A template's `{{.name}}` placeholders refer to its nested scalar inputs, not to URL path placeholders. For fixed query or header values, configure a parameter with a default and enable **Read only**. See the [walkthrough](./publish-a-dataset.md#6-preview-the-draft-on-the-platform) for checking a prepared URL.

### Define the input

#### Parameter type

Choose a type that matches the value the service expects: `STRING` for text, `BOOLEAN` for true/false, `INTEGER` for whole numbers, `FLOAT` for decimal numbers, or `DATETIME` for date/time values. Choose `TEMPLATE` when several nested scalar inputs must be combined into one request value, such as a bounding box. The type determines which defaults, limits, and validation controls are available.
![Backoffice Parameter type field highlighted](/img/backoffice/distribution-field-parameter-type.png)

#### Name

Enter the exact request key expected by the endpoint, such as `volcano_name` or `bbox`. For a nested scalar, enter the name referenced by the parent template, such as `west` for `{{.west}}`. This technical name should be unique within its parameter list. Use **Label** for wording shown to users.
![Backoffice Name field highlighted](/img/backoffice/distribution-field-parameter-name.png)

#### Label

Enter a concise, user-facing name that explains what value to provide, such as `Volcano name` or `Start date`. Users see this label in the Platform; it does not change the request key in **Name**.
![Backoffice Label field highlighted](/img/backoffice/distribution-field-parameter-label.png)

#### Description

Optionally explain what the value means, its units, or how users should choose it. For example: `Enter the station identifier used by the API.` A clear description is especially useful when the label alone does not explain valid input.
![Backoffice Description field highlighted](/img/backoffice/distribution-field-parameter-description.png)

#### Semantic role

Set **Semantic role** when the API documentation identifies an input that matches a Platform control or value. Keep the API's exact request key in **Name**. For example, an input named `from` can have the **Start date** role if it selects the start of the requested time range. A `DATETIME` type or a date-like name alone does not establish a role. Leave **Semantic role** unset for ordinary filters such as a station ID or quality flag.

| What the API input controls                     | What to set in Backoffice                                                                                                                                                                                                                                                                                                          |
| ----------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Start and end of the requested time range       | Set **Start date** and **End date** together on two editable `DATETIME` parameters. Keep the API's date format and use documented or verified defaults.                                                                                                                                                                            |
| Edges of a custom bounding box                  | Set **Minimum longitude**, **Minimum latitude**, **Maximum longitude**, and **Maximum latitude** on the four editable coordinate inputs. For HTTP, Dynamic HTTP, and WFS, configure all four together. If the API takes one `bbox` value, use [scalar inputs in a template](#build-composite-values) in the order the API expects. |
| A single point selected on the map              | For a [Dynamic HTTP service](./configure-dynamic-http.md), set **Latitude** and **Longitude** on the two required, editable `FLOAT` inputs. Use the actual location of each input in the request.                                                                                                                                  |
| Response format selected by a request parameter | Set **Format** on a single-value `STRING` input, turn **Read only** on, and use a supported request value as its default. This is separate from the web service's **Format** field.                                                                                                                                                |

![Backoffice Semantic role field highlighted](/img/backoffice/distribution-field-parameter-semantic-role.png)

#### Location

Choose where the Platform sends a top-level parameter: `QUERY` adds it to the URL query string, `PATH` substitutes it into the URL path, and `HEADER` sends it as an HTTP header. For example, an API may expect `station_id` in the path or `api-version` in a header. Follow the endpoint contract exactly. Nested scalar inputs in a `TEMPLATE` or request body do not have their own location.
![Backoffice Location field highlighted](/img/backoffice/distribution-field-parameter-location.png)

#### Position

Set the order in which inputs appear to Platform users; position `1` appears first. Use consecutive positions to keep related fields together. This does not change parameter names, and should not be used to alter request meaning.
![Backoffice Position field highlighted](/img/backoffice/distribution-field-parameter-position.png)

### Validate values

#### Required

Enable **Required** when a request must include this value. The Platform uses a configured default when no value is supplied; if a required value cannot be resolved, the request cannot be prepared. Leave it off for an optional filter you want to allow users to omit. You may also require an otherwise optional API input if your distribution should always send it, as with the walkthrough's bounding box.
![Backoffice Required field highlighted](/img/backoffice/distribution-field-parameter-required.png)

#### Read only

Enable **Read only** when users should not edit this parameter in the Platform service card but the Platform still needs its configured value in requests. Use this for fixed technical values or values managed by the Platform; for example, a parameter with the **Format** semantic role can be read-only when the Platform selects supported formats. Do not enable it if users need to choose the value themselves.
![Backoffice Read only field highlighted](/img/backoffice/distribution-field-parameter-read-only.png)

#### Multiple values

Enable **Multiple values** only if the endpoint accepts more than one value for this parameter. For example, a filter may accept several station IDs. Set the allowed values/defaults accordingly; this option is not a substitute for configuring multiple separate parameters. It is unavailable for `DATETIME` and `TEMPLATE` parameters.
![Backoffice Multiple values field highlighted](/img/backoffice/distribution-field-parameter-multiple-values.png)

#### Explode

Enable **Explode** only when a multi-value `QUERY` parameter must be encoded as repeated key-value pairs—for example, `station=A&station=B`. When disabled, values are serialized using the non-exploded form expected by the request implementation. This control is available only for parameters with **Multiple values** enabled and **Location** set to `QUERY`; it does not apply to path, header, or template values.
![Backoffice Explode field highlighted](/img/backoffice/distribution-field-parameter-explode.png)

#### Minimum

Optionally enter the lowest value users may provide. For `INTEGER` and `FLOAT`, enter a number (for example, latitude minimum `-90`); for `DATETIME`, choose a UTC date and time. Leave it empty if the service defines no lower bound. Keep it consistent with **Maximum**, **Allowed values**, and the endpoint's own limits.
![Backoffice Minimum field highlighted](/img/backoffice/distribution-field-parameter-minimum.png)
![Backoffice DATETIME minimum field highlighted](/img/backoffice/distribution-field-parameter-datetime-minimum.png)

#### Maximum

Optionally enter the highest value users may provide. For `INTEGER` and `FLOAT`, enter a number (for example, latitude maximum `90`); for `DATETIME`, choose a UTC date and time. Leave it empty if the service defines no upper bound. Keep it consistent with **Minimum**, **Allowed values**, and the endpoint's own limits.
![Backoffice Maximum field highlighted](/img/backoffice/distribution-field-parameter-maximum.png)
![Backoffice DATETIME maximum field highlighted](/img/backoffice/distribution-field-parameter-datetime-maximum.png)

#### Default

Set the value the Platform uses when no value is supplied by the user. Choose **True** or **False** for a Boolean, or enter a value matching the parameter type (for example, `GeoJSON`, `63`, or a UTC date/time). Choose **No default** for a Boolean when neither value should be assumed. If you configure **Allowed values**, every default must be included in that list; a default should also satisfy the configured limits and the service contract.
![Backoffice Default field highlighted](/img/backoffice/distribution-field-parameter-default.png)
![Backoffice DATETIME default field highlighted](/img/backoffice/distribution-field-parameter-datetime-default.png)

#### Allowed values

Optionally define a finite set of accepted values, useful when the service supports specific formats, categories, or modes. Add each actual request value under **Value** and, if helpful, a user-friendly **Label**. Users can choose only from this list; ensure any configured default is also listed. Leave it empty when the service accepts an open range of values.
![Backoffice Allowed values field highlighted](/img/backoffice/distribution-field-parameter-allowed-values.png)

#### Value

Enter the exact value the endpoint expects to receive, including case and punctuation. For example, the service may expect `application/geo+json` even if users see the label `GeoJSON`. Values must be unique within this parameter; use the separate **Label** field for clearer display text.
![Backoffice Value field highlighted](/img/backoffice/distribution-field-parameter-allowed-value.png)

#### Label for an allowed value

Optionally enter a readable choice name, such as `GeoJSON map data`, when the actual **Value** is technical or unclear. The Platform shows this label to users but sends the associated **Value** to the service. Leave it empty when the value is already understandable.
![Backoffice Label for an allowed value field highlighted](/img/backoffice/distribution-field-parameter-allowed-label.png)

#### Pattern

Optionally enter a regular expression to restrict `STRING` inputs to the syntax the endpoint accepts. For example, `^[A-Z]{3}$` accepts exactly three uppercase letters. Test the expression against valid and invalid examples before publishing; leave it empty when no pattern validation is needed. This is not a regular-expression setting for numeric or date/time parameters.
![Backoffice Pattern field highlighted](/img/backoffice/distribution-field-parameter-pattern.png)

### Format date values

#### Layout

For a `DATETIME` parameter, enter the date/time layout the endpoint expects so the Platform can serialize the selected value correctly. For example, `YYYY-MM` sends 13 March 2016 as `2016-03`; use the exact tokens/layout supported by the service, not an arbitrary display format. Leave it empty if the endpoint expects the default serialization. Minimum, maximum, and default date/time values are entered in UTC.
![Backoffice Layout field highlighted](/img/backoffice/distribution-field-parameter-layout.png)

### Build composite values

#### Template

For a `TEMPLATE` parameter, enter the expression that combines its nested scalar inputs into the single value required by the endpoint. Reference each scalar by its **Name**, for example `{{.minlatitude}},{{.minlongitude}},{{.maxlatitude}},{{.maxlongitude}}` for a comma-separated bounding box. The placeholder names must match the nested inputs exactly; check delimiters and ordering against the API's expected format.
![Backoffice Template field highlighted](/img/backoffice/distribution-field-parameter-template.png)

#### Scalar parameters

Add one typed scalar input for each variable referenced by the parent **Template** (or body template). Give each input a matching **Name**, useful **Label**, and appropriate type, defaults, and limits. Semantic roles can connect recognized values to Platform controls, such as map bounds or date filters. Scalar values are substituted into the parent template and do not have separate request locations; nested template parameters do not support **Multiple values** or **Explode**.
![Backoffice Scalar parameters field highlighted](/img/backoffice/distribution-field-parameter-scalar-parameters.png)

See the [publishing walkthrough](./publish-a-dataset.md#add-query-parameters) for a working parameter configuration.

## Conversions

Conversions let the Platform transform a distribution's native data into another form for supported views. Configure one only when the required conversion plugin is installed and enabled; otherwise no converter choices appear. Select an input format accepted by that converter, an output MIME type it produces, the views that can use the result, and a message/request value required by the plugin. These are Platform settings, not direct EPOS-DCAT-AP properties.

### Input format

Select the format of the data the converter will receive. It must match a native format available for this distribution and be supported by the selected plugin; do not choose the desired output format here.

### Output MIME type

Enter the MIME type the converter produces, such as `application/json`. Use the plugin's documented output type; the Platform relies on it to interpret the converted result.

### Visualizations

Select the Platform views that should use the converted output, such as **Map** for a map-compatible result. Select only views supported by both the converter output and the plugin; this does not change the original distribution.

### Message

Enter the message or transformation instruction required by the selected plugin. Follow that plugin's documentation for accepted syntax and values; there is no universal message format.

![Backoffice Conversions panel showing where available plugins and distribution conversions appear](/img/backoffice/distribution-fields-conversions-backoffice.png)

The available plugin list depends on which plugins are installed and enabled in the Platform.

## Other web service details

### Provider

Choose the organization responsible for operating or publishing this web service. This is the service provider, not necessarily the organization that created the dataset; the latter is recorded separately as the [dataset provider](./resource-fields.md#providers). For a service hosted by a research infrastructure, select the organization accountable for that endpoint. If it is missing, see [shared organizations and contact points](./set-up-backoffice.md#shared-organizations-and-contact-points). It maps to [`dct:publisher`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#dataservice.publisher) on `dcat:DataService`.
![Backoffice Provider field highlighted](/img/backoffice/distribution-field-web-service-provider.png)

### Contact Points

Select the existing contact point(s) users should approach with questions about this web service, its endpoint, or access problems. Choose contacts able to respond about the service rather than unrelated dataset contacts. If an entry is missing, see [shared organizations and contact points](./set-up-backoffice.md#shared-organizations-and-contact-points). They map to [`dcat:contactPoint`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#dataservice.contactpoint).
![Backoffice Contact Points field highlighted](/img/backoffice/distribution-field-web-service-contact-points.png)

## Downloadable file

### URL

Enter a direct, working URL to the downloadable file, such as `https://example.org/observations.csv`. It should retrieve the file itself, not an HTML landing page or an API endpoint; make sure intended users can access it. This maps to [`dcat:downloadURL`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#distribution.downloadurl).
![Backoffice URL field highlighted](/img/backoffice/distribution-field-downloadable-file-url.png)

### Format

Enter the media type of the linked file, such as `text/csv` or `application/geo+json`; use the actual file format, not a file name or URL. Keep it consistent with the bytes returned by the **URL**. It maps to [`dct:format`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#distribution.format).
The Platform displays this value in the **File Format** column of the download dialog.
![Backoffice Format field highlighted](/img/backoffice/distribution-field-downloadable-file-format.png)
