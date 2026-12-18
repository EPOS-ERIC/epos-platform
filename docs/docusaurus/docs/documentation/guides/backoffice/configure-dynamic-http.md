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
