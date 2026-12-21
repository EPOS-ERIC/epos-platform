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
