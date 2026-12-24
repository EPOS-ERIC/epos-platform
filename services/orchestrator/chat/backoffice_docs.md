## Source: docs/docusaurus/docs/documentation/guides/backoffice-user-guide.md

---
id: backoffice-user-guide
title: How to use the Backoffice
---

# The Backoffice

Use the Backoffice to create and review catalogue records. A **dataset** describes a resource; a **distribution** tells the Platform how people can access it.

## Get started

- **Joining an existing deployment:** [Request access to a group](./backoffice/join-a-group.md), then [publish a dataset](./backoffice/publish-a-dataset.md).
- **Setting up a new deployment:** [Set up the Backoffice](./backoffice/set-up-backoffice.md) (deployment administrators only).

## Other guides

- [Roles and access](./backoffice/roles-and-access.md) - who can edit, review, or manage a group.
- [Dataset fields](./backoffice/resource-fields.md) - describe dataset metadata and coverage.
- [Dataset distribution and web service fields](./backoffice/distribution-fields.md) - configure downloads, services, and request parameters.
- [Software application fields](./backoffice/software-application-fields.md) - describe a downloadable software application.
- [Software source code fields](./backoffice/software-source-code-fields.md) - describe a software repository and its build or runtime requirements.
- [Email notifications](./backoffice/notifications.md) - manage subscriptions and understand each notification.
- [Troubleshooting](./backoffice/troubleshooting.md) - fix common problems.

> **Example values:** The publishing walkthrough uses one Icelandic volcano imagery API. Its URL, parameter names, defaults, and response format belong to that API. Use values supported by your own service.

## Source: docs/docusaurus/docs/documentation/guides/backoffice/configure-dynamic-http.md

---
title: Configure a dynamic HTTP service
---

In this draft guide, we'll configure a dynamic HTTP service: an endpoint queried using a single longitude and latitude pair. We'll use a paleolatitude service as an example to show how the Platform can send a selected point to an API.

