---
title: Dataset fields
---

Look up metadata fields for datasets. Fields marked with `*` in the Backoffice are required. Optional sections can have required fields once you add an entry. For the more detailed service configuration, see [dataset distribution and web service fields](./distribution-fields.md).

## Dataset general information {/* #dataset-general-information */}

![Backoffice dataset draft showing General Information, including title, description, keywords, and navigation](/img/backoffice/backoffice-guide-dataset-general-editing.png)

Use **Title** <span id="title"> </span> for the catalogue name, such as `Volcanic eruption images from Iceland`, and **Description** <span id="description"> </span> for a plain-language summary of what the dataset contains and covers.

Add **Keywords** <span id="keywords"> </span> as search terms. Enter each term and press **Enter**. **Type** <span id="dataset-type"> </span> classifies the dataset using an available value, such as **Environmental**. **Version** <span id="version"> </span> is the data owner's version, such as `2026.1`; it is separate from the Backoffice revision number.

**Data sources** <span id="data-sources"> </span> are URLs identifying what the dataset was derived from. Press **Enter** after each URL, such as `https://example.org/observations`. **Conforms to** <span id="conforms-to"> </span> identifies a standard or specification the dataset follows, such as `https://www.rfc-editor.org/rfc/rfc7946` for GeoJSON. **Provenance** <span id="provenance"> </span> describes how the data was produced or processed, for example `Images supplied by observatory staff and checked against the eruption log.` **Quality annotation** <span id="quality-annotation"> </span> links to a quality statement, such as `https://example.org/quality-report.pdf`.

**Access Right** <span id="access-right"> </span> describes access to the data, such as **Public** or **Restricted**. It does not publish the record or grant group access. **Accrual periodicity** <span id="accrual-periodicity"> </span> describes how often the dataset is updated; choose **Irregular** when updates have no fixed schedule.

**Spatial resolution (metres)** <span id="spatial-resolution"> </span> is the smallest spatial detail represented; enter a non-negative number such as `10`. **Temporal resolution (seconds)** <span id="temporal-resolution"> </span> is the smallest represented time interval; enter a non-negative number such as `60`. **Created (UTC)** <span id="created"> </span> and **Updated (UTC)** <span id="updated"> </span> record when the dataset was created and last updated, for example `1996-01-01 00:00` and `2019-01-21 00:00` UTC.

## Spatial Coverage {/* #spatial-coverage */}

**WKT geometry** <span id="wkt-geometry"> </span> describes the dataset's area in EPSG:4326. Coordinates are longitude then latitude: `POINT (-17.38 64.50)`. Longitude must be between -180 and 180; latitude between -90 and 90. Use the map preview to catch swapped coordinates. This metadata is separate from the service's [request parameters](./distribution-fields.md#parameters).

## Temporal Coverage {/* #temporal-coverage */}

Select **Calendar dates** for a time interval or **Geological ages** for an interval measured in millions of years ago. Only the matching date or age fields apply to the selected type.

**Coverage type** <span id="coverage-type"> </span> chooses which time representation applies. Select **Calendar dates** and enter **Start time (UTC)** <span id="coverage-start-time"> </span> and **End time (UTC)** <span id="coverage-end-time"> </span> for the beginning and end of the dataset's time range, for example `1996-01-01 00:00` to `1997-01-01 00:00` UTC.

Select **Geological ages** to describe a range in millions of years ago. **Start age (MYA)** <span id="coverage-start-age"> </span> is the older boundary, for example `66`; **End age (MYA)** <span id="coverage-end-age"> </span> is the younger boundary, for example `23`. Enter values only for the selected coverage type.

![Temporal Coverage fields with Geological ages selected](/img/backoffice/backoffice-geological-coverage.png)

## Persistent Identifiers {/* #persistent-identifiers */}

Use **Add identifier** and enter the identifier assigned to the resource.

Enter both **Type** <span id="identifier-type"> </span>, the identifier scheme such as `DOI`, and **Identifier value** <span id="identifier-value"> </span>, the identifier assigned to this resource such as `10.1234/example`.

## Contact Points {/* #contact-points */}

Choose people or organizations that can answer questions about the resource. Use **Search contact points** to find an existing contact, add it, then check **Selected Contact Points**. The search box itself is not saved. A public support address is preferable where appropriate.

## Providers {/* #providers */}

For datasets, add the organizations responsible for providing the data. Search **Available Providers** by organization name and check **Selected Providers** before saving. A web service can also have its own provider under [Other web service details](./distribution-fields.md#other-web-service-details).

## Categories {/* #categories */}

Search **Available Categories** to choose terms from the resource group's category hierarchy, such as **Volcanological/petrological data**. Check **Selected Categories** before saving. If the group has no categories, ask the group administrator to configure its category hierarchy.

## Distributions {/* #distributions */}

A dataset can have multiple ways to access its data. Configure a downloadable file or a web service in **Distributions**. See [dataset distribution and web service fields](./distribution-fields.md) for downloadable files, HTTP APIs, and OGC services.
