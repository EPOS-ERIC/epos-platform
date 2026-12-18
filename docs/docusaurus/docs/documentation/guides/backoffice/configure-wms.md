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
