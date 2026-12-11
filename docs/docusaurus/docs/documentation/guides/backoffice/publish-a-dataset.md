---
title: Publish a dataset with an HTTP service
---

In this walkthrough, we'll connect a dataset to an existing web service that exposes your data, check its results in the Platform, and submit it for review. For the Platform to request the data, your service needs to be reachable by your EPOS deployment; the Backoffice does not upload or host it. We'll use an Iceland API as an example, but you'll use your own service's URL, format, and request parameters. You'll need the `EDITOR` role in a group under **Data**. A `REVIEWER` publishes the submitted record.

:::tip[New to the Backoffice?]
We'll use the Backoffice to add the catalogue record and the Platform to preview it. Open your deployment's Backoffice URL. If you have not joined a group yet, follow [Request access to a group](./join-a-group.md) first.
:::

## Before you start

Before we start, find the details your service needs for a request. Check its API documentation or ask the person who maintains it:

- The endpoint URL and request method, such as `GET` or `POST`.
- The response format, such as GeoJSON or JSON.
- Each request parameter's exact name, type, and location (query string, path, header, or request body).
- Which parameters are required, accepted values, and defaults.
- A working example request and response.

We'll use these details to configure the service connection, called a **distribution** in the Backoffice. If a detail is unclear, check with the service maintainer; names and values need to match the API. See the [HTTP service reference](./distribution-fields.md#http-configuration) for the field definitions.

## 1. Open your group's resource list

