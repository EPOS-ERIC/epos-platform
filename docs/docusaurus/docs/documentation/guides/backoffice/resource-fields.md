---
title: Dataset fields
toc_max_heading_level: 4
---

Look up metadata fields for datasets. Fields marked with `*` in the Backoffice are required. Optional sections can have required fields once you add an entry. For the more detailed service configuration, see [dataset distribution and web service fields](./distribution-fields.md).

## Dataset general information

![Backoffice dataset draft showing General Information, including title, description, keywords, and navigation](/img/backoffice/backoffice-guide-dataset-general-editing.png)

#### Title

The catalogue name, such as `Volcanic eruption images from Iceland`. Required.

![Dataset title highlighted in the Backoffice draft](/img/backoffice/dataset-field-title-backoffice.png)

The legacy Platform's **Name** in the details popup belongs to a distribution card, not this dataset title.

#### Description

A plain-language summary of what the dataset contains and covers. Required.

![Dataset description highlighted in the Backoffice draft](/img/backoffice/dataset-field-description-backoffice.png)

The legacy Platform's **Description** in the details popup belongs to a distribution card, not this dataset description.

#### Keywords

Search terms for the dataset. Enter each term and press **Enter**.

![Dataset keywords highlighted in the Backoffice draft](/img/backoffice/dataset-field-keywords-backoffice.png)
![Matching keywords highlighted in the Platform draft details](/img/backoffice/dataset-field-keywords-platform.png)

#### Data sources

URLs identifying what the dataset was derived from, such as `https://example.org/observations`. Press **Enter** after each URL.

![Dataset data sources highlighted in the Backoffice draft](/img/backoffice/dataset-field-data-sources-backoffice.png)
![Matching data source highlighted in the Platform draft details](/img/backoffice/dataset-field-data-sources-platform.png)

#### Accrual periodicity

How often the dataset is updated. Choose **Irregular** when updates have no fixed schedule.

![Dataset accrual periodicity highlighted in the Backoffice draft](/img/backoffice/dataset-field-accrual-periodicity-backoffice.png)
![Matching update frequency highlighted in the Platform draft details](/img/backoffice/dataset-field-accrual-periodicity-platform.png)

#### Quality annotation

A link to a quality statement, such as `https://example.org/quality-report.pdf`.

![Dataset quality annotation highlighted in the Backoffice draft](/img/backoffice/dataset-field-quality-annotation-backoffice.png)
![Matching quality assurance link highlighted in the Platform draft details](/img/backoffice/dataset-field-quality-annotation-platform.png)

#### Access Right

Describes access to the data, such as **Public** or **Restricted**. It does not publish the record or grant group access.

![Dataset access right highlighted in the Backoffice draft](/img/backoffice/dataset-field-access-right-backoffice.png)

#### Version

The data owner's version, such as `2026.1`. This is separate from the Backoffice revision number.

![Dataset version highlighted in the Backoffice draft](/img/backoffice/dataset-field-version-backoffice.png)
![Matching dataset version highlighted in the Platform draft details](/img/backoffice/dataset-field-version-platform.png)

#### Created (UTC)

When the dataset was created, for example `1996-01-01 00:00` UTC.

![Dataset creation time highlighted in the Backoffice draft](/img/backoffice/dataset-field-created-backoffice.png)

#### Updated (UTC)

When the dataset was last updated, for example `2019-01-21 00:00` UTC.

![Dataset update time highlighted in the Backoffice draft](/img/backoffice/dataset-field-updated-backoffice.png)

## Spatial Coverage

#### WKT geometry