Dynamic HTTP is a Platform configuration, not a separate service protocol. If your API expects a bounding box instead of one point, use the [HTTP walkthrough](./publish-a-dataset.md#add-query-parameters) instead.

:::note[How to use this guide]
This guide uses a different dataset from the Iceland HTTP walkthrough; it does not continue that example. If you haven't already, [create and describe your dataset draft](./publish-a-dataset.md#2-create-the-dataset-record). Then follow the steps below using the details of the point-based service that provides your data. When you're ready, return to the walkthrough to [preview and submit your draft](./publish-a-dataset.md#6-preview-the-draft-on-the-platform).
:::

## Before you start

Before we start, find out how your service accepts a point and returns its data. Check its documentation or ask the person who maintains it for:

- The HTTPS endpoint, request method, response format, and any access restrictions.
- A working request and response, including a point where data is available. We'll use that point for the initial coordinate values.
- The exact longitude and latitude parameter names, their locations and accepted values, and any other required inputs.
- Which Platform views can interpret the response. A valid HTTP response is not necessarily suitable for a map, table, or graph.

## Example: calculated paleolatitude

We'll use the [Paleolatitude.org API](https://paleolatitude.org/dist/assets/resources/Paleolatitude_API_Manual.pdf), which calculates apparent polar wander paths for a selected location. Its request includes latitude, longitude, age bounds, and a model in the URL path. For example, `https://paleolatitude.org/api/paleolatitude/52/5/-1/0/9999/vaes/epos` returned JSON when checked.

We'll use these values to illustrate the configuration below. Your API may use different parameter names, locations, and defaults, so follow its documentation when configuring your own service.

## 1. Add a web-service distribution

We'll start by adding the access option to the dataset. A distribution describes one way people can access the data; it does not upload the data to the Platform.

1. In your dataset draft, select **Distributions**. Choose **Web service**, then select **Add distribution**.

   This screenshot from the HTTP walkthrough shows where to find these controls. Your dataset details will differ.

   ![Dataset editor with Distributions, Web service, and Add distribution highlighted](/img/backoffice/backoffice-guide-distribution-add.png)

2. Enter a title, description, and license for this access option. These will help users recognize the distribution and understand its terms.
3. Choose **HTTP** as the web service type and enable **Dynamic web service**. This tells the Platform that the request uses one longitude and latitude pair.

   ![Backoffice web service editor with Dynamic web service enabled](/img/backoffice/dynamic-guide-enable.png)

4. Under **Visible on**, select **MAP** to make the service available to the map and its dynamic point tool. The screenshot above shows dynamic mode before selecting the view. Select other views only after confirming their response-format requirements.

## 2. Configure the request

Now we'll tell the Platform where to send the request and how to identify each value in the URL.

1. Enter `https://paleolatitude.org/api/paleolatitude/{lat}/{lon}/{age}/{minAge}/{maxAge}/{model}/epos` as **Template URL**.
2. Choose `GET` as **Method** and enter `application/json` as **Format**. The placeholders in the URL refer to values we'll configure under **Parameters**. Each one must match a `PATH` parameter.

   ![Dynamic HTTP request configuration showing the Paleolatitude template URL, GET method and JSON format](/img/backoffice/dynamic-guide-request.png)

### Check the dynamic graph response

The map-point tool reads the native JSON response and builds a paleolatitude trace directly; it does not need a CoverageJSON converter. The response must contain a non-empty `paleolatitude` array with numeric `age` and `lat` fields for each point:

```json
{
  "plate": { "id": "315", "name": "Eurasia" },
  "paleolatitude": [
    { "age": 1.4, "lat": 51.53413, "lowerbound": 50.83852, "upperbound": 52.23854 }
  ]
}
```

The graph plots age against paleolatitude. `plate` is optional and its name is used in the result label. Numeric `lowerbound` and `upperbound` values are optional; error bars appear only when both are numeric for every point. An empty or missing array, or a non-null `error` or `message` field, produces no trace. This contract is specific to the current paleolatitude dynamic tool; an arbitrary JSON response will not work.

An ordinary **GRAPH** view is a separate path and may require a compatible representation or converter. Do not configure one as a prerequisite for the map-point graph.

## 3. Add the coordinate parameters

The API expects latitude and longitude as separate values in the URL path. We'll add one `FLOAT` parameter for each coordinate. Their semantic roles let the Platform recognize which value represents each coordinate.

1. Under **Parameters**, select **Add parameter** and choose `FLOAT`.
2. Set **Name** to `lat`, **Label** to **Latitude**, **Location** to `PATH`, and **Semantic role** to **Latitude**. Set **Default** to `52`.
3. Turn **Required** on. Leave **Read only**, **Multiple values**, and **Explode** off, and do not add allowed values.

   The default gives the request an initial latitude. Users will be able to select a different point.

   ![Latitude parameter with PATH location, Latitude role, required setting and default 52](/img/backoffice/dynamic-guide-latitude.png)

4. Add another `FLOAT` parameter for longitude. Set **Name** to `lon`, **Label** to **Longitude**, **Location** to `PATH`, **Semantic role** to **Longitude**, and **Default** to `5`. Turn **Required** on and leave the other settings as you did for latitude.

Dynamic HTTP requires exactly one editable, single-value coordinate parameter for each role, with a default. The `lat` and `lon` names are specific to this API; use the names your service expects.

## 4. Add the remaining parameters

The Paleolatitude request also expects age values and a model in its path. Add these as required `PATH` parameters, giving each a descriptive label:

| Name | Type | Default |
| --- | --- | --- |
| `age` | `INTEGER` | `-1` |
| `minAge` | `INTEGER` | `0` |
| `maxAge` | `INTEGER` | `9999` |
| `model` | `STRING` | `vaes` |

The supplied service metadata lists `besse-courtillot`, `kent-irving`, `torsvik`, and `vaes` as model choices. Add these as **Allowed values** if users should select a model. Your own service may need different parameters.

If your point-based API also accepts a calendar date range, configure its start and end `DATETIME` parameters as in the [HTTP date walkthrough](./publish-a-dataset.md#add-the-date-parameters), using your API's names, locations, defaults, and layout. The age values above are geological ages, not calendar dates, so don't assign them date roles. Dynamic coordinates identify one point; they are not the HTTP walkthrough's bounding box.

Add service documentation, provider, and contact points as appropriate, then select **Save**. Your distribution will be saved with the dataset draft. See [HTTP and parameter fields](./distribution-fields.md#http-configuration) for more information.

## 5. Check the draft

Let's check the distribution from a Platform user's point of view. Open the draft in [Platform Metadata Preview](./publish-a-dataset.md#6-preview-the-draft-on-the-platform), select the distribution, and double-click a point on the map when prompted by the dynamic tool. Check that a graph appears and compare the generated request and response with the maintainer's working example. Select another point and check that the coordinates change. Check each additional view you selected. If no graph appears, check the response contract above and ask the maintainer or deployment operator for help.

The example's native response has been checked against the contract above, but this draft has not yet been verified end to end in the Platform.

When your own preview looks right, return to the walkthrough to [submit the draft](./publish-a-dataset.md#review-and-publish).

## Source: docs/docusaurus/docs/documentation/guides/backoffice/configure-wfs.md

---
title: Configure a WFS service
---

In this guide, we'll connect a dataset to a Web Feature Service (WFS). A WFS provides geographic features and their properties, such as fault traces and their attributes. We'll use a fault model service as an example, then check its results in the Platform.

:::note[How to use this guide]
This guide uses a different dataset from the Iceland HTTP walkthrough; it does not continue that example. If you haven't already, [create and describe your dataset draft](./publish-a-dataset.md#2-create-the-dataset-record). Then follow the steps below using the details of the WFS that provides your data. When you're ready, return to the walkthrough to [preview and submit your draft](./publish-a-dataset.md#6-preview-the-draft-on-the-platform).
:::

## Before you start

Before we start, find out how your WFS provides the data. Check its documentation or ask the person who maintains it for a working GetFeature request and response, along with any access restrictions. It's also helpful to ask for its **GetCapabilities URL**: this returns a document describing the service's operations, feature types, and supported formats.

We'll need to know:

- Which HTTPS endpoint accepts GetFeature requests, and which version should you use: `1.1.0` or `2.0.0`?
- Which exact feature type names provide your dataset, and which one should be selected initially?
- Which response format should the Platform use, and does the request need an `outputFormat` parameter to obtain it?
- Are extra parameters needed, such as a coordinate reference system or a result limit? What values and defaults does the service accept?

## Example: European Fault Source Model

We'll use a WFS for the European Fault Source Model 2020, which provides geographic features describing faults. Its [GetCapabilities document](https://services.seismofaults.eu/EFSM20/ows?service=WFS&request=GetCapabilities) describes the service.

For this example, we'll request the `efsm20_cf_top` feature type using WFS version `2.0.0`. The service accepts `outputFormat=json` to return JSON. Your service may use different names and values, so follow its documentation when configuring your own distribution.

## 1. Add a web-service distribution

We'll start by adding the access option to the dataset. A distribution describes one way people can access the data; it does not upload the data to the Platform.

1. In your dataset draft, select **Distributions**. Choose **Web service**, then select **Add distribution**.

   This screenshot from the HTTP walkthrough shows where to find these controls. Your dataset details will differ.

   ![Dataset editor with Distributions, Web service, and Add distribution highlighted](/img/backoffice/backoffice-guide-distribution-add.png)

2. Enter a title, description, and license for this way of accessing the data. These will help users recognize the distribution and understand its terms.
3. Select **WFS** as the web service type. The WFS configuration fields will appear below.
4. Under **Visible on**, select the views compatible with your service's response. For this example, we'll choose **MAP** and **TABLE** because the service returns GeoJSON features with geometry and properties.

   ![Backoffice web service editor with WFS, Map, and Table selected](/img/backoffice/wfs-guide-type-views.png)

## 2. Configure the WFS connection

Now we'll tell the Platform where to request features and which features to use.

1. Enter the GetFeature endpoint under **GetFeature template URL**. For this example, we'll use `https://services.seismofaults.eu/EFSM20/ows`. Enter the endpoint without a query string; a complete GetCapabilities or GetFeature request includes additional query parameters and is not the value to paste here.
2. Choose `2.0.0` as the **Version**. This tells the Platform which WFS request syntax to use.
3. Enter `efsm20_cf_top` under **Feature types**. A feature type is a named collection of features offered by the service. Use its exact identifier, not its display title. If your dataset needs other types, add their names separated by commas.
4. Enter `efsm20_cf_top` again as the **Default feature type**. This will be the initial choice when no other feature type is selected.
5. Enter `application/geo+json` as the response **Format**. This describes the response; it does not itself tell the WFS which format to return. We'll configure that request value next.

   ![WFS configuration with the endpoint, version, feature type and response format outlined](/img/backoffice/wfs-guide-configuration.png)

## 3. Add the output format parameter

This WFS accepts an `outputFormat` parameter to select the response format. We'll configure it so the Platform can request the JSON response used in this example.

1. Under **Parameters**, select **Add parameter** and choose `STRING`.
2. Set **Name** to `outputFormat` and **Label** to **Output format**. Leave **Location** as `QUERY`.
3. Set **Semantic role** to **Format** and turn **Read only** on. This lets the Platform recognize and manage the output format rather than presenting it as an ordinary editable filter.
4. Set **Default** to `json`. This is the request value accepted by our example WFS; another service may expect a different value. See [parameter fields](./distribution-fields.md#parameters) for more information.

   ![Output format parameter with QUERY location, Format role, read-only setting and json default](/img/backoffice/wfs-guide-format-parameter.png)

The Platform supplies `SERVICE`, `REQUEST`, `VERSION`, and `typeName` or `typeNames` for WFS GetFeature requests, so you don't need to add those as parameters. WFS parameters use `PATH` or `QUERY`, not `HEADER`.

### Add a bounding-box filter

The example WFS accepts a `bbox` query value. We'll configure four editable coordinates and combine them into that value. These defaults cover part of Europe:

1. Add a `TEMPLATE` parameter named `bbox`, with label **Bounding box** and location `QUERY`. Turn **Required** on. Set **Template** to:

   ```text
   {{.west}},{{.south}},{{.east}},{{.north}},EPSG:4326
   ```

2. Under **Scalar parameters**, add four `FLOAT` inputs. Turn **Required** on for each, and leave **Read only** and **Multiple values** off.

   | Name | Label | Semantic role | Minimum | Maximum | Default |
   | --- | --- | --- | --- | --- | --- |
   | `west` | West | Minimum longitude | `-180` | `180` | `5` |
   | `south` | South | Minimum latitude | `-90` | `90` | `40` |
   | `east` | East | Maximum longitude | `-180` | `180` | `20` |
   | `north` | North | Maximum latitude | `-90` | `90` | `50` |

3. Add a `STRING` parameter named `srsName`, with location `QUERY` and default `EPSG:4326`. Turn **Read only** on. This requests the same coordinate system used in the example bounding box.

The template produces `bbox=5,40,20,50,EPSG:4326` initially. A direct GetFeature request with these values returned features; a box outside the dataset returned none. When configuring another WFS, confirm its accepted CRS and coordinate order: they can differ. The [HTTP bounding-box walkthrough](./publish-a-dataset.md#add-the-bounding-box-parameter) shows the same template editor, with different values.

### Add dates when supported

If your WFS accepts date inputs for the selected feature type, add editable `DATETIME` parameters using its actual request names and format, with **Start date** and **End date** semantic roles. Configure both roles together. Follow the [HTTP date-parameter steps](./publish-a-dataset.md#add-the-date-parameters), adapting names, location, defaults, and layout to your WFS. Do not copy those dates into this fault-model example: a suitable date filter has not been verified for it.

Add service documentation, provider, and contact points as appropriate, then select **Save**. Your distribution will be saved with the dataset draft.

## 4. Check the draft

Let's check the distribution from a Platform user's point of view. Open the draft in [Platform Metadata Preview](./publish-a-dataset.md#6-preview-the-draft-on-the-platform), then select the distribution in your group. Compare the selected feature type and response with the maintainer's working request, and check each view you selected.

The example displays fault traces on the map:

![Platform preview displaying the WFS draft and fault traces on the map](/img/backoffice/wfs-guide-preview.png)

For the bounding-box configuration above, enable **Coordinates** under **Advanced search filters**, change the bounds, and select **Apply**. Compare the resulting request and features with a direct GetFeature request. The screenshot above predates the bounding-box configuration.

If your service returns an XML exception or no features, check the endpoint, version, feature type name, format parameter, and any service-specific limits with the maintainer. When your own preview looks right, return to the walkthrough to [submit the draft](./publish-a-dataset.md#review-and-publish).

## Source: docs/docusaurus/docs/documentation/guides/backoffice/configure-wms.md

---
title: Configure a WMS service
---

In this guide, we'll connect a dataset to a Web Map Service (WMS). A WMS returns rendered map images that people can view in the Platform. We'll use a European seismic risk map as an example, then check how it appears on the map.

:::note[How to use this guide]
This guide uses a different dataset from the Iceland HTTP walkthrough; it does not continue that example. If you haven't already, [create and describe your dataset draft](./publish-a-dataset.md#2-create-the-dataset-record). Then follow the steps below using the details of the WMS that provides your data. When you're ready, return to the walkthrough to [preview and submit your draft](./publish-a-dataset.md#6-preview-the-draft-on-the-platform).
:::

## Before you start

Before we start, find out which map layers your WMS provides. Check its documentation or ask the person who maintains it for:

- The HTTPS **GetCapabilities URL**. This returns a document describing the service and its layers.
- A working GetMap request and any access restrictions.
- The exact layer and style identifiers for your dataset, and which ones should be selected initially.
- Any extra parameters needed for GetMap or GetFeatureInfo requests, including their names and accepted values.

## Example: European seismic risk

We'll use a WMS layer from the European Seismic Risk Model. It shows the geographic distribution of a seismic risk index. Its [GetCapabilities document](https://maps.eu-risk.eucentre.it/mapproxy/European_Risk_Index_Gridded/ows?service=WMS&request=GetCapabilities) lists the layer `seismic-risk` and style `default`; the repository also contains [metadata for the example](/examples/ogc-wms.ttl).

We'll use those values below. When configuring your own service, use the layer and style identifiers from its capabilities document or service maintainer.

## 1. Add a web-service distribution

We'll start by adding the access option to the dataset. A distribution describes one way people can access the data; it does not upload the data to the Platform.

1. In your dataset draft, select **Distributions**. Choose **Web service**, then select **Add distribution**.

   This screenshot from the HTTP walkthrough shows where to find these controls. Your dataset details will differ.

   ![Dataset editor with Distributions, Web service, and Add distribution highlighted](/img/backoffice/backoffice-guide-distribution-add.png)

2. Enter a title, description, and license for this access option. These will help users recognize the distribution and understand its terms.
3. Select **WMS** as the web service type. The WMS configuration fields will appear below.
4. Under **Visible on**, select **MAP**. This will offer the service on the Platform's map view.

   ![Backoffice web service editor with WMS and the Map view selected](/img/backoffice/wms-guide-type-views.png)

## 2. Configure the map layer

Now we'll tell the Platform where to find the service and which layer to show first.

1. Enter the complete capabilities document address under **GetCapabilities URL**. For this example, we'll use:

   ```text
   https://maps.eu-risk.eucentre.it/mapproxy/European_Risk_Index_Gridded/ows?service=WMS&request=GetCapabilities
   ```

2. Under **Layers**, enter `seismic-risk` as **Layer name**, and check **Default layer**. Use the layer's exact identifier, not its display title. The default layer is the one the Platform will select initially.
3. Under that layer's **Styles**, enter `default` and select **Default style**. This is the style we'll use initially for the example layer. Use **Add layer** or **Add style** for other options only if they belong to your dataset and should be available to users.

   ![WMS configuration with capabilities URL, seismic-risk default layer and default style outlined](/img/backoffice/wms-guide-configuration.png)

4. Choose whether users may change transparency and what its initial setting should be.
5. Add **GetMap parameters** or **GetFeatureInfo parameters** only if your service needs additional inputs. Ask its maintainer for the names and values; these operation parameters use `QUERY` location. See [WMS fields](./distribution-fields.md#wms-and-wmts-configuration) for more information.

### Spatial and temporal filters

WMS map requests include a bounding box for the area being rendered. Pan or zoom the map to request another area; do not copy the HTTP walkthrough's `bbox` template into GetMap parameters to replace the map client's bounding box. WMS version and CRS affect coordinate order.

The example layer's capabilities do not advertise a time dimension, so we won't add a date filter here. For a time-enabled WMS, ask its maintainer for a working GetMap request and supported time values. Add the documented input under **GetMap parameters**, and under **GetFeatureInfo parameters** too if that operation needs it. Configure only the syntax the service accepts; a single `TIME` value is not necessarily a pair of start and end parameters. Check the generated requests and map in preview before relying on the filter.

Add service documentation, provider, and contact points as appropriate, then select **Save**. Your distribution will be saved with the dataset draft.

## 3. Check the draft

Let's check the distribution from a Platform user's point of view. Open the draft in [Platform Metadata Preview](./publish-a-dataset.md#6-preview-the-draft-on-the-platform), then select the distribution in your group. The example's seismic risk layer will appear on the map.

![Platform preview displaying the WMS draft and seismic risk map](/img/backoffice/wms-guide-preview.png)

If your layer does not appear, check the capabilities URL, exact layer and style names, and service access with the maintainer. When your own preview looks right, return to the walkthrough to [submit the draft](./publish-a-dataset.md#review-and-publish).

## Source: docs/docusaurus/docs/documentation/guides/backoffice/configure-wmts.md

---
title: Configure a WMTS service
---

In this draft guide, we'll connect a dataset to a Web Map Tile Service (WMTS). A WMTS provides map images as tiles, which the Platform can show on its map. We'll use a satellite displacement service as an example.

:::note[How to use this guide]
This guide uses a different dataset from the Iceland HTTP walkthrough; it does not continue that example. If you haven't already, [create and describe your dataset draft](./publish-a-dataset.md#2-create-the-dataset-record). Then follow the steps below using the details of the WMTS that provides your data. When you're ready, return to the walkthrough to [preview and submit your draft](./publish-a-dataset.md#6-preview-the-draft-on-the-platform).
:::

## Before you start

Before we start, find out which tiles your WMTS provides. Check its documentation or ask the person who maintains it for:

- The HTTPS **GetCapabilities URL** and a working tile request. The capabilities document describes layers, styles, tile formats, and tile matrix sets.
- The exact layer and style identifiers for your dataset, and which ones should be selected initially.
- Whether the service and its coordinate system work with your deployment's map.
- Any access restrictions or additional parameters needed for the service.

## Example: displacement time series

We'll use a CNR-IREA WMTS that offers surface displacement time series products. Its [GetCapabilities document](https://insarmaps.irea.cnr.it:8443/geoserver/gwc/service/wmts?service=WMTS&request=GetCapabilities) lists the layer `SarData:dtslos_cnrirea_20160704_20250611_dldy`, style `dtslos_cnrirea_20160704_20250611_dldy`, and tile matrix set `EPSG:900913`.

We'll use that layer and style below. When configuring your own service, use the identifiers from its capabilities document or service maintainer.

## 1. Add a web-service distribution

We'll start by adding the access option to the dataset. A distribution describes one way people can access the data; it does not upload the data to the Platform.

1. In your dataset draft, select **Distributions**. Choose **Web service**, then select **Add distribution**.

   This screenshot from the HTTP walkthrough shows where to find these controls. Your dataset details will differ.

   ![Dataset editor with Distributions, Web service, and Add distribution highlighted](/img/backoffice/backoffice-guide-distribution-add.png)

2. Enter a title, description, and license for this access option. These will help users recognize the distribution and understand its terms.
3. Select **WMTS** as the web service type. The WMTS configuration fields will appear below.
4. Under **Visible on**, select **MAP**. This will offer the service on the Platform's map view.

   ![Backoffice web service editor with WMTS and the Map view selected](/img/backoffice/wmts-guide-type-views.png)

## 2. Configure the tile layer

Now we'll tell the Platform where to find the service and which layer to show first.

1. Enter the complete capabilities document address under **GetCapabilities URL**. For this example, we'll use:

   ```text
   https://insarmaps.irea.cnr.it:8443/geoserver/gwc/service/wmts?service=WMTS&request=GetCapabilities
   ```

2. Under **Layers**, enter `SarData:dtslos_cnrirea_20160704_20250611_dldy` as **Layer name**, and check **Default layer**. Use the exact identifier from the capabilities document, not the layer title. The default layer is the one the Platform will select initially.
3. Under that layer's **Styles**, select **Add style**, enter `dtslos_cnrirea_20160704_20250611_dldy`, and select **Default style**. This is the style we'll use initially for the example layer.

   ![WMTS editor with the capabilities URL, displacement layer and its default style outlined](/img/backoffice/wmts-guide-configuration.png)

4. Add **GetTile parameters** or **GetFeatureInfo parameters** only if your service needs additional inputs. Ask its maintainer for the names and values; these operation parameters use `QUERY` location. See [WMS and WMTS fields](./distribution-fields.md#wms-and-wmts-configuration) for more information.

### Spatial and temporal filters

WMTS requests identify tiles by matrix, row, and column rather than using the HTTP walkthrough's `bbox` query template. Pan or zoom the map to request tiles for another area. A successful tile display for this example has not yet been verified.

For a time-enabled layer, ask its maintainer for a working tile request and supported time values. Add any documented time input under **GetTile parameters**, and under **GetFeatureInfo parameters** too if that operation needs it. Check the generated requests and tiles in preview; the example's temporal filtering has not been verified. Do not assume every WMTS accepts a start and end date.

Add service documentation, provider, and contact points as appropriate, then select **Save**. Your distribution will be saved with the dataset draft.

## 3. Check the draft

Let's check the distribution from a Platform user's point of view. Open the draft in [Platform Metadata Preview](./publish-a-dataset.md#6-preview-the-draft-on-the-platform), select the distribution in your group, and check whether its tiles appear at different zoom levels. If they do not, check the capabilities URL, layer and style identifiers, supported tile matrix set, and service access with the maintainer.

The example service also describes a graph and a converted table format. Those require additional configuration; selecting **MAP** alone does not configure either. In the local preview, the capabilities document loaded but some tile requests were blocked by the browser, so successful tile display has not yet been verified.

When your own preview looks right, return to the walkthrough to [submit the draft](./publish-a-dataset.md#review-and-publish).

## Source: docs/docusaurus/docs/documentation/guides/backoffice/distribution-fields.md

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

## Source: docs/docusaurus/docs/documentation/guides/backoffice/join-a-group.md

---
title: Request access to a group
---

To create or edit a catalogue resource, you need permission to edit resources in its group. Signing in to the Backoffice creates your account, but it does not automatically give you access to a group. Let's request membership in the group responsible for your resource.

## 1. Open your memberships

Open the Backoffice select **Login** and sign in with your account. If you don't have one, create it with your email.

In the left navigation, select **My memberships**. This page shows your active memberships and pending requests. Select **Request membership** to open the request form.

![My Memberships page with Request membership highlighted](/img/backoffice/backoffice-guide-memberships.png)

## 2. Request a role

1. Choose the **Group** where you want to edit or review resources. For this example, we select **Volcano Observations**.
2. Choose a **Requested role**. Select `EDITOR` to create and edit drafts, or `REVIEWER` to review and publish submissions. See [roles and access](./roles-and-access.md#roles) for more info about each role.
3. Select **Submit request**.

![Request Membership form over the My Memberships page, with Volcano Observations and EDITOR selected](/img/backoffice/backoffice-guide-request-membership.png)

## 3. Wait for approval

At this point, return to **My memberships**. Your request will show **PENDING** while a group administrator reviews it. The administrator will then assign your roles, so the role you requested might be different from the one you were granted.

After approval, your membership will show **ACTIVE** and lists your assigned roles.

![My memberships page showing an ACTIVE Volcano Observations membership, the assigned EDITOR role, and the group card you can open](/img/backoffice/backoffice-guide-membership-active.png)

At this point you're ready to work in the group. Editors can create and edit resources by following [Publish a dataset](./publish-a-dataset.md) and reviewers can review and publish resources following [Review and publish](./publish-a-dataset.md#review-and-publish).

## Source: docs/docusaurus/docs/documentation/guides/backoffice/notifications.md

---
title: Backoffice email notifications
---

Use this guide to choose which Backoffice events you hear about and to find out who receives each email. Email notifications must be enabled in your deployment. Group subscriptions cover one group; global subscriptions cover events across groups. Direct emails about your own requests, access, or resources do not require a subscription.

## Manage your subscriptions

Let's choose the group events you want to receive. You need an **ACTIVE** membership in that group.

1. Open **My memberships** and find the group.
2. Expand **Notifications**. This will show the group's available email topics.
3. Select or clear the events you want to receive. Your selection will be saved as you make changes.

![Active membership with the Notifications section and group email topics highlighted](/img/backoffice/backoffice-guide-own-notifications.png)

A disabled topic requires a permission you do not have. Ask a group or global administrator if you need it; see [roles and access](./roles-and-access.md) for the available permissions.

## Manage another member's notifications

Administrators with notification-management permission can change subscriptions for other users. Before changing a setting, check the selected user and group; changes are saved as they are made.

### Group subscriptions

1. Open the group and select **Manage Group -> Members**.
2. Find an active member and select **Manage**. This will open the member's settings.
3. Under **Notifications**, select or clear the eligible group events for that member.

![Group member settings with notification topics and unavailable options highlighted](/img/backoffice/backoffice-notifications-group-admin.png)

### Global subscriptions

1. Select **Manage -> Members**, find the user, and select **Manage**.
2. Under **Global Notifications**, select or clear the eligible deployment-wide events. In the same dialog, expand **Notifications** on an active group membership to manage that group's subscriptions.

![Global user settings with group and global notification options highlighted](/img/backoffice/backoffice-notifications-global-admin.png)

Unavailable topics indicate that the selected user lacks a required permission. Global notification management requires `global.notification.manage`; group notification management requires `group.notification.manage` or `global.notification.manage`. The event descriptions below list recipient requirements.

## Not receiving emails?

If **Notifications** is absent on an active membership, ask your deployment administrator whether email is enabled. If options are available but messages do not arrive, check the subscription and spam folder, then ask the administrator to check mail delivery.

## Which events send email?

The following sections describe each subscription topic and direct email. A user must meet the listed permission requirements as well as have the relevant subscription for subscribed events.

## Group membership requests

**Trigger:** A user requests membership in a group.

**Who can subscribe:** Active group members who have `group.membership.manage`. A global administrator can also subscribe to requests across groups if they have `global.membership.manage`.

**Email contains:** Requester's name, group name, and links to review the request in group or global administration.

## Global membership requests

**Trigger:** A user requests membership in any group.

**Who can subscribe:** Global users with `global.membership.manage`.

**Email contains:** Requester's name, requested group, and links to review group or global requests.

## Group role requests

**Trigger:** A group member requests an additional role.

**Who can subscribe:** Active group members who have `group.role.manage`. The eligible global role-request subscribers can also receive the event.

**Email contains:** Requester's name, group name, requested role, and links to review group or global requests.

## Global role requests

**Trigger:** A member requests an additional role in any group.

**Who can subscribe:** Global users with `global.role.manage`.

**Email contains:** Requester's name, group name, requested role, and links to review group or global requests.

## Group resource submissions

**Trigger:** An editor submits a resource for review in a group.

**Who can subscribe:** Active group members with either `group.resource.publish` or `group.resource.reject`. Global subscribers need either `global.resource.publish` or `global.resource.reject`.

**Email contains:** Resource name, a link to the resource, submitter, group, resource type, resource ID, version ID, revision, and status.

## Global resource submissions

**Trigger:** A resource is submitted for review in any group.

**Who can subscribe:** Global users with either `global.resource.publish` or `global.resource.reject`.

**Email contains:** The same resource and submitter details as a group submission email.

## Group resource publications

**Trigger:** A reviewer publishes a resource in a group.

**Who can subscribe:** Active group members. The resource submitter also receives a direct email. Global users can subscribe to publications across groups.

**Email contains:** Resource name, a link to the resource, publisher, group, resource type, resource ID, version ID, revision, and status.

## Global resource publications

**Trigger:** A resource is published in any group.

**Who can subscribe:** Global users. Group subscribers and the resource submitter receive their own publication email.

**Email contains:** The same resource and publisher details as a group publication email.

## Conversion requests

**Trigger:** A user requests conversion of a web-service distribution.

**Who can subscribe:** Global users with `global.converter.manage`.

**Email contains:** Requester, dataset and distribution names and IDs, web-service type, requested visualizations, input format, service default URL when available, and the request message.

## Direct emails

Direct emails go to the person whose request, access, or resource changed. They do not appear as subscription options.

### Membership accepted

Sent to the requester when an administrator accepts a membership request. The email identifies the group and administrator and links to **My memberships**.

### Membership rejected

Sent to the requester when an administrator rejects a membership request. The email identifies the group and administrator and links to **My memberships**.

### Role request accepted

Sent to the requester when an administrator accepts a role request. The email identifies the group, requested role, and administrator and links to **My memberships**.

### Role request rejected

Sent to the requester when an administrator rejects a role request. The email identifies the group, requested role, and administrator and links to **My memberships**.

### Role assigned

Sent to the user when an administrator assigns a role. The email names the role and assigning administrator. It also identifies the group for group-scoped access.

### Permission assigned

Sent to the user when an administrator grants a direct permission. The email names the permission and granting administrator. It also identifies the group for group-scoped access.

### Resource published

Sent to the resource submitter when a reviewer publishes the resource. This direct email does not require a publication subscription.

### Resource rejected

Sent to the resource submitter when a reviewer rejects a submission. The email includes the resource identity, status, and rejection note when one was entered.

### Resource unpublished

Sent to the resource submitter when a published resource is unpublished. The email includes the resource identity and current status.

## Source: docs/docusaurus/docs/documentation/guides/backoffice/publish-a-dataset.md

---
title: Publish a dataset with an HTTP service
---

In this walkthrough, we'll integrate an existing web service that exposes your dataset into the Platform, check its results, and submit it for review. For the Platform to request the data, your service needs to be reachable by your EPOS deployment; the Backoffice does not upload or host it. We'll use an Iceland API as an example, but you'll use your own service's URL, format, and request parameters. You'll need the `EDITOR` role in a group under **Data**. A `REVIEWER` will then publish the submitted draft.

:::tip[New to the Backoffice?]
We'll use the Backoffice to add the catalogue record and the Platform to preview it. Open your deployment's Backoffice URL. If you have not joined a group yet, follow [Request access to a group](./join-a-group.md) first.
:::

## Before you start

Before we start, find the details your service needs for a request. Check its API documentation or ask the person who maintains it. We will need:

- The endpoint URL and request method, for example `GET https://api.vedur.is/epos/volcano/monitoring-data/eruption-images`.
- The response format, for example GeoJSON with media type `application/geo+json`.
- Each parameter's exact name, type, and location. For example, `volcano_name` is a text parameter sent in the URL query string.
- Which parameters are required, their accepted values, and defaults. For example, `format_type` accepts `GeoJSON` or `JSON` and defaults to `GeoJSON`.
- A working example request and response. For example, the Iceland API request with `bbox=63,-25,68.5,-10`, `start_time=1996-01-01`, `end_time=2099-01-01`, and `format_type=GeoJSON`, and the GeoJSON data it returns.

We'll use these details to configure the service connection, called a **distribution** in the Backoffice. If a detail of the service is unclear, check with the service maintainer; names and values need to match the API.

## 1. Open your group's resource list

Sign in to the Backoffice. The left navigation shows concepts such as **Data**, **Software**, and **Facilities**. A concept is a top-level section in the Platform, shown as a tab. Groups belong to a concept: for example, **Volcano Observations** is a group under **Data**, and its resources appear in that section of the Platform. See [how concepts and groups appear in the Platform](./set-up-backoffice.md#concepts-and-groups) for more detail.

1. Select **Data** in the left navigation. This will open the groups that organize data resources.
2. Select the group responsible for your dataset. We'll use **Volcano Observations**.
3. Check the page heading to confirm you're in the right group. From here, you'll be able to create a new resource owned by that group.

![Full Backoffice Data page with Volcano Observations selected and the Add New Resource button visible](/img/backoffice/backoffice-guide-group-list.png)

## 2. Create the dataset record

Now we'll add the dataset's catalogue record. This will describe the data for people browsing the Platform and help them find it; it does not contain or upload the data itself. Select **Add New Resource** to open the form.

1. Enter a title for your dataset. We'll use **Volcanic eruption images from Iceland**.
2. Select `dataset` as the resource type. This will tell the catalogue what kind of resource you're describing.
3. Enter a description of your dataset. We'll use **Provides images and metadata for selected eruptions.** Then select **Create**.

![Add New Resource dialog with the dataset title, type, group, and description filled in](/img/backoffice/backoffice-guide-create-dataset.png)

The new draft will open on the dataset detail page. You can use the left-side menu to navigate between parts of the dataset. The main panel will show the selected section; you can return to a section later using the menu.

## 3. Fill in the dataset form

The new dataset will be in **DRAFT** status, so it won't be in the public catalogue yet. Use the section menu on the left to move through the form. Let's start with **General Information**.

Enter the title and description if you haven't already added them. These will help people recognize the dataset and decide whether it is relevant. You can also use other fields to describe your dataset:

- **Keywords** are search terms that describe the dataset. Type each term and press **Enter** to add it. This example uses `IMO`, `volcanic plume`, and `volcano`.
- **Accrual periodicity** describes how often the dataset is updated. Choose the option that fits your dataset; we'll use **Irregular** because this example has no fixed update schedule.
- **Access Right** describes access to the data. Choose the option that fits your data; we'll use **Public**. This does **not** publish the draft.

![Full Backoffice draft page with General Information fields being edited](/img/backoffice/backoffice-guide-dataset-general-editing.png)

![Accrual periodicity and Access Right fields in the dataset form](/img/backoffice/backoffice-guide-dataset-general-fields.png)

Add any other metadata that applies to your resource. These fields describe the dataset; they are separate from the parameters the Platform will send to your service. When you're ready, choose **Save** in the left-side **Actions** area. Your work will be saved as a draft, ready for you to continue editing.

Next, select **Spatial Coverage** in the left-side menu. This describes where the dataset's contents are located. Enter your dataset's geographic extent as WKT. For this example, we'll use:

```text
POLYGON ((-25 63, -25 68.5, -10 68.5, -10 63, -25 63))
```

WKT coordinates use longitude-latitude order. The map preview will help you check that the shape appears in the right place.

![Draft dataset with the Spatial Coverage form and WKT map preview](/img/backoffice/backoffice-guide-dataset-coverage-editing.png)

Select **Temporal Coverage** in the left-side menu. Choose the type of time range that describes your dataset and enter its extent. For this example, choose **Calendar dates** and use 1996-01-01 to 2016-01-01 UTC, covering the example response's records through 2015. Check the actual extent of your dataset and update it as needed. These dates describe the dataset's contents; the HTTP query's start and end defaults are separate settings.

Use the other sections (identifiers, contacts, providers, and categories) when they apply. If an organization or contact is missing, see [shared organizations and contact points](./set-up-backoffice.md#shared-organizations-and-contact-points). See [dataset fields](./resource-fields.md#dataset-general-information) for more information about what each field represents.

## 4. Add a web-service distribution

The following steps configure an HTTP service for the Iceland dataset. If your dataset uses another service type, follow the matching guide to configure your own distribution, then return to [preview and submit](#6-preview-the-draft-on-the-platform):

- [WFS](./configure-wfs.md) - geographic features and their properties.
- [WMS](./configure-wms.md) - rendered map images.
- [WMTS](./configure-wmts.md) - tiled map images.
- [Dynamic HTTP](./configure-dynamic-http.md) - data requested for a single map point.

Each guide uses a different example, not the Iceland dataset. If you are unsure which type your service uses, ask its maintainer.

A **distribution** tells the Platform how people can access a dataset. A dataset can have more than one distribution; here we'll add one that connects it to the Iceland API. When someone will open the distribution card on the Platform GUI, a request will be sent to that service in real time and the Platform will display its response.

1. In the dataset section menu, select **Distributions**. This is where you connect the catalogue record to its data access method.
2. Choose **Web service**, then select **Add distribution**.

   ![Dataset editor with Distributions, Web service, and Add distribution highlighted](/img/backoffice/backoffice-guide-distribution-add.png)

3. Enter the distribution title, description, and license. These describe this way of accessing the data, which may have its own details and terms.

   ![Dataset editor with the example distribution title, description, and license highlighted](/img/backoffice/backoffice-guide-distribution-metadata.png)

4. Choose the web service type that matches your service. We'll use **HTTP** for this custom API. The Platform also supports standard types such as WFS, WMS, and WMTS; see [Web service types](./distribution-fields.md#web-service) if you're unsure which to choose. Our API accepts a bounding box, so we'll leave **Dynamic web service** off; that option is for services that accept one coordinate pair. See [Dynamic web service](./distribution-fields.md#dynamic-web-service) for details.

   ![Dataset editor with HTTP web service type and the disabled Dynamic web service option highlighted](/img/backoffice/backoffice-guide-distribution-service-type.png)

5. Under **Visible on**, select the views compatible with your service. We'll choose **MAP** and **TABLE**. These options tell the Platform which views to offer on the service card; they do not change the service or its response. The Platform can show the data only if it can interpret the response for each selected view. See [choosing views for a service](./distribution-fields.md#visible-on) for details.

   ![Dataset editor with the Visible on choices highlighted and Map and Table selected](/img/backoffice/backoffice-guide-distribution-visible-on.png)

6. Enter your service's **Template URL**, **Method**, and response **Format**. These tell the Platform where to send its request, which HTTP method to use, and how to interpret the response. We'll use `https://api.vedur.is/epos/volcano/monitoring-data/eruption-images`, `GET`, and `application/geo+json`. We'll leave **Request Body** empty because this example sends its values in the URL.

   ![Dataset editor with the Iceland API URL, GET method, and GeoJSON response format highlighted](/img/backoffice/backoffice-guide-distribution-http.png)

:::caution[Use your API's contract]
This Iceland API is only an example. Its URL, parameter names, coordinate order, and defaults are specific to this service. When describing your own service, use the details from its API documentation.
:::

## 5. Configure query parameters {/* #add-query-parameters */}

Parameters tell the Platform what values to send with a request. We'll add a simple text input first, then use the same pattern for the format and dates. The bounding box takes a few more steps because the API expects four coordinates joined into one value. The exact names and values here belong to the Iceland API; follow your own API's documentation when configuring another service.

### First, add a text parameter

1. In **Parameters**, select **Add parameter** and choose a type that matches your API input. We'll choose `STRING` for a text value.
2. Set **Name** to the API's exact query key. We'll use `volcano_name`.
3. Set **Label** to a friendly name Platform users will see. We'll use **Volcano name**.
4. Choose the location where your API expects the value. We'll leave **Location** as `QUERY` because this API expects it in the URL query string.
5. Turn **Required** on if your API needs the value. We'll leave it off because this filter can be omitted. We'll also leave **Semantic role** unset: this is a regular text filter, not a value the Platform needs to recognize specially.

![Parameters editor with the optional volcano_name string parameter selected and its name, label, query location, and required setting visible](/img/backoffice/backoffice-guide-parameters.png)

This will add an optional **Volcano name** filter to the service card. When a user enters a name, the Platform will send it as `volcano_name=...`; leaving it blank will not restrict the request.

To see the filter, select **Save** in the Backoffice, then open the draft in the Platform with **Metadata Preview** enabled. Under **Data**, open your group and select the draft distribution. You'll find **Volcano name** under **Advanced search filters**. See [Preview the draft on the Platform](#6-preview-the-draft-on-the-platform) for the full preview steps. We haven't configured all the parameters yet, so we'll finish those before checking the results.

![Platform draft distribution card with the Volcano name filter highlighted](/img/backoffice/backoffice-platform-volcano-filter.png)

### Add a format parameter {/* #format_type */}

If your API accepts a parameter that decides the output response format (like `json` or `xml`), describe it using the values your API supports. For this example, we'll add another `STRING` parameter:

- **Name:** `format_type` - the API's query key.
- **Label:** **Formatted result** - the text shown to Platform users.
- **Location:** `QUERY`.
- Set **Semantic role** to **Format**. This lets the Platform recognize this parameter as the way to specify the output format of a request.
- **Allowed values:** `GeoJSON` and `JSON`. These are the values this API accepts for `format_type`.
- **Default:** `GeoJSON`. Add the allowed values first, then set the default to one of them.
- **Required:** off. The Platform uses the configured default `GeoJSON` when no format is selected; when a format is selected, it sends that value instead. The distribution's `application/geo+json` **Format** describes a response format; it does not set the API's own default. See [format and allowed-value fields](./distribution-fields.md#parameters).
- **Read only:** on. This prevents users from editing the format parameter on the service card. The Platform can then use it to request supported output formats and show each response in compatible views. Parameters with the **Format** role must always be read-only.

![Full Backoffice draft editor showing the format parameter fields and allowed values](/img/backoffice/backoffice-guide-format-parameter-editing.png)

![Close-up of the format parameter showing its Format role, read-only setting, GeoJSON default, and allowed values](/img/backoffice/backoffice-guide-format-parameter-detail.png)

Save the draft, then open it in the Platform with **Metadata Preview** enabled. Select **Download** on the service card to see **GeoJSON** and **JSON** listed as available formats.

![Platform draft download popup showing GeoJSON and JSON formats](/img/backoffice/backoffice-platform-download-formats.png)

### Add the bounding-box parameter

This API expects one `bbox` value, for example `bbox=63,-25,68.5,-10`. A `STRING` could hold that text, but the Platform would see it as one value. It could not connect the four coordinates to separate map controls or validate each one. We need four coordinate inputs, then need to combine them in the order the API expects. A `TEMPLATE` parameter lets us do exactly this.

With a template, each coordinate is a separate scalar parameter. The Platform will recognize each by its semantic role and use them as map-bound controls; the template will join their values into the single `bbox` value for the request. See [how template parameters work](./distribution-fields.md#build-composite-values) for more detail.

If your API also combines coordinates into one value, adapt the template and its inputs to your API's expected order. For this example, we'll add a required `TEMPLATE` parameter:

- **Name:** `bbox` - the API's query key.
- **Label:** **Bounding box**.
- **Location:** `QUERY`.
- **Required:** on, so the Platform must have a complete bounding-box value for the request. The scalar defaults below supply it initially; users can change them. This is a choice for our example, not a claim that every API requires a bounding box.
- **Template:**

  ```text
  {{.minlatitude}},{{.minlongitude}},{{.maxlatitude}},{{.maxlongitude}}
  ```

The placeholders refer to the scalar parameters you'll add inside the template. Keep them in the order required by this API: minimum latitude, minimum longitude, maximum latitude, then maximum longitude.

Under **Scalar parameters**, choose `FLOAT` and select **Add** for each coordinate. Configure each child as you would a regular parameter: give it a name and label, choose its semantic role, and set its required state, limits, and default. The role connects it to the correct map-bound control; limits prevent invalid coordinates, and defaults set the starting map area. We'll add four scalars with the following settings:

![Backoffice template editor showing the Scalar parameters section, FLOAT selector, Add button, and a minlatitude input being configured](/img/backoffice/backoffice-guide-bbox-template-editing.png)

#### `minlatitude`

Set **Name** to `minlatitude`, **Label** to **Minimum latitude**, **Semantic role** to **Minimum latitude**, and turn **Required** on. Set **Minimum** to `-90`, **Maximum** to `90`, and **Default** to `63`.

#### `minlongitude`

Set **Name** to `minlongitude`, **Label** to **Minimum longitude**, **Semantic role** to **Minimum longitude**, and turn **Required** on. Set **Minimum** to `-180`, **Maximum** to `180`, and **Default** to `-25`.

#### `maxlatitude`

Set **Name** to `maxlatitude`, **Label** to **Maximum latitude**, **Semantic role** to **Maximum latitude**, and turn **Required** on. Set **Minimum** to `-90`, **Maximum** to `90`, and **Default** to `68.5`.

#### `maxlongitude`

Set **Name** to `maxlongitude`, **Label** to **Maximum longitude**, **Semantic role** to **Maximum longitude**, and turn **Required** on. Set **Minimum** to `-180`, **Maximum** to `180`, and **Default** to `-10`.

![Close-up of the required bbox template and the names of all four scalar coordinates; their roles, bounds, and defaults are listed below](/img/backoffice/backoffice-guide-bbox-template-detail.png)

Save the draft and open it in Platform Metadata Preview. The service card now has **Coordinates** controls with the four defaults. Turn on the switch beside them to edit the bounds.

![Platform draft service card showing the four bounding-box coordinate controls](/img/backoffice/backoffice-platform-bbox-filter.png)

### Add the date parameters

If your API accepts start and end dates, add `DATETIME` parameters using its names, requirements, and date format. Set their semantic roles to **Start date** and **End date** so the Platform connects them to its date controls. For this example, we'll add two parameters with these settings:

For the start date:

- **Name:** `start_time` - the API's query key.
- **Label:** **Start time in format YYYY-MM-DD** - the text shown to Platform users.
- **Location:** `QUERY`.
- Set **Semantic role** to **Start date**. This connects the parameter to the Platform's start-date control.
- Turn **Required** on.
- **Default:** `1996-01-01 00:00` UTC.
- **Layout:** `YYYY-MM-DD`.

For the end date, add another `DATETIME` parameter:

- **Name:** `end_time` - the API's query key.
- **Label:** **End time in format YYYY-MM-DD** - the text shown to Platform users.
- **Location:** `QUERY`.
- Set **Semantic role** to **End date**. This connects the parameter to the Platform's end-date control.
- Turn **Required** on.
- **Default:** `2099-01-01 00:00` UTC.
- **Layout:** `YYYY-MM-DD`.

**Layout** controls how the date a user selects is written into the request value. For example, if the user selects 13 March 2016 and the layout is `YYYY-MM`, the API will receive `2016-03` rather than the full date. This API expects the full year-month-day value, so we'll use `YYYY-MM-DD`. See [date layout](./distribution-fields.md#format-date-values) for details.

![Editable start_time parameter in a draft, showing its Start date role, required setting, default, and YYYY-MM-DD layout](/img/backoffice/backoffice-guide-date-parameter.png)

Save the draft again and reopen it in Platform Metadata Preview. The service card now also has start and end date controls. Turn on their switch to edit the dates. The Platform displays these times in your local time zone.

![Platform draft service card showing the start and end date controls](/img/backoffice/backoffice-platform-date-filter.png)

## 6. Preview the draft on the Platform

Now we'll check the draft from a Platform user's point of view. A draft is private, so sign in to the Platform with the same account you used in the Backoffice.

1. Open the Platform in another tab and choose in the top right **Login -> Login / Register**.
2. Sign in with the same account you used to create the draft. When prompted, activate the **Metadata Preview** mode to see drafts that are not public yet.
3. In the preview status menu in the top right, include **Draft** so to be able to see all the drafts you have access to.
4. Under the **Data** tab, open your group. We'll use **Volcano Observations**. Select your distribution marked **DRAFT** to load its results.
5. Check the views and filters you configured against the expected service response. Use your service-specific guide for checks that apply to your distribution.

### Check the Iceland HTTP example

For the Iceland example, check the map or **TABLE**. Use **Advanced search filters** to enable the coordinate and date controls, narrow the northern bound or end date, then select **Apply**. If you want to return to the configured values, select **Set to defaults**.

![Full Platform page showing Metadata Preview, the draft distribution, and map results](/img/backoffice/backoffice-platform-draft-map.png)

To compare the Iceland request with a known working request, select **Set to defaults** if needed, then select **Download** on the service card. In the download dialog, select the link icon under **Copy URL** for the native GeoJSON format and paste it into a text editor. Compare the endpoint and decoded query values; URL-encoded characters and parameter order may differ. The copied URL describes the provider request that the system builds and executes with the default or user provided parameters.

![Platform download dialog for the published Iceland example, with the GeoJSON Copy URL icon outlined](/img/backoffice/backoffice-platform-copy-url.png)

If the Platform reports an error, inspect the notification for its request URL and response details. See [Backoffice troubleshooting](./troubleshooting.md#the-service-returns-no-map-results) if results are missing.

## 7. Submit the draft and publish it {/* #review-and-publish */}

### Send your draft for review

Does the preview look right? Go back to the Backoffice and open your draft. Select **Submit** to send it for review. Its status will change to **SUBMITTED**; it won't be public yet, and you won't be able to edit it while it is under review.

![Draft editor with the Submit button outlined in red in the left-side Actions area](/img/backoffice/backoffice-guide-submit-draft.png)

### Wait for the review

Members subscribed to group submission notifications who have permission to publish or reject resources will receive an email. A reviewer will open the submitted version and check its metadata and service.

If everything is ready, the reviewer will select **Publish**.

![Backoffice review page showing the submitted resource and reviewer actions](/img/backoffice/backoffice-review-submission.png)

### If rejected, make requested changes and resubmit

If something needs fixing, the reviewer will select **Reject** and add a note describing the changes needed. The resource status will become **REJECTED**, the note will stay on the record, and you'll receive it by email.

Open the rejected resource in the Backoffice and read the reviewer note. Select **Revert to Draft** to make the version editable again.

![Rejected draft showing the reviewer's note and the highlighted Revert to Draft action](/img/backoffice/backoffice-guide-rejected-note.png)

Make the requested changes, select **Save**, then select **Submit** again. The updated version will go back to the reviewers; it will become public only after they publish it.

### After publication: available in the Platform

Once reviewers publish the resource, it will be public. Anyone will be able to find and open it in the Platform without signing in or enabling Metadata Preview.

![Full signed-out Platform page showing the published Iceland service and map results](/img/backoffice/backoffice-platform-published.png)

## That's the publishing cycle

And that's the core cycle for publishing a resource on the Platform: connect your existing service, describe it, preview it, submit it for review, and publish it. This guide covered the main steps; you can customize many other resource and service fields to fit your data.

Explore the [dataset field reference](./resource-fields.md), [dataset distribution and web service fields](./distribution-fields.md), and the [software application](./software-application-fields.md) and [software source code](./software-source-code-fields.md) field references for other resource types.

## Source: docs/docusaurus/docs/documentation/guides/backoffice/resource-fields.md

---
title: Dataset fields
toc_max_heading_level: 4
---

This page explains what each dataset field represents in EPOS, how it relates to EPOS-DCAT-AP v3, and where it is entered or displayed. Fields marked with `*` in the Backoffice are required. For the detailed service configuration, see [dataset distribution and web service fields](./distribution-fields.md).

## Dataset general information

#### Title

The dataset title is its required catalogue name ([`dct:title`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#dataset.title) in EPOS-DCAT-AP v3). The Platform catalogue currently shows distribution cards, so the **Name** in its details popup is the distribution name, not this dataset title.

![Dataset title highlighted in the Backoffice draft](/img/backoffice/dataset-field-title-backoffice.png)

#### Description

The required description is free text about the dataset ([`dct:description`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#dataset.description)), not about one way of accessing it. The Platform details popup's **Description** belongs to a distribution card, so it does not display this dataset field.

![Dataset description highlighted in the Backoffice draft](/img/backoffice/dataset-field-description-backoffice.png)

#### Keywords

Keywords are searchable words or tags describing the dataset ([`dcat:keyword`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#dataset.keyword)). Add each term by entering it and pressing **Enter**; the Platform details popup displays them under **Keywords**.

![Dataset keywords highlighted in the Backoffice draft](/img/backoffice/dataset-field-keywords-backoffice.png)
![Matching keywords highlighted in the Platform draft details](/img/backoffice/dataset-field-keywords-platform.png)

#### Data sources

This field is a list of URLs identifying source material; add or remove entries as needed. The Platform details popup displays these as **Data Sources**. EPOS-DCAT-AP v3 has no directly corresponding property for this URL list.

![Dataset data sources highlighted in the Backoffice draft](/img/backoffice/dataset-field-data-sources-backoffice.png)
![Matching data source highlighted in the Platform draft details](/img/backoffice/dataset-field-data-sources-platform.png)

#### Accrual periodicity

This records how often the dataset is updated. The API supports all 17 terms in the [DCMI Collection Description Frequency Vocabulary](https://www.dublincore.org/specifications/dublin-core/collection-description/frequency/); choose **Irregular** when updates occur at uneven intervals. It corresponds to optional [`dct:accrualPeriodicity`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#dataset.frequency) (`dct:Frequency`) in EPOS-DCAT-AP v3, and the Platform details popup shows it as **Update Frequency**.

![Dataset accrual periodicity highlighted in the Backoffice draft](/img/backoffice/dataset-field-accrual-periodicity-backoffice.png)
![Matching update frequency highlighted in the Platform draft details](/img/backoffice/dataset-field-accrual-periodicity-platform.png)

#### Quality annotation

This field stores a URL to a quality statement. EPOS-DCAT-AP v3 models quality statements with [`dqv:hasQualityAnnotation`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#dataset.hasqualityannotation) pointing to an `oa:Annotation`; the Backoffice URL is a simpler value, not that full annotation structure. The Platform details popup displays the URL as **Quality Assurance**.

![Dataset quality annotation highlighted in the Backoffice draft](/img/backoffice/dataset-field-quality-annotation-backoffice.png)
![Matching quality assurance link highlighted in the Platform draft details](/img/backoffice/dataset-field-quality-annotation-platform.png)

#### Access Right

This describes whether the dataset is publicly accessible or has access restrictions. Choose a value from the [Access right vocabulary](https://publications.europa.eu/resource/authority/access-right). In EPOS-DCAT-AP v3, this is the optional [`dct:accessRights`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#dataset.accessrights) property, with range `dct:RightsStatement`. It is separate from publication status and Backoffice group permissions; the Platform details popup does not show this dataset-level field yet.

![Dataset access right highlighted in the Backoffice draft](/img/backoffice/dataset-field-access-right-backoffice.png)

#### Version

This is the data owner's version designation; it is optional [`dcat:version`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#dataset.version) in EPOS-DCAT-AP v3. The Platform details popup displays it as **Dataset Version**.

![Dataset version highlighted in the Backoffice draft](/img/backoffice/dataset-field-version-backoffice.png)
![Matching dataset version highlighted in the Platform draft details](/img/backoffice/dataset-field-version-platform.png)

#### Created (UTC)

This is the date the dataset was first created, recorded in UTC; it corresponds to optional [`dct:created`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#dataset.created) in EPOS-DCAT-AP v3. The current Platform details popup does not display it.

![Dataset creation time highlighted in the Backoffice draft](/img/backoffice/dataset-field-created-backoffice.png)

#### Updated (UTC)

This is the date the dataset was most recently changed, recorded in UTC; it corresponds to optional [`dct:modified`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#dataset.modified) in EPOS-DCAT-AP v3. The current Platform details popup does not display it.

![Dataset update time highlighted in the Backoffice draft](/img/backoffice/dataset-field-updated-backoffice.png)

## Spatial Coverage

#### WKT geometry

This is the geographic region covered by the dataset ([`dct:spatial`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#dataset.spatial), a recommended Dataset property whose value is a Location). The WKT geometry `POINT (-17.38 64.50)` uses longitude then latitude in EPSG:4326. The Platform uses this coverage for spatial discovery: a bounding-box or custom-polygon search returns the dataset when the search area intersects its coverage. Check the map preview for swapped coordinates. The Platform details popup shows the parsed spatial coverage/map; this is metadata about the dataset, not the service's [request parameters](./distribution-fields.md#parameters).

![Dataset WKT geometry highlighted in the Backoffice draft](/img/backoffice/dataset-field-wkt-geometry-backoffice.png)
![Matching spatial coverage map highlighted in the Platform draft details](/img/backoffice/dataset-field-wkt-geometry-platform.png)

## Temporal Coverage

Temporal coverage describes the period represented by the dataset and corresponds to recommended [`dct:temporal`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#dataset.temporal) (`dct:PeriodOfTime`) in EPOS-DCAT-AP v3. Choose **Calendar dates** or **Geological ages**; this selector only determines which inputs apply and is not itself a separate profile property. The Platform uses temporal coverage in date-range search and returns the dataset when the search period overlaps its coverage. The Platform details popup displays the service card's temporal coverage when present.

#### Coverage type

Choose **Calendar dates** to enter a date range or **Geological ages** to enter an age range in millions of years ago; this Backoffice-only selector controls which range fields are active. EPOS-DCAT-AP v3 represents temporal coverage as a `dct:PeriodOfTime`. The Platform does not show the selector itself.

![Temporal coverage type highlighted in the Backoffice draft](/img/backoffice/dataset-field-coverage-type-backoffice.png)

#### Start time (UTC)

For **Calendar dates**, this is the start of the period covered by the dataset. It is the beginning of the [`dct:temporal`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#dataset.temporal) PeriodOfTime in EPOS-DCAT-AP v3. The Platform details popup presents the parsed temporal coverage range rather than a separate start-time field.

![Dataset start time highlighted in the Backoffice draft](/img/backoffice/dataset-field-coverage-start-time-backoffice.png)
![Matching temporal coverage range highlighted in the Platform draft details](/img/backoffice/dataset-field-coverage-start-time-platform.png)

#### End time (UTC)

For **Calendar dates**, this is the end of the period covered by the dataset. Together with the start, it forms the [`dct:temporal`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#dataset.temporal) PeriodOfTime in EPOS-DCAT-AP v3. The Platform details popup presents the parsed temporal coverage range rather than a separate end-time field.

![Dataset end time highlighted in the Backoffice draft](/img/backoffice/dataset-field-coverage-end-time-backoffice.png)
![Matching temporal coverage range highlighted in the Platform draft details](/img/backoffice/dataset-field-coverage-end-time-platform.png)

#### Start age (MYA)

For **Geological ages**, enter the older boundary in millions of years ago. It describes one boundary of the dataset's temporal period. This field is currently not mapped to any EPOS-DCAT-AP v3 field. The Platform details popup does not show this boundary as a separate field.

![Dataset start age highlighted in the Backoffice draft](/img/backoffice/dataset-field-coverage-start-age-backoffice.png)

#### End age (MYA)

For **Geological ages**, enter the younger boundary in millions of years ago. Together with the start age it describes the covered period. This field is currently not mapped to any EPOS-DCAT-AP v3 field. The Platform details popup does not show this boundary as a separate field.

![Dataset end age highlighted in the Backoffice draft](/img/backoffice/dataset-field-coverage-end-age-backoffice.png)

## Persistent Identifiers

Use **Add identifier** to add an identifier type and value in Backoffice. In EPOS-DCAT-AP v3 this maps to [`adms:identifier`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#dataset.otheridentifier).

#### Type

Choose the identifier scheme, such as **DOI**, when adding an identifier. In the profile, the scheme is part of an `adms:Identifier` associated through [`adms:identifier`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#dataset.otheridentifier). The identifiers are not shown as separate fields in the Platform, which instead only renders DOI values.

![Persistent identifier type highlighted in the Backoffice draft](/img/backoffice/dataset-field-identifier-type-backoffice.png)

#### Identifier value

The identifier value, such as `10.1234/example`, is required with its type. It forms the value of the `adms:Identifier` linked to the Dataset by [`adms:identifier`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#dataset.otheridentifier) in EPOS-DCAT-AP v3. The Platform details popup displays DOI values under **Persistent Identifier(s)**.

![Persistent identifier value highlighted in the Backoffice draft](/img/backoffice/dataset-field-identifier-value-backoffice.png)
![Matching persistent identifier highlighted in the Platform draft details](/img/backoffice/dataset-field-identifier-value-platform.png)

## Contact Points

Contact points are people or organizations readers can contact with questions or comments about the dataset ([`dcat:contactPoint`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#dataset.contactpoint), recommended by EPOS-DCAT-AP v3). Search the existing contact-point catalogue, add the relevant entries, and verify **Selected Contact Points**. If an entry is missing, see [shared organizations and contact points](./set-up-backoffice.md#shared-organizations-and-contact-points). Contact Points are treated as sensitive information so the access to any of them is only allowed to authorized users. Unauthorized users can still send questions to them without knowing the actual email addresses using the "Contact Us" form in the details popup of a service.

![Backoffice dataset draft with two sample contact points selected](/img/backoffice/dataset-field-contact-points-backoffice.png)

## Providers

Dataset providers are the organizations responsible for producing the dataset, corresponding to [`dct:creator`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#dataset.creator) in EPOS-DCAT-AP v3, whose range includes `schema:Organization`. Search **Available Providers** by organization name, add the intended organization, then verify **Selected Providers**. If it is missing, see [shared organizations and contact points](./set-up-backoffice.md#shared-organizations-and-contact-points). The Platform details popup displays these as **Data Provider(s)**. This differs from the service provider, the organization responsible for making data accessible through a web service; set that separately in the distribution's [Other web service details](./distribution-fields.md#other-web-service-details).

![Backoffice draft with Example Volcano Research Organization in Selected Providers](/img/backoffice/dataset-field-providers-backoffice.png)
![Platform draft details popup with the same organization under Data Provider(s)](/img/backoffice/dataset-field-providers-platform.png)

## Categories

Categories describe the dataset's subject ([`dcat:theme`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#dataset.category), a recommended property whose value is a SKOS concept). Available categories are specific to the resource group and organized as a tree. Select terms from that tree under **Available Categories**, then verify **Selected Categories**. Users with the required permissions can create and edit the group's category tree; if it is empty or needs changes, ask a group administrator. The Platform service card shows the selected category under **Categories**.

![Backoffice draft with Volcanology in Selected Categories](/img/backoffice/dataset-field-categories-backoffice.png)
![Platform draft service card with Volcanology highlighted under Categories](/img/backoffice/dataset-field-categories-platform.png)

## Distributions

A distribution is an available form of a dataset, such as a downloadable file or web service; EPOS-DCAT-AP v3 links it from the Dataset with recommended [`dcat:distribution`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#dataset.distribution). The Platform catalogue shows a service card for a distribution, not a standalone dataset card. See [dataset distribution and web service fields](./distribution-fields.md) for downloadable files, HTTP APIs, and OGC services.

![Platform catalogue showing the draft service card that represents the dataset's distribution](/img/backoffice/dataset-field-distributions-platform.png)

## Source: docs/docusaurus/docs/documentation/guides/backoffice/roles-and-access.md

---
title: Backoffice roles and access
---

Use this guide to find the role you need, check your access, or review requests as an administrator. A **group** organizes resources and scopes access; a **membership** connects your account to a group. Your roles and any direct permissions determine what you can do.

## Which role do I need?

- To prepare a dataset or configure its service, request `EDITOR`.
- To check submitted records and publish them, request `REVIEWER`.
- To approve group membership requests or manage group settings, ask for `GROUP_ADMIN`.
- `ADMIN` is for deployment-wide administration, not dataset contribution.

For your first membership, follow [Request access to a group](./join-a-group.md). An administrator will review your request and assign roles; the role you request is not guaranteed.

## Roles

Roles grant sets of permissions. You can have more than one role in a group, and an administrator can also grant individual permissions directly.

### Global admin (`ADMIN`)

This role applies across the deployment. Administrators can manage groups, users, access, shared catalogue settings, and resource workflows across groups.

### Group admin (`GROUP_ADMIN`)

This role applies within its assigned group. Group admins can manage group membership and roles, categories, and group resources, including publishing and unpublishing.

### Editor (`EDITOR`)

This role applies within its assigned group. Editors can create and edit drafts, preview them on the Platform, submit them for review, and manage draft workflow actions in that group.

### Reviewer (`REVIEWER`)

This role applies within its assigned group. Reviewers can review submitted versions and publish or reject them.

## Check your access

Open **My memberships** and find your group. **Assigned roles** shows your roles; expand **Role permissions** to see the permissions they grant, or **Direct permissions** to see permissions granted separately. These lists describe group access; global permissions apply across the deployment.

![Active group membership with assigned roles, permission sections, and Request role highlighted](/img/backoffice/backoffice-roles-membership-access.png)

## Request access or another role

For your first membership, follow [Request access to a group](./join-a-group.md). If you are already an active member, select **Request role** on that group's card, choose the additional role you need, and submit your request. An administrator will review it. `GROUP_ADMIN` is not a contributor request option; ask an authorized administrator to assign it.

## Approve a request

Before we start, open the appropriate Requests page: group administrators can select **Manage Group -> Requests** within their group; global administrators can select **Manage -> Requests** to review requests across groups.

![Global Administration page with Requests highlighted](/img/backoffice/backoffice-guide-manage-requests-home.png)

1. Find the request under **Membership Requests** or **Role Requests** and check the user, group, and requested role.
2. For a membership request, select the appropriate roles and choose **Accept and assign**. If your account can manage memberships but cannot assign roles, the button will say **Accept membership** instead.
3. For an additional role request, choose **Accept role**. For either kind of request, choose **Reject** if it is not appropriate.
4. Ask the contributor to check **My memberships** for the result.

![Membership request with requested group, roles to assign, and Accept and assign highlighted](/img/backoffice/backoffice-roles-membership-request.png)

Use **Manage Group -> Members** to inspect active members and adjust roles or permissions if your account allows it. Only an administrator with global role-management permission can assign `GROUP_ADMIN`. For email preferences, see [Email notifications](./notifications.md).

## Change a member's access

Administrators with the relevant role or permission management access can change access for active group members. Changes to checkboxes are saved as they are made; check the user, group, and scope before making changes.

### Within a group

1. Open the group and select **Manage Group -> Members**.
2. Find the member and select **Manage**. This will open the member's access settings.

   ![Group member list with Manage highlighted for an example editor](/img/backoffice/backoffice-roles-group-member-list.png)

3. Under **Roles**, select or clear the roles the member needs. Expand **Direct permissions** to grant or remove individual permissions. **Role permissions** lists permissions inherited from roles; those cannot be removed individually while the role grants them.

   ![Group member access dialog with roles and direct permissions highlighted](/img/backoffice/backoffice-roles-group-member-access.png)

The screenshot shows a global administrator's view. Group role managers can assign `EDITOR` and `REVIEWER`; assigning or removing `GROUP_ADMIN` requires global role-management permission. Available controls depend on your permissions.

### Across the deployment

1. Select **Manage -> Members**, find the user, and select **Manage**. This will open the user's access settings.

   ![Global users list with Manage highlighted for an example editor](/img/backoffice/backoffice-roles-global-member-list.png)

2. Under **Global Access**, use **Roles** or **Direct Permissions** to manage deployment-wide access, if your account has the required global permissions.

   ![User access dialog with global Administrator role and direct permissions highlighted](/img/backoffice/backoffice-roles-global-user-access.png)

3. Find an active group membership in the same dialog to change its **Roles** or **Direct permissions**. These changes apply to that group, not the whole deployment.

   ![User access dialog with group roles and direct permissions highlighted](/img/backoffice/backoffice-roles-global-group-access.png)

## Group permissions

These permissions apply to one group. An administrator can grant them directly to an active member. Roles provide some of the same permissions; check **Role permissions** and **Direct permissions** on the membership page.

### Resource workflow

**Create resources** <span id="group-resource-create"> </span> (`group.resource.create`) allows creating an empty draft, creating a draft from an existing resource, or copying a published resource into this group.

**Edit drafts** <span id="group-resource-edit"> </span> (`group.resource.edit`) allows changing metadata and links on draft resources owned by this group.

**Submit drafts** <span id="group-resource-submit"> </span> (`group.resource.submit`) submits this group's drafts for review. Submitted versions become immutable until withdrawn or rejected.

**Withdraw submissions** <span id="group-resource-withdraw"> </span> (`group.resource.withdraw`) returns this group's submitted resource versions to editable draft status.

**Reopen rejections** <span id="group-resource-reopen"> </span> (`group.resource.reopen`) returns this group's rejected resource versions to editable draft status.

**Discard changes** <span id="group-resource-discard"> </span> (`group.resource.discard`) permanently deletes this group's draft or rejected resource versions.

**Reject submissions** <span id="group-resource-reject"> </span> (`group.resource.reject`) rejects submitted resource versions in this group and allows a rejection note.

**Publish resources** <span id="group-resource-publish"> </span> (`group.resource.publish`) publishes submitted resource versions in this group. Existing publications are archived.

**Unpublish resources** <span id="group-resource-unpublish"> </span> (`group.resource.unpublish`) archives this group's currently published resource version without publishing a replacement.

### Group administration

**Manage memberships** <span id="group-membership-manage"> </span> (`group.membership.manage`) allows accepting, rejecting, or revoking membership requests for this group.

**Manage group roles** <span id="group-role-manage"> </span> (`group.role.manage`) allows assigning or removing `EDITOR` and `REVIEWER` roles for active group members. It does not manage `GROUP_ADMIN`.

**Manage group permissions** <span id="group-permission-manage"> </span> (`group.permission.manage`) allows granting or revoking group-scoped direct permissions for active members.

**Manage group notifications** <span id="group-notification-manage"> </span> (`group.notification.manage`) allows managing notification subscriptions for this group.

**Manage categories** <span id="group-category-manage"> </span> (`group.category.manage`) allows creating, editing, reparenting, or deleting canonical categories in this group.

## Global permissions

These permissions apply across the deployment. The `ADMIN` role includes the global permissions listed here. Administrators can also manage individual permissions where their access allows it.

### User access and administration

**Manage memberships** <span id="global-membership-manage"> </span> (`global.membership.manage`) allows listing users and accepting, rejecting, or revoking memberships in every group.

**Manage group roles** <span id="global-role-manage"> </span> (`global.role.manage`) allows listing users and assigning or removing group roles in every group, including `GROUP_ADMIN`.

**Manage permissions** <span id="global-permission-manage"> </span> (`global.permission.manage`) allows listing users and granting or revoking global permissions.

**Manage global admins** <span id="global-admin-manage"> </span> (`global.admin.manage`) allows assigning or removing the global `ADMIN` role.

**Block users** <span id="global-user-block"> </span> (`global.user.block`) allows blocking or unblocking users. **Revoke user API tokens** <span id="global-user-api-token-revoke"> </span> (`global.user_api_token.revoke`) allows revoking another user's API token.

**Manage global notifications** <span id="global-notification-manage"> </span> (`global.notification.manage`) allows managing global and group notification subscriptions.

### Resource workflow

Global resource permissions apply to resources in any group.

**Read resources** <span id="global-resource-read"> </span> (`global.resource.read`) allows reading all resource versions and contact points.

**Create resources** <span id="global-resource-create"> </span> (`global.resource.create`) allows creating an empty draft, creating a draft from an existing resource, or copying a published resource into any group.

**Edit drafts** <span id="global-resource-edit"> </span> (`global.resource.edit`) allows changing metadata and links on drafts owned by any group.

**Submit drafts** <span id="global-resource-submit"> </span> (`global.resource.submit`) submits drafts from any group for review. Submitted versions become immutable until withdrawn or rejected.

**Withdraw submissions** <span id="global-resource-withdraw"> </span> (`global.resource.withdraw`) returns submitted versions from any group to editable draft status. **Reopen rejections** <span id="global-resource-reopen"> </span> (`global.resource.reopen`) returns rejected versions to editable draft status.

**Discard changes** <span id="global-resource-discard"> </span> (`global.resource.discard`) permanently deletes draft or rejected versions from any group.

**Reject submissions** <span id="global-resource-reject"> </span> (`global.resource.reject`) rejects submitted versions from any group and allows a rejection note.

**Publish resources** <span id="global-resource-publish"> </span> (`global.resource.publish`) publishes submitted versions from any group. Existing publications are archived. **Unpublish resources** <span id="global-resource-unpublish"> </span> (`global.resource.unpublish`) archives currently published versions without publishing a replacement.

### Catalogue and deployment settings

**Manage organizations** <span id="global-organization-manage"> </span> (`global.organization.manage`) allows creating, editing, and deleting canonical organizations and managing their identifiers and hierarchy.

**Manage contact points** <span id="global-contact-point-manage"> </span> (`global.contact_point.manage`) allows creating, editing, and deleting canonical contact points.

**Manage groups** <span id="global-group-manage"> </span> (`global.group.manage`) allows creating, editing, and deleting groups and their metadata. **Manage concepts** <span id="global-concept-manage"> </span> (`global.concept.manage`) allows creating, editing, and deleting concepts.

**Manage categories** <span id="global-category-manage"> </span> (`global.category.manage`) allows creating, editing, reparenting, or deleting canonical categories in any group.

**Manage configurations** <span id="global-configuration-manage"> </span> (`global.configuration.manage`) allows managing official configurations and every user's personal configurations.

### Conversions and monitoring

**Manage converters** <span id="global-converter-manage"> </span> (`global.converter.manage`) allows managing conversion plugins and their distribution relations.

**Read monitoring targets** <span id="global-monitoring-read"> </span> (`global.monitoring.read`) allows reading published distribution monitoring targets.

## Source: docs/docusaurus/docs/documentation/guides/backoffice/set-up-backoffice.md

---
title: Set up the Backoffice (deployment administrators)
---

Create a group to give a team a place to manage catalogue resources. This guide is for deployment administrators with the global `ADMIN` role. If you are joining an existing group, follow [Request access to a group](./join-a-group.md).

You must already have a Backoffice account with global `ADMIN` access. Ask the deployment operator to provision the first global administrator; the repository does not define a universal bootstrap procedure. In the local OSS AAI deployment, an initial login account may be seeded, but it is not automatically assigned the Backoffice `ADMIN` role.

## Concepts, groups, and categories {/* #concepts-and-groups */}

A **concept** is a top-level catalogue section in the Platform, such as **Data**, **Software**, or **Facilities**. Each group belongs to one concept: for example, resources in **Volcano Observations** appear under **Data**.

A **group** organizes resources for a team and scopes member access. **Categories** classify resources within a group; they are managed separately from the group's concept. See [Dataset categories](./resource-fields.md#categories) and [Roles and access](./roles-and-access.md).

![Volcano Observations group assigned to Data, with its category scheme managed separately](/img/backoffice/backoffice-setup-group-concept-categories.png)

## Shared organizations and contact points

Organizations and contact points are reusable across resources. Contributors select existing entries when describing a dataset or service. If an entry is missing, ask an administrator with the appropriate permission to add it.

In deployments that manage these entries locally:

- A user with `global.organization.manage` can open **Manage -> Organizations**, search for the organization, and select **Add New Organization** if needed.
- A user with `global.contact_point.manage` can open **Manage -> Contact Points**, search by email, and select **Add New Contact Point** if needed. Confirm that the contact is appropriate and has agreed to be listed.

It's also possible to customize a deployment to synchronize these entries from a remote metadata source instead. In that case, the management pages identify the source and local creation is unavailable. Ask the deployment administrator how to request a change in that source and synchronize it. Once the entry is available, return to the resource and select it. See [roles and access](./roles-and-access.md#catalogue-and-deployment-settings) for the permissions.

## Create a group

1. Sign in to your deployment's Backoffice as a global administrator.
2. Select **Manage**, then open **Groups & Categories**.

   ![Global Administration page with Groups & Categories highlighted](/img/backoffice/backoffice-setup-manage-groups.png)

3. In the **Groups** section, select **Add New Group**.

   ![Groups list with Add New Group highlighted](/img/backoffice/backoffice-setup-groups-list.png)

4. Enter a **Name**, such as `Volcano Observations`, and choose its required **Concept**, such as **Data**. The concept determines which Platform section contains the group's resources.
5. Optionally add a **Logo URL**. The other optional fields let you set group display and descriptive metadata.

   ![New group form with Name, Concept, Logo URL, and Create group highlighted](/img/backoffice/backoffice-setup-add-group-form.png)

6. Select **Create group**. The group appears in the list. To add or maintain its categories, select that group's scheme in the **Categories** section and manage the category hierarchy there.
7. Have contributors [request access](./join-a-group.md). In **Manage -> Requests**, review their membership requests and assign the roles they need. Assign `EDITOR` to contributors preparing resources, `REVIEWER` to users reviewing submissions, and `GROUP_ADMIN` to someone managing group access and settings. See [Backoffice roles and access](./roles-and-access.md#approve-a-request).

Continue with [Publish a dataset](./publish-a-dataset.md) to create and publish the group's first resource.

## Source: docs/docusaurus/docs/documentation/guides/backoffice/software-application-fields.md

---
title: Software application fields
---

A software application record describes an installable or downloadable application. In Backoffice, open a resource under **Software** and edit its **General Information**. Fields marked with `*` are required. The record is represented as [`schema:SoftwareApplication`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwareapplication) in EPOS-DCAT-AP v3; links below identify corresponding properties where applicable.

## General information

### Title

Enter the application's name as users should recognize it in search results, for example `EPOS Catalogue Viewer`. This required field maps to [`schema:name`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwareapplication.name); Platform shows it as **Name**.
![Backoffice application Title field highlighted](/img/backoffice/software-application-field-general-title.png)
![Platform application Name row highlighted in Details](/img/backoffice/software-application-platform-name.png)

### Description

Explain what the application does, who it is for, and what users can do with it. For example: `Desktop application for viewing and exporting EPOS catalogue records.` This required field maps to [`schema:description`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwareapplication.description) and appears as **Description** in Platform Details.
![Backoffice application Description field highlighted](/img/backoffice/software-application-field-general-description.png)
![Platform application Description row highlighted in Details](/img/backoffice/software-application-platform-description.png)

### Keywords

Add short terms users might search for, such as `catalogue`, `visualization`, or `desktop`. Enter each term and press **Enter**; avoid repeating the title or adding unrelated terms. Keywords map to [`schema:keywords`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwareapplication.keywords) and appear as **Keywords** in Platform Details.
![Backoffice application Keywords field highlighted](/img/backoffice/software-application-field-general-keywords.png)
![Platform application Keywords row highlighted in Details](/img/backoffice/software-application-platform-keywords.png)

### Webpage

Optionally enter a public HTTPS page with information about the application, such as a product page, user guide, or project page. This is not the download link; enter that separately under **Download URL**. It maps to [`schema:url`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwareapplication.url) and appears as **Web Page** in Platform Details.
![Backoffice application Webpage field highlighted](/img/backoffice/software-application-field-general-webpage.png)
![Platform application Web Page row highlighted in Details](/img/backoffice/software-application-platform-web-page.png)

### License

Enter the license or usage terms applying to the application, for example `Apache-2.0` or a stable license URL. Use the terms under which users may use or redistribute this software, not the license of a related dataset unless that also applies to the application. This maps to [`schema:license`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwareapplication.license) and appears as **License** in Platform Details.
![Backoffice application License field highlighted](/img/backoffice/software-application-field-general-license.png)
![Platform application License row highlighted in Details](/img/backoffice/software-application-platform-license.png)

### Version

Enter the release identifier users need to select the right application build, for example `1.2.0` or `2026.04`. Use the version assigned by the software maintainer; this is not the Backoffice resource revision. It maps to [`schema:softwareVersion`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwareapplication.softwareversion) and appears as **Version** in Platform Details.
![Backoffice application Version field highlighted](/img/backoffice/software-application-field-general-version.png)
![Platform application Version row highlighted in Details](/img/backoffice/software-application-platform-version.png)

## Download and compatibility

### Download URL

Optionally enter a direct HTTPS link to the package or installer, for example `https://example.org/viewer-1.2.0.zip`. Prefer a URL that retrieves the application file rather than a general product page; use **Webpage** for documentation or landing pages. This maps to [`schema:downloadUrl`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwareapplication.downloadurl) and appears as **Download URL** in Platform Details.
![Backoffice application Download URL field highlighted](/img/backoffice/software-application-field-general-download-url.png)
![Platform application Download URL row highlighted in Details](/img/backoffice/software-application-platform-download-url.png)

### Operating System

List the operating system(s) on which this application runs, using names users will recognize, such as `Linux`, `Windows 11`, or `macOS`. If several systems are supported, list them clearly (for example, `Linux; Windows 11`). Do not list systems for which the application has not been tested or supported. This maps to [`schema:operatingSystem`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwareapplication.operatingsystem) and appears as **Operating System** in Platform Details.
![Backoffice application Operating System field highlighted](/img/backoffice/software-application-field-general-operating-system.png)
![Platform application Operating System row highlighted in Details](/img/backoffice/software-application-platform-operating-system.png)

### Requirements

Describe prerequisites for installing or running the application, such as required software, hardware, or services. For example: `Java 21 and 4 GB RAM`. Distinguish requirements from supported operating systems, which belong in **Operating System**. This maps to [`schema:softwareRequirements`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwareapplication.softwarerequirements) and appears as **Requirements** in Platform Details.
![Backoffice application Requirements field highlighted](/img/backoffice/software-application-field-general-requirements.png)
![Platform application Requirements row highlighted in Details](/img/backoffice/software-application-platform-requirements.png)

## Creators

Search **Available Creators** by organization name and add the organization(s) that created the application; then verify the selection under **Selected Creators**. Creator identifies who made the software, not necessarily who hosts its download or provides support. Search text only filters the available list. This maps to [`schema:creator`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwareapplication.creator) and appears as **Creator(s)** in Platform Details.
![Backoffice application Creators selector highlighted](/img/backoffice/software-application-field-creators.png)
![Platform application Creator(s) row highlighted in Details](/img/backoffice/software-application-platform-creators.png)

## Persistent identifiers

Use **Add identifier** when the application has a stable external identifier, such as a DOI. Complete both fields; the scheme and value together identify the application. The identifier maps to [`adms:identifier`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwareapplication.identifier).
![Backoffice application Persistent Identifiers section highlighted](/img/backoffice/software-application-field-persistent-identifiers.png)

### Type

Choose the scheme that issued the identifier, such as **DOI**. Select the scheme matching the value you enter; do not choose DOI for an internal catalogue ID. Type and identifier value must be provided together.
![Backoffice application identifier Type field highlighted](/img/backoffice/software-application-field-identifier-type.png)

### Identifier value

Enter the identifier assigned by the selected scheme, for example `10.1234/example`. Enter the identifier itself, not a resolver URL, unless that is the value issued by the scheme. Type and value must be provided together. Platform displays DOI values under **Persistent Identifier(s)**; it does not display the identifier type as a separate field.
![Backoffice application identifier value field highlighted](/img/backoffice/software-application-field-identifier-value.png)
![Platform application Persistent Identifier(s) row highlighted in Details](/img/backoffice/software-application-platform-persistent-identifiers.png)

## Contact Points

Select existing contact points for questions about the application, installation, or access. Verify the intended people or organizations under **Selected Contact Points**. Choose contacts able to answer application-specific questions; do not add someone without their organization's approval. Contact points map to [`schema:contactPoint`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwareapplication.contactpoint). Platform does not list these contacts in Details; it offers a **Contact Us** action instead.
![Backoffice application Contact Points selector highlighted](/img/backoffice/software-application-field-contact-points.png)

## Categories

Choose the category or categories that describe the application's subject or purpose, then confirm them under **Selected Categories**. Available categories come from the resource group's category hierarchy; if the appropriate term is missing, ask a group administrator rather than selecting an unrelated category. Categories map to [`dcat:theme`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwareapplication.category) and are shown in Platform Details. See [dataset Categories](./resource-fields.md#categories) for more about the shared category hierarchy.
![Backoffice application Categories selector highlighted](/img/backoffice/software-application-field-categories.png)
![Platform application Categories row highlighted in Details](/img/backoffice/software-application-platform-categories.png)

## Source: docs/docusaurus/docs/documentation/guides/backoffice/software-source-code-fields.md

---
title: Software source code fields
---

A software source code record describes code used to build or run software. In Backoffice, open a resource under **Facilities** and edit its **General Information**. Fields marked with `*` are required. The record is represented as [`schema:SoftwareSourceCode`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwaresourcecode) in EPOS-DCAT-AP v3; links below identify corresponding properties where applicable.

## General information

### Title

Enter the name of the software project or codebase, for example `EPOS Catalogue Parser`. Use a name that distinguishes it from the application built from the code, if both have records. This required field maps to [`schema:name`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwaresourcecode.name); Platform shows it as **Name**.
![Backoffice source-code Title field highlighted](/img/backoffice/software-source-field-general-title.png)
![Platform source-code Name row highlighted in Details](/img/backoffice/software-source-platform-name.png)

### Description

Explain what the code does and what it is used to build or run. For example: `Python tools for validating and importing EPOS catalogue metadata.` This required field maps to [`schema:description`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwaresourcecode.description) and appears as **Description** in Platform Details.
![Backoffice source-code Description field highlighted](/img/backoffice/software-source-field-general-description.png)
![Platform source-code Description row highlighted in Details](/img/backoffice/software-source-platform-description.png)

### Keywords

Add short terms users might search for, such as `metadata`, `importer`, or `Python`. Enter each term and press **Enter**; choose terms that describe the code, not just its organization or repository host. Keywords map to [`schema:keywords`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwaresourcecode.keywords) and appear as **Keywords** in Platform Details.
![Backoffice source-code Keywords field highlighted](/img/backoffice/software-source-field-general-keywords.png)
![Platform source-code Keywords row highlighted in Details](/img/backoffice/software-source-platform-keywords.png)

### Webpage

Optionally enter a public HTTPS page about the project, such as its documentation or project homepage. This is separate from **Repository**, which should link to the code hosting location. It maps to [`schema:url`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwaresourcecode.url) and appears as **Web Page** in Platform Details.
![Backoffice source-code Webpage field highlighted](/img/backoffice/software-source-field-general-webpage.png)
![Platform source-code Web Page row highlighted in Details](/img/backoffice/software-source-platform-web-page.png)

### License

Enter the license or usage terms applying to the source code, for example `Apache-2.0` or a stable license URL. Use the terms under which users may use, modify, or redistribute the code; do not assume they match the license of a built application or related data. This maps to [`schema:license`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwaresourcecode.license) and appears as **License** in Platform Details.
![Backoffice source-code License field highlighted](/img/backoffice/software-source-field-general-license.png)
![Platform source-code License row highlighted in Details](/img/backoffice/software-source-platform-license.png)

### Version

Enter the code release or version identifier, for example `1.2.0` or a tagged release name. Use the version assigned by the project; this is not the Backoffice resource revision. It maps to [`schema:softwareVersion`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwaresourcecode.softwareversion) and appears as **Version** in Platform Details.
![Backoffice source-code Version field highlighted](/img/backoffice/software-source-field-general-version.png)
![Platform source-code Version row highlighted in Details](/img/backoffice/software-source-platform-version.png)

## Source code details

### Repository

Enter the HTTPS URL of the source-code repository, for example `https://example.org/code/catalogue-parser`. Link directly to the repository users can inspect or clone, not just the hosting provider's homepage. This field is URL-validated and maps to [`schema:codeRepository`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwaresourcecode.coderepository). Platform displays this repository URL under **Download URL** for software source code.
![Backoffice source-code Repository field highlighted](/img/backoffice/software-source-field-general-repository.png)
![Platform source-code repository URL shown as Download URL in Details](/img/backoffice/software-source-platform-download-url.png)

### Programming Languages

List the programming language(s) used in the code, such as `Python` or `Python, TypeScript`. Use recognizable language names; do not enter runtime or framework names here (those belong under **Runtime Platform**). This maps to [`schema:programmingLanguage`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwaresourcecode.programminglanguage); Platform labels the row **Programming Language**.
![Backoffice source-code Programming Languages field highlighted](/img/backoffice/software-source-field-general-programming-languages.png)
![Platform source-code Programming Language row highlighted in Details](/img/backoffice/software-source-platform-programming-language.png)

### Software Requirements

Describe software packages, libraries, services, or tools needed to build or run the code, for example `GDAL 3 and PostgreSQL 16`. Include versions where they matter for reproducibility. Put the execution environment or framework in **Runtime Platform** instead. This maps to [`schema:softwareRequirements`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwaresourcecode.softwarerequirements) and appears as **Requirements** in Platform Details.
![Backoffice source-code Software Requirements field highlighted](/img/backoffice/software-source-field-general-software-requirements.png)
![Platform source-code Requirements row highlighted in Details](/img/backoffice/software-source-platform-requirements.png)

### Runtime Platform

Name the runtime, framework, or execution environment needed by the code, such as `Python 3.12` or `Node.js 22`. This helps users determine where the software can execute; list supporting packages separately under **Software Requirements**. This maps to [`schema:runtimePlatform`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwaresourcecode.runtimeplatform) and appears as **Runtime Platform** in Platform Details.
![Backoffice source-code Runtime Platform field highlighted](/img/backoffice/software-source-field-general-runtime-platform.png)
![Platform source-code Runtime Platform row highlighted in Details](/img/backoffice/software-source-platform-runtime-platform.png)

## Creators

Search **Available Creators** by organization name and add the organization(s) that created the source code; then verify the selection under **Selected Creators**. Creator identifies who made the code, not necessarily who hosts the repository or operates software built from it. Search text only filters the available list. This maps to [`schema:creator`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwaresourcecode.creator) and appears as **Creator(s)** in Platform Details.
![Backoffice source-code Creators selector highlighted](/img/backoffice/software-source-field-creators.png)
![Platform source-code Creator(s) row highlighted in Details](/img/backoffice/software-source-platform-creators.png)

## Persistent identifiers

Use **Add identifier** when the source code has a stable external identifier, such as a DOI. Complete both fields; the scheme and value together identify the code resource. The identifier maps to [`adms:identifier`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwaresourcecode.identifier).
![Backoffice source-code Persistent Identifiers section highlighted](/img/backoffice/software-source-field-persistent-identifiers.png)

### Type

Choose the scheme that issued the identifier, such as **DOI**. Select the scheme matching the value you enter; do not choose DOI for an internal catalogue ID. Type and identifier value must be provided together.
![Backoffice source-code identifier Type field highlighted](/img/backoffice/software-source-field-identifier-type.png)

### Identifier value

Enter the identifier assigned by the selected scheme, for example `10.1234/example`. Enter the identifier itself, not a resolver URL, unless that is the value issued by the scheme. Type and value must be provided together. Platform displays DOI values under **Persistent Identifier(s)**; it does not display the identifier type as a separate field.
![Backoffice source-code identifier value field highlighted](/img/backoffice/software-source-field-identifier-value.png)
![Platform source-code Persistent Identifier(s) row highlighted in Details](/img/backoffice/software-source-platform-persistent-identifiers.png)

## Contact Points

Select existing contact points for questions about the code, repository, or build process. Verify the intended people or organizations under **Selected Contact Points**. Choose contacts able to answer source-code questions; do not add someone without their organization's approval. Contact points map to [`schema:contactPoint`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwaresourcecode.contactpoint). Platform does not list these contacts in Details; it offers a **Contact Us** action instead.
![Backoffice source-code Contact Points selector highlighted](/img/backoffice/software-source-field-contact-points.png)

## Categories

Choose the category or categories that describe the source code's subject or purpose, then confirm them under **Selected Categories**. Available categories come from the resource group's category hierarchy; if the appropriate term is missing, ask a group administrator rather than selecting an unrelated category. Categories map to [`dcat:theme`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwaresourcecode.category) and are shown in Platform Details. See [dataset Categories](./resource-fields.md#categories) for more about the shared category hierarchy.
![Backoffice source-code Categories selector highlighted](/img/backoffice/software-source-field-categories.png)
![Platform source-code Categories row highlighted in Details](/img/backoffice/software-source-platform-categories.png)

## Source: docs/docusaurus/docs/documentation/guides/backoffice/troubleshooting.md

---
title: Backoffice troubleshooting
---

Use these checks if you get stuck in the [publishing walkthrough](./publish-a-dataset.md) or while adding your own service.

## I can't create a resource, submit, or publish

Open **My memberships** and check that your membership is **ACTIVE** for the resource's group. Check your roles and permissions, then check the version's status. An editor submits a draft; a reviewer publishes a submitted version. A read-only version will not show the same actions as an editable draft. See [Request access to a group](./join-a-group.md) and [role descriptions](./roles-and-access.md#which-role-do-i-need). In the walkthrough, see [create the dataset](./publish-a-dataset.md#2-create-the-dataset-record) or [submit and publish it](./publish-a-dataset.md#review-and-publish).

## I can't find a draft or submitted version

- **Backoffice:** Open the group and check **Filters -> Versioning status**. Include **DRAFT** or **SUBMITTED**, as appropriate; **PUBLISHED** alone hides them.
- **Platform:** Save the draft first. Sign in with an account that can access its group, activate **Metadata Preview**, and include **Draft** or **Submitted** in the status menu. Open the correct catalogue group.

See the walkthrough steps for [finding the group and its resources](./publish-a-dataset.md#1-open-your-groups-resource-list) and [previewing a draft](./publish-a-dataset.md#6-preview-the-draft-on-the-platform).

## Saving says "Default must be an allowed value."

Check the parameter's **Default values** and **Allowed values**. They must match exactly, including capital letters. For the example's `format_type`, add `GeoJSON` to **Allowed values** before saving with `GeoJSON` as the default. See [format parameter setup](./publish-a-dataset.md#format_type) and [parameter validation settings](./distribution-fields.md#validate-values).

## The service returns no map results

Start at [HTTP service setup](./publish-a-dataset.md#4-add-a-web-service-distribution) and [query parameter setup](./publish-a-dataset.md#add-query-parameters), then select **Set to defaults** in the distribution's advanced filters. Verify the following:

- **Visible on** includes **MAP**, and the service returns features with geometry for the requested format. Open **TABLE** to check whether records arrived even when no points are visible.
- The service accepts the generated parameter names, order, and dates. For the Iceland example, a default bounding box of `63,-25,68.5,-10` uses latitude before longitude. This need not match your own service.
- The coordinates and dates overlap the service's data. Widen the filters or test the endpoint directly with a known working request. Then apply the same values on the Platform.
- Compare the download dialog's **Copy URL** result with the known working request, as described in [Preview the draft](./publish-a-dataset.md#6-preview-the-draft-on-the-platform). Check any error notification for response details.
- If a direct request works but the Platform reports a connection error, ask the deployment operator to check reachability and access from the deployment. If data arrives but cannot be displayed, check its structure and the [supported view guidance](./distribution-fields.md#visible-on) or ask about a converter.

## I can see the resource signed in, but not signed out

Confirm that the reviewer published it and the version is **PUBLISHED**. **Public** in the dataset's access metadata does not publish a draft. Follow [the publication steps](./publish-a-dataset.md#review-and-publish). In a signed-out browser, open the correct concept and group, clear search filters, and check that the distribution is discoverable and its endpoint works without your session.

## Source: docs/docusaurus/docs/documentation/system-reference/data-formats/coveragejson/error-bars.md

---
title: Error Bars
---

# Error Bars

Error bars are a crucial component in scientific data visualization, as they graphically represent the variability or uncertainty of reported measurements. The EPOS GUI supports displaying time series with error bars, significantly enhancing the visualization of data uncertainties and aiding in more robust data interpretation:

![Error bars](/img/covjson-error-bars.png)

## Usage

To correctly display error bars for a time series, the CoverageJSON payload must follow a specific format:

1. **Include Three Parameters**: Your CoverageJSON must define at least three parameters:
   - **Actual Value**: The main time series data.
   - **Error Minimum**: The lower bound of the error.
   - **Error Maximum**: The upper bound of the error.

2. **Define Error Parameters**:
   - For each error parameter, set the `observedProperty.id` exactly to `"error_min"` for the error minimum or `"error_max"` for the error maximum.
   - This exact `id` is crucial for the GUI to recognize the parameter as an error bound.
   - All the parameters that have an `id` that is either `"error_min` or `"error_max"` will not be shown by the GUI as individual time series.

3. **Create a `ParameterGroup`**:
   - Add a new parameter of type `"ParameterGroup"` to the `parameters` object.
   - This group will link the actual value with its associated error parameters.
   - In the `members` array, list the keys (names) of the parameters representing the actual value and its error bounds.
   - The `ParameterGroup` must have exactly three items in the `members` array: the actual value, the error minimum, and the error maximum. The order of this array is not important.

4. **Provide Ranges for Each Parameter**:
   - For every parameter that is not a `ParameterGroup`, include a corresponding `range` object inside the `ranges` object.
   - The key for each `range` must match the parameter key in the `parameters` object.
   - There is no `range` object for the `ParameterGroup`.

By following this structure, the EPOS GUI will parse the CoverageJSON payload and display the time series with error bars derived from the specified error parameters. The error parameters themselves will not be displayed separately but will be used to render the error bars in the visualization.

### Example

Below is an example illustrating the correct structure:

```json
{
  ...

  "parameters": {
    "vpvs_value": {
      "description": {
        "en": "Vp/Vs time series value"
      },
      "observedProperty": {
        "id": "vpvs_value",
        "label": {
          "en": "Vp/Vs Value"
        }
      },
      "type": "Parameter",
      "unit": {
        "label": {
          "en": "Vp/Vs"
        },
        "symbol": {
          "type": "Ratio",
          "value": "Ratio"
        }
      }
    },
    "vpvs_error_min": {
      "description": {
        "en": "Minimum error for Vp/Vs"
      },
      "observedProperty": {
        "id": "error_min",  // Must be exactly "error_min"
        "label": {
          "en": "Minimum Error"
        }
      },
      "type": "Parameter",
      "unit": {
        "label": {
          "en": "Vp/Vs"
        },
        "symbol": {
          "type": "Ratio",
          "value": "Ratio"
        }
      }
    },
    "vpvs_error_max": {
      "description": {
        "en": "Maximum error for Vp/Vs"
      },
      "observedProperty": {
        "id": "error_max",  // Must be exactly "error_max"
        "label": {
          "en": "Maximum Error"
        }
      },
      "type": "Parameter",
      "unit": {
        "label": {
          "en": "Vp/Vs"
        },
        "symbol": {
          "type": "Ratio",
          "value": "Ratio"
        }
      }
    },
    "vpvs_group": {
      "description": {
        "en": "Vp/Vs value with errors"
      },
      "members": [
        "vpvs_value",      // Actual time series
        "vpvs_error_min",  // Error minimum
        "vpvs_error_max"   // Error maximum
      ],
      "observedProperty": {
        "id": "vpvs_group",
        "label": {
          "en": "Vp/Vs with Errors"
        }
      },
      "type": "ParameterGroup"  // Must specify "ParameterGroup"
    }
  },
  "ranges": {
    "vpvs_value": {
        ...
    },
    "vpvs_error_min": {
        ...
    },
    "vpvs_error_max": {
        ...
    }
    // No range for "vpvs_group" since it's a ParameterGroup
  }
}
```

**Explanation of the Example**:

- **Actual Value Parameter (`vpvs_value`)**:
  - Represents the main time series data.
  - Defined with a unique `observedProperty.id` (e.g., `"vpvs_value"`). The specific value of this `id` is flexible, as its role is defined by its inclusion in the `ParameterGroup`.

- **Error Parameters (`vpvs_error_min` and `vpvs_error_max`)**:
  - Both have `observedProperty.id` set exactly to `"error_min"` and `"error_max"`, respectively.
  - This identifies them as error bounds for the GUI.
  - Their connection to the actual value is established through the `ParameterGroup`, not through their `observedProperty.id` or their names.

- **ParameterGroup (`vpvs_group`)**:
  - Groups the actual value and its error parameters.
  - The `members` array includes the keys of the parameters: `"vpvs_value"`, `"vpvs_error_min"`, and `"vpvs_error_max"`.
  - The order of the members does not matter, but there must be exactly three members corresponding to the actual value, error minimum, and error maximum.

- **Ranges**:
  - Each parameter (excluding the `ParameterGroup`) has a corresponding `range` in the `ranges` object.
  - The keys in the `ranges` object match the parameter keys in the `parameters` object.
  - Each `range` contains the data values for that parameter following the standard CoverageJSON structure.

:::info[Important Notes]

-   **Consistency of Keys**: Ensure that the keys used in the `parameters` object match those in the `ranges` object and the `members` array of the `ParameterGroup`.
-   **No Direct Linking in Error Parameters**: The error parameters (`error_min`, `error_max`) do not directly reference the actual value parameter. Their association with the actual value is established *solely* through their inclusion in the `ParameterGroup`.
-   **Single Time Series with Errors**: The GUI will display the `ParameterGroup` as a single time series with error bars. The error parameters will not be displayed separately.

:::

## Summary

To have the EPOS GUI display error bars for a time series, follow these key steps:

1.  Define the actual value and its error bounds as separate parameters.
2.  Set the `observedProperty.id` of error parameters exactly to `"error_min"` or `"error_max"`.
3.  Create a `ParameterGroup` that includes the actual value and error parameters.
4.  Ensure each parameter (except the `ParameterGroup`) has a corresponding `range`.

## Source: docs/docusaurus/docs/documentation/system-reference/data-formats/coveragejson/index.md

---
title: EPOS CoverageJSON
---

# EPOS CoverageJSON

EPOS Platform extends the standard CoverageJSON format to support additional functionality required for geophysical and geological data visualization. These extensions maintain compatibility with the base CoverageJSON specification while adding EPOS-specific capabilities.

## What is CoverageJSON?

CoverageJSON is a format for publishing coverage data on the web. It's designed to be:

- **Web-friendly**: Optimized for web-based data exchange
- **Self-describing**: Contains metadata about the data structure
- **Efficient**: Compact representation suitable for network transmission
- **Standards-based**: Built on established web standards

## EPOS Extensions

Similar to the EPOS GeoJSON extensions, the EPOS Platform extends the standard CoverageJSON format to incorporate functionalities not natively supported, particularly for geophysical data visualization and analysis. These extensions address specific needs such as representing data uncertainty and enabling advanced plotting capabilities.

### Key Extensions

EPOS CoverageJSON introduces extensions primarily in two areas:

- **Visualization Enhancements**: To support advanced graphical representations beyond the standard, such as custom color mapping, scaling, and display preferences. This includes capabilities for visualizing data with specific plotting types like scatter plots.
- **Error Handling**: To integrate crucial scientific information like data uncertainties and quality indicators, which are vital for robust data interpretation. This enables features like displaying error bars directly on time series.

For detailed information on how to implement these extensions, please refer to the [Error Bars Guide](./error-bars.md) and the [Scatter Plot Guide](./scatter-plot-guide.md).

## Usage in the EPOS Platform

The EPOS CoverageJSON extensions are integral to how the EPOS Platform visualizes and processes Earth science data, providing a seamless and enriched user experience.

### Data Visualization

These extensions enable sophisticated data visualization capabilities within the EPOS GUI, allowing for dynamic and interactive exploration of coverage data. This includes features like interactive maps, time series analysis, statistical plots (such as scatter plots), and 3D visualizations.

## Example Usage

EPOS extensions for CoverageJSON are typically found within the `parameters` object, where they define specific behaviors for visualization (e.g., `plotType` for scatter plots) or data interpretation (e.g., `observedProperty.id` for error bar bounds). For concrete JSON examples demonstrating these extensions, please refer to the dedicated guides:

- **[Error Bars Guide](./error-bars.md)**
- **[Scatter Plot Guide](./scatter-plot-guide.md)**

## Related Documentation

For more information about CoverageJSON extensions:

- **[Error Bars Guide](./error-bars.md)** - Detailed information about error bar implementation
- **[Scatter Plot Guide](./scatter-plot-guide.md)** - Scatter plot visualization with CoverageJSON

## Standards Compliance

EPOS CoverageJSON extensions maintain compatibility with:

- **CoverageJSON Specification**: Base format compliance
- **OGC Standards**: Open Geospatial Consortium standards
- **W3C Standards**: Web standards for data exchange
- **EPOS Data Model**: EPOS-specific data requirements

## Source: docs/docusaurus/docs/documentation/system-reference/data-formats/coveragejson/scatter-plot-guide.md

---
title: Scatter Plot
---

# Scatter Plot

The EPOS GUI supports displaying time series as scatter plots, enhancing the visualization of your data:

![Scatter Plot](/img/covjson-scatter-plot.png)

## Usage

To correctly display a CoverageJSON as a Scatter Plot, follow these steps:

1. **Add the `plotType` Attribute to the Desired Parameter**:
   - In your CoverageJSON payload, locate the `parameters` object.
   - For the parameter you wish to visualize as a scatter plot, add the `plotType` attribute.

   **Example**:

   ```json
   {
     "parameters": {
       "Magnitude": {
         "description": {
           "en": "The magnitude of the earthquake"
         },
         "observedProperty": {
           "id": "earthquake_magnitude",
           "label": {
             "en": "Earthquake Magnitude"
           }
         },
         "plotType": "https://www.data-to-viz.com/graph/scatter.html", // Add this
         "type": "Parameter",
         "unit": {
           "symbol": "Mw"
         }
       }
     }
   }
   ```

2. **Define Supported Plot Types**:
   - Currently, the EPOS GUI supports two plot types:
     1. **Scatter Plot**: Identified using `https://www.data-to-viz.com/graph/scatter.html`

        ![Scatter Plot](/img/covjson-scatter-plot.png)

     2. **Line Plot**: Identified using `https://www.data-to-viz.com/graph/line.html`

         ![Line Plot](/img/covjson-line-plot.png)

:::info[Default Plot Type]

If the `plotType` attribute is not explicitly specified for a parameter within the `parameters` object, the EPOS GUI will default to displaying the parameter using a **Line Plot**.

:::

## Source: docs/docusaurus/docs/documentation/system-reference/data-formats/dcat-ap.md

---
title: EPOS-DCAT-AP
---

# EPOS-DCAT-AP

EPOS-DCAT-AP is a specialized metadata standard integral to the EPOS open source platform. It is designed to help users organize and make accessible their diverse scientific data and services within the solid-Earth sciences community. By extending the DCAT-AP (Data Catalog Application Profile) specification, EPOS-DCAT-AP provides comprehensive and standardized metadata descriptions, crucial for building a discoverable and interoperable geospatial data catalogue.

## What is EPOS-DCAT-AP?

{/* TODO: Add a very brief, high-level sentence or two to each characteristic for more context. */}

EPOS-DCAT-AP builds upon the existing DCAT-AP standard, which is a European specification for describing public sector information. It tailors this standard with specific rules and terms relevant to solid-Earth research, enabling a common language for describing diverse resources.

Key characteristics of EPOS-DCAT-AP include:

- **Standardized Description**: Provides a common way to describe datasets, software, and services, improving discoverability and interoperability.
- **Solid-Earth Focus**: Incorporates specific rules and terms tailored for geophysical and geological data.
- **Interoperability**: Designed to facilitate seamless metadata exchange between various systems and organizations.
- **Validation**: Includes mechanisms to validate metadata descriptions, ensuring they adhere to the defined rules.

## Why EPOS-DCAT-AP?

For users deploying the EPOS open source platform, EPOS-DCAT-AP is the crucial common language that allows you to describe your diverse data and service resources in a consistent and standardized way. This consistency enables your EPOS Platform instance to effectively collect, organize, and make sense of all the metadata, facilitating seamless metadata exchange and ensuring that your geospatial data catalogue is discoverable and interoperable.

## Key Features for Your Deployment

{/* TODO: Add a very brief, high-level sentence or two to each feature for more context. */}

EPOS-DCAT-AP empowers your open source EPOS Platform deployment by enhancing standard metadata descriptions with features such as:

- **Extending DCAT-AP**: Building on an established standard while adding domain-specific properties relevant to solid-Earth sciences.
- **Enriching Descriptions**: Incorporating other descriptive languages to provide richer and more comprehensive metadata for your resources.
- **Supporting Validation**: Ensuring metadata quality and compliance through validation tools, helping you maintain a high-quality data catalogue.
- **Facilitating Discovery**: Making your diverse scientific resources more easily findable and accessible to your users through a well-structured metadata catalogue.

## Official References

{/* TODO: Summarize key information from PDFs or convert them to web-friendly formats. */}

For more detailed information and the complete specification of EPOS-DCAT-AP, please refer to the official documentation:

### Current Version (v3)

- **Official Documentation**: [https://epos-eu.github.io/EPOS-DCAT-AP/v3/](https://epos-eu.github.io/EPOS-DCAT-AP/v3/)
- **GitHub Repository**: [https://github.com/epos-eu/EPOS-DCAT-AP](https://github.com/epos-eu/EPOS-DCAT-AP)

### Previous Versions & Guidelines

- **Version 1.0 Extension (PDF)**: [https://github.com/epos-eu/EPOS-DCAT-AP/blob/EPOS-DCAT-AP-shapes/docs/EPOS-DCAT-AP_extension_v1.0.pdf](https://github.com/epos-eu/EPOS-DCAT-AP/blob/EPOS-DCAT-AP-shapes/docs/EPOS-DCAT-AP_extension_v1.0.pdf)
- **Guidelines for Metadata Provision (PDF)**: [https://github.com/epos-eu/EPOS-DCAT-AP/blob/EPOS-DCAT-AP-shapes/docs/Guidelines%20for%20EPOS-DCAT-AP%20Metadata%20provision.pdf](https://github.com/epos-eu/EPOS-DCAT-AP/blob/EPOS-DCAT-AP-shapes/docs/Guidelines%20for%20EPOS-DCAT-AP%20Metadata%20provision.pdf)
- **GitHub Branch for Shapes**: [https://github.com/epos-eu/EPOS-DCAT-AP/tree/EPOS-DCAT-AP-shapes](https://github.com/epos-eu/EPOS-DCAT-AP/tree/EPOS-DCAT-AP-shapes)

## Source: docs/docusaurus/docs/documentation/system-reference/data-formats/geojson.md

---
id: geojson
title: EPOS GeoJSON
---

import MermaidFullScreen from '@site/src/components/MermaidFullScreen';

# EPOS GeoJSON

## Purpose

The EPOS Platform extends the standard GeoJSON format to support additional features required for enhanced visualization and functionality within the EPOS GUI. These EPOS-specific extensions allow for richer representation of geographic data, enabling capabilities beyond the standard GeoJSON specification without introducing entirely new data formats.

The Platform treats service formats such as `application/geo+json`, `GeoJSON`, and `geo-json` as `application/epos.geo+json` in the GUI. Requests for the original response still use the provider's configured format.

## @epos JSON Objects

All new root JSON objects introduced to support EPOS functionality will be accessible via attribute names that start with `@epos_`. This is to avoid name clashes and false positives parsing the GeoJSON for EPOS specific information. All EPOS specific JSON objects are optional; if any are missing, sensible default behaviour will be followed, ensuring the raw GeoJSON can still be rendered.

```json
{
    "type": "FeatureCollection",
    "@epos_style": {
        ...
    },
    ...
}
```

## Styling: Map Markers and Legends

The EPOS GeoJSON extensions allow for detailed control over the styling and behavior of map markers and the generation of associated legends. This is primarily managed through the `@epos_style` object.

The `@epos_style` object can contain a collection of named styles. Each style is an object that defines the appearance and behavior of a marker. The name of the style is used as a key. This allows for multiple different styles to be defined in the same GeoJSON payload.

A feature can then reference one of these styles by setting its `@epos_type` property to the name of the desired style. If a feature's `@epos_type` matches a key in the `@epos_style` object, that style will be applied to the feature.

### Multi-Style Example

Here is an example of an `@epos_style` object with multiple styles defined. The keys for each style are unique identifiers.

**style:**

```json
" @epos_style": {
  "quakeml:eu.emsc/event/20250813_0000293": {
    "label": "quakeml:eu.emsc/event/20250813_0000293",
    "marker": {
      "character": "A",
      "pin": true
    }
  },
  "quakeml:eu.emsc/event/20250813_0000392": {
    "label": "quakeml:eu.emsc/event/20250813_0000392",
    "marker": {
      "character": "B",
      "pin": true
    }
  }
}
```

A feature can then use one of these styles by referencing the key in its `@epos_type` property.

**feature:**

```json
{
  "geometry": {
    "coordinates": [
      159.679,
      51.5039
    ],
    "type": "Point"
  },
  "properties": {
    ...
    "@epos_type": "quakeml:eu.emsc/event/20250813_0000293",
    ...
  },
  "type": "Feature"
}
```

In this example, the feature will be styled using the `quakeml:eu.emsc/event/20250813_0000293` style definition from the `@epos_style` object.

## Style Attributes

Each @epos_type defined in the @epos_style object defines the following:

| Attribute           | Description                                                                                                                               |
| ------------------- | ----------------------------------------------------------------------------------------------------------------------------------------- |
| `label`             | If provided, this is used as the text to associate with the map marker in the legend; else the `@epos_type` is used as the legend text.   |
| `marker (object)`   | If provided, attributes of this object define the marker for the `@epos_style`; else a default point marker will be used.                 |
| `marker.pin`        | Defaults to `true` if absent; if true, the map symbol will be drawn with a pin.                                                           |
| `marker.clustering` | Defaults to `true` if absent; if true, map markers in close proximity to each other will be "clustered".                                  |
| `marker.anchor` | If `pin` = `false`, the anchor point for the symbol can be defined using the eight points of the compass (N, NE, E, SE, S, SW, W, NW, C). |

:::info

`@epos_style` is designed for styling map markers on point features only. It does not support custom styling for polygons, lines, or other geometry types; these geometries use default layer-wide styling instead.

:::

## Symbols

The EPOS GeoJSON extensions support four distinct types of map markers, configured by setting the appropriate attribute within the `marker` object of your `@epos_style` definition. Only one symbol type should be specified per marker.

| Type                       | Example                   | pin = false                                                              | pin = true                                                           |
| -------------------------- | ------------------------- | ------------------------------------------------------------------------ | -------------------------------------------------------------------- |
| `marker.href`              | `www.thing.com/thing.png` | ![Marker href without pin](/img/marker-href-without-pin.png)                | ![Marker href with pin](/img/marker-href-with-pin.png)                  |
| `marker.fontawesome_class` | `fas fa-star`             | ![Font Awesome marker without pin](/img/font-awesome-marker-without-pin.png) | ![Font Awesome marker with pin](/img/font-awesome-marker-with-star.png)  |
| `marker.character`         | `S`                       | ![Character marker without pin](/img/marker-character.png)                | ![Character marker with pin](/img/font-awesome-marker-with-pin-small.png) |
| `marker.raw`               | `iVBORw0KGgo...`          | The raw image is rendered as-is.                                         | The raw image is rendered inside a pin.                              |

### Image Example

```json
"thing": {
    "label": "This is a thing", //use for legend
    "marker": {
        "href": "www.thing.com/thing.png", //image url type value
        "pin": false, //true|false
        "clustering": false, //true|false
        "anchor": "C" // N|NE|E|SE|S|SW|W|NW|C (default: C) used when pin=false
    }
}
```

### Font Awesome Example

```json
"event": {
    "label": "This is an event", //use for legend
    "marker": {
        "fontawesome_class": "fas fa-star", //fontawesome-class type value
        "pin": false, //true|false
        "clustering": false, //true|false
        "anchor": "C" // N|NE|E|SE|S|SW|W|NW|C (default: C) used when pin=false
    }
},
```

### Character Example

```json
"station": {
    "label": "This is a station", //use for legend
    "marker": {
        "character": "S", //character type value
        "pin": true, //true|false
        "clustering": true //true|false
        //"anchor":"C"  not needed when pin=true
    }
},
```

### Raw Image Example

This example uses a base64 encoded image as the marker. The `raw` property should contain the raw data of an image, for example a base64 encoded PNG.

```json
"quakeml:eu.emsc/event/20250813_0000293": {
  "label": "quakeml:eu.emsc/event/20250813_0000293",
  "marker": {
    "anchor": "C",
    "clustering": false,
    "pin": false,
    "raw": "iVBORw0KGgoAAAANSUhEUgAA...ADnoNlQAAAFJklEQVR4nOyd..."
  }
}
```

### Symbol Logic

![Font Awesome marker with pin](/img/marker-flow.png)

### Colour

A note on color, to prevent accidental reuse of the same color by multiple map layers in the EPOS GUI, colors will be automatically assigned.

### Legends

Legends are constructed by combining the map marker and label from the corresponding @epos_type within the the @epos_style object.

![Character marker without pin](/img/font-awesome-marker-with-pin-and-legend.png)

### Legend Logic

<MermaidFullScreen
title="Legend logic"
maxPreviewHeight={600}
chart={`
flowchart TD
A([Start]) --> B{Feature properties\nhas @epos.type?}
B -->|no| C[❌ Not in Legend]
B -->|yes| D{ @epos.type in\n @epos.style?}
D -->|no| E[✅ Legend use @epos.type]
D -->|yes| F{label in @epos.style\n@epos.type?}
F -->|no| E
F -->|yes| G{label is\nValid?}
G -->|no| E
G -->|yes| H[✅ Legend uses label from\n @epos.style@epos.type]

    style A fill:#d81b60,color:#fff,stroke:#ad1457,stroke-width:3px
    style B fill:#e91e63,color:#fff,stroke:#c2185b,stroke-width:2px
    style D fill:#e91e63,color:#fff,stroke:#c2185b,stroke-width:2px
    style F fill:#e91e63,color:#fff,stroke:#c2185b,stroke-width:2px
    style G fill:#e91e63,color:#fff,stroke:#c2185b,stroke-width:2px
    style C fill:#43a047,color:#fff,stroke:#2e7d32,stroke-width:2px
    style E fill:#43a047,color:#fff,stroke:#2e7d32,stroke-width:2px
    style H fill:#43a047,color:#fff,stroke:#2e7d32,stroke-width:2px

    linkStyle 0 stroke:#666,stroke-width:3px
    linkStyle 1 stroke:#f44336,stroke-width:2px
    linkStyle 2 stroke:#4caf50,stroke-width:2px
    linkStyle 3 stroke:#f44336,stroke-width:2px
    linkStyle 4 stroke:#4caf50,stroke-width:2px
    linkStyle 5 stroke:#f44336,stroke-width:2px
    linkStyle 6 stroke:#4caf50,stroke-width:2px
    linkStyle 7 stroke:#f44336,stroke-width:2px
    linkStyle 8 stroke:#4caf50,stroke-width:2px

`}
/>

## Image Overlays

The EPOS GeoJSON extensions provide robust support for image overlays, allowing you to display geo-referenced images directly on the map. This is achieved by adding an `@epos_image_overlay` object to a GeoJSON feature, establishing a direct link between the feature's properties and the overlay's characteristics.

### Example

```json
{
    "type": "Feature",
    "properties": {
        "@epos_type": "overlay",
        ...
    },
    "@epos_image_overlay": {
        "href": "https://sandbox.zenodo.org/2017062703_sd_era_4rlks.unw.png",
        "bbox": [
            -4.5184,
            36.4027,
            -3.2463,
            37.7806
        ],
        "legend": {
            "href": "www.abc.com/legend-image.png"
        }
    },
    "geometry": null //NO GEOMETRY FOR OVERLAY
}
```

## Image Overlay Attributes

Each @epos_image_overlay object defined should have the following:

| Attribute   | Description                                                                                                        |
| ----------- | ------------------------------------------------------------------------------------------------------------------ |
| href        | The URL to the image to display on the map                                                                         |
| bbox        | The bounding box (rectangular region) in which to place the image, the order is [lat1, lon1, lat2, lon2]           |
| legend      | A legend object can be include to provide a legend appropriate for the image overlay                               |
| legend.href | The only property of the legend object currently supported is a image URL to be used as the legend for the overlay |

### Image Types

The EPOS GUI supports common image types that are typically rendered by web browsers (e.g., PNG, JPEG, GIF), **including GeoTIFF for image overlays**.

### Geometry

For image overlays, the geometry defined in the GeoJSON feature will be ignored. This is because image overlays require rectangular geographic bounds, which are explicitly defined by the `bbox` attribute within the `@epos_image_overlay` object. Therefore, it is recommended to set the feature's `geometry` to `null` when using image overlays.

### bbox

The spatial reference for the bbox is assumed to match the spatial reference for the containing GeoJSON object(s).

The order of the values is [lat1, lon1, lat2, lon2].

Caution: if the area crosses the antimeridian (often confused with the International Date Line), you must specify corners outside the [-180, 180] degrees longitude range.

### Leaflet `LatLngBounds` Reference

For more details on bounding box definitions, refer to the [Leaflet `LatLngBounds` documentation](https://leafletjs.com/reference-1.5.0.html#latlngbounds).

## Feature Properties: Controlling Map Popups, Data Visualization, and Links

The EPOS GeoJSON extensions enhance the standard GeoJSON `properties` object by providing mechanisms for data authors to control how feature metadata is presented in the EPOS GUI. This includes defining content for map popups, specifying columns for data visualization tables, and embedding rich links.

This is achieved by introducing `@epos_xxx` attributes that reference other true properties of the feature, thereby:

- Preventing duplication of metadata solely for EPOS GUI requirements.
- Maintaining the integrity of true GeoJSON properties for other contexts.

### @epos_label_key

The value for the @epos_label_key attribute should be the name of one true attribute of the properties object that is to be used when ever a label, title, tool-tip etc. is needed within the EPOS GUI.

```json
"features": [
    {
        "type": "Feature",
        "properties": {
            ...
            "@epos_label_key": "Title", //used for things like tooltips
            ...
            "Title": "adasdasdd",
            ...
```

### @epos_map_keys

The value for the @epos_map_keys attribute should be the ordered names of one or more true attributes of the properties object that are to be used in the map context within the EPOS GUI, for example to define the properties display in the map popup.

```json
"features": [
    {
        "type": "Feature",
        "properties": {
            ...
            "@epos_map_keys": [ //typically used for map popups
                "Title",
                "Description",
                "Summary",
                "@epos_links"
            ],
           ...
            "Title": "adasdasdd",
            "Description": "Hellenic Seismic Network",
            "Summary": "Properties can contain HTML <img src=\"smiley.gif\">",
            "@epos_links": [...]
```

### @epos_data_keys

The value for the @epos_data_keys attribute should be the ordered names of one or more true attributes of the properties object that are to be used in the data-visualisation context within the EPOS GUI, for example to define the columns to display in the data table.

```json
"features": [
    {
        "type": "Feature",
        "properties": {
            ...
            "@epos_data_keys": [ //typically used for data visualisation columns
                "Title",
                "Elevation",
                "Description"
            ],
            "Title": "my title",
            "Elevation": "122",
            "Description": "Hellenic Seismic Network",
            ...
```

## Default Behaviour

If the relevant @epos\_ attribute for the context is missing or empty the EPOS GUI will revert to a default behaviour:

| Context            | Missing/Empty   | Default Behaviour                                                                                                                                                                                                                    |
| ------------------ | --------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Labelling          | @epos_label_key | All (non @epos\_) primitive (strings) property names will be searched (case-insensitive) for the following: name, title, label, description in that order. If no property is found then there will be no labelling for that feature. |
| Map                | @epos_map_keys  | All (non @epos\_) primitive (numbers, strings, booleans, primitive-arrays) properties will be used in an arbitrary order, for example to populate the content of a map popup.                                                        |
| Data Visualisation | @epos_data_keys | All (non@epos\_) primitive (numbers, strings, booleans, primitive-arrays) properties will be used in an arbitrary order, for example to populate the columns of the data visualisation.                                              |

### Types of Properties

As mentioned above, in general the only properties that the EPOS GUI will support are those with primitive (numbers, strings, booleans, primitive-arrays) values

### Links

@epos_links is a special type of property introduced to support the addition of (hyper)links that require an individual object per link to capture the href, label, type and authenticatedDownload (whether the link should be called with authentication headers set, including the EPOS authentication token)

**properties:**

```json
"features": [
{
"type": "Feature",
"properties": {
...
"@epos_map_keys": [ //typically used for map popups
    "Title",
    "@epos_links"
],
"@epos_data_keys": [ //typically used for data visualisation columns
    "Title",
    "@epos_links"
],
"Title": "my title",
"@epos_links": [
    {
        "href": "http://volobsis.ipgp.fr/volcano-bullexcep.pdf",
        "label": "Download",
        "type": "application/pdf",
        "authenticatedDownload": true
    },
    {
        "href": "https://sandbox.zenodo.org/20170703.unw.png",
        "label": "Preview",
        "type": "image/x-icon",
        "authenticatedDownload": false
    },
    {
        "href": "https://creativecommons.org/licenses/by-sa/4.0/",
        "label": "License",
        "type": "text/html",
        "authenticatedDownload": false
    }
]
```

## Full Sample

import RemoteCodeBlock from '@site/src/components/RemoteCodeBlock';

<RemoteCodeBlock url="https://raw.githubusercontent.com/EPOS-ERIC/opensource-docs/refs/heads/main/static/examples/epos-geo.json" language="json" />

## Source: docs/docusaurus/docs/documentation/system-reference/data-formats/index.md

---
title: EPOS Data Formats
---

# EPOS Data Formats

The EPOS Platform is designed to integrate and visualize a wide variety of geospatial data. To achieve this, it supports several standard and extended data formats. Understanding these formats is crucial for both data providers and users, as they dictate how data is structured, exchanged, and ultimately presented within the platform.

This section provides an overview of the data formats supported by the EPOS Platform and links to detailed guides for each.

## Supported Data Formats

The EPOS Platform natively supports or extends the following key data formats:

*   **[GeoJSON](./geojson.md):** A widely used open standard for encoding geographic data structures using JSON. The EPOS Platform extends GeoJSON to include additional properties for enhanced visualization.
*   **[CoverageJSON (CovJSON)](./coveragejson/index.md):** A format for encoding spatiotemporal data, such as grids and time series, using JSON. The EPOS Platform extends CovJSON to support specific geophysical data visualization needs.
*   **WMS (Web Map Service):** An OGC standard for requesting geo-registered map images from distributed geospatial databases.
*   **WFS (Web Feature Service):** An OGC standard for querying and retrieving vector geographic features. The Platform uses WFS GetFeature requests; it does not edit features.

## Importance of Data Formats in EPOS

*   **Interoperability:** Standardized formats ensure that data can be seamlessly exchanged and understood across different systems and applications.
*   **Visualization:** The structure of the data format directly influences how it can be visualized in the EPOS Platform, enabling interactive maps, charts, and tables.
*   **Data Integration:** Understanding the supported formats helps data providers prepare their data for optimal integration into the EPOS ecosystem.
*   **Extensibility:** The platform's converter service allows for the integration of even more formats through custom plugins, further enhancing its flexibility.