Sign in to the Backoffice. The left navigation shows concepts such as **Data**, **Software**, and **Facilities**. A concept is a top-level section in the Platform, shown as a tab. Groups belong to a concept: for example, **Volcano Observations** is a group under **Data**, and its resources appear in that section of the Platform. See [how concepts and groups appear in the Platform](./set-up-backoffice.md#concepts-and-groups) for screenshots and more detail.

1. Select **Data** in the left navigation. This opens groups that organize data resources.
2. Select **Volcano Observations** from the group list, or choose the group your deployment uses.
3. Check the page heading to confirm you're in the right group. **Add New Resource** starts a catalogue record owned by that group.

![Full Backoffice Data page with Volcano Observations selected and the Add New Resource button visible](/img/backoffice/backoffice-guide-group-list.png)

## 2. Create the dataset record

Now we'll add the dataset's catalogue record. This describes the data for people browsing the Platform; it does not contain or upload the data itself. Select **Add New Resource** to open the form.

1. Enter **Volcanic eruption images from Iceland** as the title.
2. Select `dataset` as the resource type. This tells the catalogue what kind of resource you're describing.
3. Select **Volcano Observations** as the group. The group determines where the record appears and which group members can work on it.
4. Enter **Provides images and metadata for selected eruptions.** as the description, then select **Create**.

![Add New Resource dialog with the dataset title, type, group, and description filled in](/img/backoffice/backoffice-guide-create-dataset.png)

The new draft opens in the dataset detail page. The left-side section menu navigates between parts of the record. The main panel shows the selected section; use the menu to return to a section later.

## 3. Fill in the dataset form

The new dataset opens in **DRAFT** status, so it is not in the public catalogue yet. The section menu on the left helps you move through the form. Start with **General Information**.

Enter the title and description if you did not already add them. These help people recognize the dataset and decide whether it is relevant. Other fields describe what the dataset covers:

- **Keywords** are search terms that describe the dataset. Type each term and press **Enter** to add it. This example uses `IMO`, `volcanic plume`, and `volcano`.
- **Accrual periodicity** describes how often the dataset is updated. Choose **Irregular** when updates have no fixed schedule.
- **Access Right** describes access to the data. Choose **Public** for this example. This does **not** publish the draft.

![Full Backoffice draft page with General Information fields being edited](/img/backoffice/backoffice-guide-dataset-general-editing.png)

![Accrual periodicity and Access Right fields in the dataset form](/img/backoffice/backoffice-guide-dataset-general-fields.png)

Add any other metadata that applies to your resource. These fields describe the dataset; they are separate from the parameters the Platform will send to your service. When you're ready, choose **Save** in the left-side **Actions** area. This saves your work as a draft, ready to continue editing.

Next, select **Spatial Coverage** in the left-side menu. This describes where the dataset's contents are located. Enter the geographic extent as WKT:

```text
POLYGON ((-25 63, -25 68.5, -10 68.5, -10 63, -25 63))
```

WKT coordinates use longitude-latitude order. The map preview helps check that the shape appears in the right place.

![Draft dataset with the Spatial Coverage form and WKT map preview](/img/backoffice/backoffice-guide-dataset-coverage-editing.png)

Select **Temporal Coverage** in the left-side menu. Choose **Calendar dates** and enter the example source period, 1996-01-01 to 1997-01-01 UTC. These dates describe when the dataset's contents were collected; the HTTP query's start and end defaults are separate settings.

![Draft dataset with the Temporal Coverage date fields being edited](/img/backoffice/backoffice-guide-dataset-temporal-editing.png)

Use the other sections (identifiers, contacts, providers, and categories) when they apply. See [dataset fields](./resource-fields.md#dataset-general-information) for field meanings.

## 4. Add a web-service distribution

A **distribution** tells the Platform how people can access a dataset. A dataset can have more than one distribution; here we'll add one that connects it to the Iceland API. When someone opens the distribution, the Platform sends a request to that service and displays its response.

1. In the dataset section menu, select **Distributions**. This is where you connect the catalogue record to its data access method.
2. Choose **Web service**, then select **Add distribution**.
3. Enter the distribution title, description, and license. These describe this way of accessing the data, which may have its own details and terms.
4. Choose **HTTP** as the web service type. HTTP connects to a custom API whose requests and responses follow that service's own rules. The Platform also supports standard types such as WFS, WMS, and WMTS; see [Web service types](./distribution-fields.md#web-service) if you're unsure which to choose. This API accepts a bounding box, so leave **Dynamic web service** off; that option is for services that accept one coordinate pair. See [Dynamic web service](./distribution-fields.md#dynamic-web-service) for details.
5. Under **Visible on**, select **MAP** and **TABLE**. These options tell the Platform which views to offer on the service card; they do not change the service or its response. The Platform can show the data only if it can interpret the response for each selected view. See [choosing views for a service](./distribution-fields.md#visible-on) for details.
6. Set **Template URL** to `https://api.vedur.is/epos/volcano/monitoring-data/eruption-images`, **Method** to `GET`, and **Format** to `application/geo+json`. These tell the Platform where to send its request, which HTTP method to use, and how to interpret the response. Leave **Request Body** empty because this example sends its values in the URL.

![Draft dataset with HTTP distribution fields being edited in the full Backoffice page](/img/backoffice/backoffice-guide-http-service-editing.png)

:::caution[Use your API's contract]
This Iceland API is only an example. Its URL, parameter names, coordinate order, and defaults are specific to this service. When you will describe your own service, use the details from its API documentation.
:::

## 5. Configure query parameters {/* #add-query-parameters */}

Parameters tell the Platform what values to send with a request. We'll add a simple text input first, then use the same pattern for the format and dates. The bounding box takes a few more steps because the API expects four coordinates joined into one value. The exact names and values here belong to the Iceland API; follow your own API's documentation when configuring another service.

### First, add a text parameter

1. In **Parameters**, select **Add parameter** and choose `STRING`. A string is a text value.
2. Set **Name** to `volcano_name`. This must match the API's query key exactly.
3. Set **Label** to **Volcano name**. This is the friendly name Platform users see.
4. Leave **Location** as `QUERY`; this API expects the value in the URL query string.
5. Leave **Required** off because the API allows this filter to be omitted. Leave **Semantic role** unset: this is a regular text filter, not a value the Platform needs to recognize specially.

![Parameters editor with the optional volcano_name string parameter selected and its name, label, query location, and required setting visible](/img/backoffice/backoffice-guide-parameters.png)

This adds an optional **Volcano name** filter to the service card. When a user enters a name, the Platform sends it as `volcano_name=...`; leaving it blank does not restrict the request.

### Add a format parameter {/* #format_type */}

Add another `STRING` parameter:

- **Name:** `format_type` - the API's query key.
- **Label:** **Formatted result** - the text shown to Platform users.
- **Location:** `QUERY`.
- Set **Semantic role** to **Format**. This lets the Platform recognize the value as a format choice.
- **Allowed values:** `GeoJSON` and `JSON`. These are the values this API accepts for `format_type`.
- **Default:** `GeoJSON`. Add the allowed values first, then set the default to one of them.
- **Required:** off. The parameter has a default value.
- **Read only:** on. The Platform uses this parameter internally to request output formats; it is not shown as an editable field on the service card. A parameter with the **Format** role should be read-only so users do not override the Platform's format requests. This lets the Platform request multiple supported formats and show each response in compatible views.

The query value `GeoJSON` is different from the response media type `application/geo+json` set in the HTTP configuration. See [format and allowed-value fields](./distribution-fields.md#parameters).

![Full Backoffice draft editor showing the format parameter fields and allowed values](/img/backoffice/backoffice-guide-format-parameter-editing.png)

![Close-up of the format parameter showing its Format role, read-only setting, GeoJSON default, and allowed values](/img/backoffice/backoffice-guide-format-parameter-detail.png)

### Add the bounding-box parameter

This API expects one `bbox` value, for example `bbox=63,-25,68.5,-10`. A `STRING` could hold that text, but the Platform would see it as one value. It could not connect the four coordinates to separate map controls or validate each one. We need four coordinate inputs, then need to combine them in the order the API expects. A `TEMPLATE` parameter lets us do exactly this.

With a template, each coordinate is a separate scalar parameter. The Platform recognizes each by its semantic role and uses them as map-bound controls; the template joins their values into the single `bbox` value for the request. See [how template parameters work](./distribution-fields.md#build-composite-values) for more detail.

Add a required `TEMPLATE` parameter:

- **Name:** `bbox` - the API's query key.
- **Label:** **Bounding box**.
- **Location:** `QUERY`.
- **Required:** on, because this API needs a bounding box with each request.
- **Template:**

  ```text
  {{.minlatitude}},{{.minlongitude}},{{.maxlatitude}},{{.maxlongitude}}
  ```

The placeholders refer to the scalar parameters you'll add inside the template. Keep them in the order required by this API: minimum latitude, minimum longitude, maximum latitude, then maximum longitude.

Under **Scalar parameters**, choose `FLOAT` and select **Add** four times. Configure each child as you would a regular parameter: give it a name and label, choose its semantic role, and set its required state, limits, and default. The role connects it to the correct map-bound control; limits prevent invalid coordinates, and defaults set the starting map area.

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

### Add the date parameters

Add two `DATETIME` parameters. Set their semantic roles to **Start date** and **End date** so the Platform connects them to its date controls.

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

**Layout** controls how the date a user selects is written into the request value. For example, if the user selects 13 March 2016 and the layout is `YYYY-MM`, the API receives `2016-03` rather than the full date. This API expects the full year-month-day value, so use `YYYY-MM-DD`. See [date layout](./distribution-fields.md#date-layout) for details.

![Editable start_time parameter in a draft, showing its Start date role, required setting, default, and YYYY-MM-DD layout](/img/backoffice/backoffice-guide-date-parameter.png)

:::tip[Service configuration complete]
This finishes describing the service and its parameters. Save the draft from the left-side **Actions** area. With these defaults, the API receives `bbox=63,-25,68.5,-10` and `format_type=GeoJSON`.

The [parameter reference](./distribution-fields.md#parameters) explains other options and how to adapt them to your API.
:::

## 6. Preview the draft on the Platform

Now we'll check the draft from a Platform user's point of view. A draft is private, so sign in to the Platform with the same account you used in the Backoffice.

1. Open the Platform in another tab and choose **Login -> Login / Register**.
2. Sign in as the editor. If prompted, activate **Metadata Preview** to see drafts that are not public yet.
3. In the preview status menu, include **Draft**. **Published** alone does not show drafts.
4. Under **Data**, open **Volcano Observations**. Select the distribution marked **DRAFT** to load its results.
5. Check the map or **TABLE**. Use **Advanced search filters** to enable the coordinate and date controls, narrow the northern bound or end date, then select **Apply**. **Set to defaults** restores the configured values.

![Full Platform page showing Metadata Preview, the draft distribution, and map results](/img/backoffice/backoffice-platform-draft-map.png)

## 7. Submit the draft and publish it {/* #review-and-publish */}

### Send your draft for review

The preview looked right? Go back to the Backoffice and open your draft. Select **Submit** to send it for review. Its status changes to **SUBMITTED**; it is not public yet and you can no longer edit it while it is under review.

![Draft editor with the Submit button outlined in red in the left-side Actions area](/img/backoffice/backoffice-guide-submit-draft.png)

### Wait for the review

Members subscribed to group submission notifications who have permission to publish or reject resources receive an email. A reviewer opens the submitted version and checks its metadata and service.

If everything is ready, the reviewer selects **Publish**.

![Backoffice review page showing the submitted resource and reviewer actions](/img/backoffice/backoffice-review-submission.png)

### If rejected, make requested changes and resubmit

If something needs fixing, the reviewer selects **Reject** and adds a note describing the changes needed. The resource status becomes **REJECTED**, the note stays on the record, and you receive it by email.

Open the rejected resource in the Backoffice and read the reviewer note. Select **Revert to Draft** to make the version editable again.

![Rejected draft showing the reviewer's note and the highlighted Revert to Draft action](/img/backoffice/backoffice-guide-rejected-note.png)

Make the requested changes, select **Save**, then select **Submit** again. The updated version goes back to the reviewers; it becomes public only after they publish it.

### After publication: available in the Platform

Once reviewers publish the resource, it is public. Anyone can find and open it in the Platform without signing in or enabling Metadata Preview.

![Full signed-out Platform page showing the published Iceland service and map results](/img/backoffice/backoffice-platform-published.png)

## That's the publishing cycle

And that's the core cycle for publishing a resource on the Platform: connect your existing service, describe it, preview it, submit it for review, and publish it. This guide covered the main steps; you can customize many other resource and service fields to fit your data.

Explore the [dataset field reference](./resource-fields.md), [dataset distribution and web service fields](./distribution-fields.md), and the [software application](./software-application-fields.md) and [software source code](./software-source-code-fields.md) field references for other resource types.
