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
