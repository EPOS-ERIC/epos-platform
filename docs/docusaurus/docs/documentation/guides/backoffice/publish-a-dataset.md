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
