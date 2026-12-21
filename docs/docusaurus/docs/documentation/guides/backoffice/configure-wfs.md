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
