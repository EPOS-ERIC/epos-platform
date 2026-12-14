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