The dataset's area in EPSG:4326. Coordinates are longitude then latitude: `POINT (-17.38 64.50)`. Longitude must be between -180 and 180; latitude between -90 and 90. Use the map preview to catch swapped coordinates. This metadata is separate from the service's [request parameters](./distribution-fields.md#parameters).

![Dataset WKT geometry highlighted in the Backoffice draft](/img/backoffice/dataset-field-wkt-geometry-backoffice.png)
![Matching spatial coverage map highlighted in the Platform draft details](/img/backoffice/dataset-field-wkt-geometry-platform.png)

## Temporal Coverage

Select **Calendar dates** for a time interval or **Geological ages** for an interval measured in millions of years ago. Only the matching date or age fields apply to the selected type.

#### Coverage type

Choose **Calendar dates** or **Geological ages**. Only fields for the selected type apply.

![Temporal coverage type highlighted in the Backoffice draft](/img/backoffice/dataset-field-coverage-type-backoffice.png)

#### Start time (UTC)

For calendar dates, the beginning of the dataset's time range, for example `1996-01-01 00:00` UTC.

![Dataset start time highlighted in the Backoffice draft](/img/backoffice/dataset-field-coverage-start-time-backoffice.png)
![Matching temporal coverage range highlighted in the Platform draft details](/img/backoffice/dataset-field-coverage-start-time-platform.png)

#### End time (UTC)

For calendar dates, the end of the dataset's time range, for example `1997-01-01 00:00` UTC.

![Dataset end time highlighted in the Backoffice draft](/img/backoffice/dataset-field-coverage-end-time-backoffice.png)
![Matching temporal coverage range highlighted in the Platform draft details](/img/backoffice/dataset-field-coverage-end-time-platform.png)

#### Start age (MYA)

For geological ages, the older boundary in millions of years ago, for example `66`.

![Dataset start age highlighted in the Backoffice draft](/img/backoffice/dataset-field-coverage-start-age-backoffice.png)

#### End age (MYA)

For geological ages, the younger boundary in millions of years ago, for example `23`.

![Dataset end age highlighted in the Backoffice draft](/img/backoffice/dataset-field-coverage-end-age-backoffice.png)

## Persistent Identifiers

Use **Add identifier** and enter the identifier assigned to the resource.

#### Type

The identifier scheme, such as `DOI`. Required when adding an identifier.

![Persistent identifier type highlighted in the Backoffice draft](/img/backoffice/dataset-field-identifier-type-backoffice.png)

#### Identifier value

The identifier assigned to this resource, such as `10.1234/example`. Required when adding an identifier.

![Persistent identifier value highlighted in the Backoffice draft](/img/backoffice/dataset-field-identifier-value-backoffice.png)
![Matching persistent identifier highlighted in the Platform draft details](/img/backoffice/dataset-field-identifier-value-platform.png)

## Contact Points

Choose people or organizations that can answer questions about the resource. Use **Search contact points** to find an existing contact, add it, then check **Selected Contact Points**. The search box itself is not saved. A public support address is preferable where appropriate.

## Providers

For datasets, add the organizations responsible for providing the data. Search **Available Providers** by organization name and check **Selected Providers** before saving. A web service can also have its own provider under [Other web service details](./distribution-fields.md#other-web-service-details).

![Backoffice draft with Example Volcano Research Organization in Selected Providers](/img/backoffice/dataset-field-providers-backoffice.png)
![Platform draft details popup with the same organization under Data Provider(s)](/img/backoffice/dataset-field-providers-platform.png)

## Categories

Search **Available Categories** to choose terms from the resource group's category hierarchy, such as **Volcanology**. Check **Selected Categories** before saving. If the group has no categories, ask the group administrator to configure its category hierarchy.

![Backoffice draft with Volcanology in Selected Categories](/img/backoffice/dataset-field-categories-backoffice.png)
![Platform draft service card with Volcanology highlighted under Categories](/img/backoffice/dataset-field-categories-platform.png)

## Distributions

A dataset can have multiple ways to access its data. Configure a downloadable file or a web service in **Distributions**. See [dataset distribution and web service fields](./distribution-fields.md) for downloadable files, HTTP APIs, and OGC services.

![Platform catalogue showing the draft service card that represents the dataset's distribution](/img/backoffice/dataset-field-distributions-platform.png)
