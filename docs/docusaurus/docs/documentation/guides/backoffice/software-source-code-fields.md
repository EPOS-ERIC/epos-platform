---
title: Software source code fields
---

A software source code record describes code used to build or run software. In Backoffice, open a resource under **Facilities** and edit its **General Information**. Fields marked with `*` are required. The record is represented as [`schema:SoftwareSourceCode`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwaresourcecode) in EPOS-DCAT-AP v3; links below identify corresponding properties where applicable.

## General information

### Title

Enter the name of the software project or codebase, for example `EPOS Catalogue Parser`. Use a name that distinguishes it from the application built from the code, if both have records. This required field maps to [`schema:name`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwaresourcecode.name); Platform shows it as **Name**.
![Backoffice source-code Title field highlighted](/img/backoffice/software-source-field-general-title.png)
![Platform source-code Name row highlighted in Details](/img/backoffice/software-source-platform-name.png)

### Description

Explain what the code does and what it is used to build or run. For example: `Python tools for validating and importing EPOS catalogue metadata.` This required field maps to [`schema:description`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwaresourcecode.description) and appears as **Description** in Platform Details.
![Backoffice source-code Description field highlighted](/img/backoffice/software-source-field-general-description.png)
![Platform source-code Description row highlighted in Details](/img/backoffice/software-source-platform-description.png)

### Keywords

Add short terms users might search for, such as `metadata`, `importer`, or `Python`. Enter each term and press **Enter**; choose terms that describe the code, not just its organization or repository host. Keywords map to [`schema:keywords`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwaresourcecode.keywords) and appear as **Keywords** in Platform Details.
![Backoffice source-code Keywords field highlighted](/img/backoffice/software-source-field-general-keywords.png)
![Platform source-code Keywords row highlighted in Details](/img/backoffice/software-source-platform-keywords.png)

### Webpage

Optionally enter a public HTTPS page about the project, such as its documentation or project homepage. This is separate from **Repository**, which should link to the code hosting location. It maps to [`schema:url`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwaresourcecode.url) and appears as **Web Page** in Platform Details.
![Backoffice source-code Webpage field highlighted](/img/backoffice/software-source-field-general-webpage.png)
![Platform source-code Web Page row highlighted in Details](/img/backoffice/software-source-platform-web-page.png)

### License

Enter the license or usage terms applying to the source code, for example `Apache-2.0` or a stable license URL. Use the terms under which users may use, modify, or redistribute the code; do not assume they match the license of a built application or related data. This maps to [`schema:license`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwaresourcecode.license) and appears as **License** in Platform Details.
![Backoffice source-code License field highlighted](/img/backoffice/software-source-field-general-license.png)
![Platform source-code License row highlighted in Details](/img/backoffice/software-source-platform-license.png)

### Version

Enter the code release or version identifier, for example `1.2.0` or a tagged release name. Use the version assigned by the project; this is not the Backoffice resource revision. It maps to [`schema:softwareVersion`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwaresourcecode.softwareversion) and appears as **Version** in Platform Details.
![Backoffice source-code Version field highlighted](/img/backoffice/software-source-field-general-version.png)
![Platform source-code Version row highlighted in Details](/img/backoffice/software-source-platform-version.png)

## Source code details

### Repository

Enter the HTTPS URL of the source-code repository, for example `https://example.org/code/catalogue-parser`. Link directly to the repository users can inspect or clone, not just the hosting provider's homepage. This field is URL-validated and maps to [`schema:codeRepository`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwaresourcecode.coderepository). Platform displays this repository URL under **Download URL** for software source code.
![Backoffice source-code Repository field highlighted](/img/backoffice/software-source-field-general-repository.png)
![Platform source-code repository URL shown as Download URL in Details](/img/backoffice/software-source-platform-download-url.png)

### Programming Languages

List the programming language(s) used in the code, such as `Python` or `Python, TypeScript`. Use recognizable language names; do not enter runtime or framework names here (those belong under **Runtime Platform**). This maps to [`schema:programmingLanguage`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwaresourcecode.programminglanguage); Platform labels the row **Programming Language**.
![Backoffice source-code Programming Languages field highlighted](/img/backoffice/software-source-field-general-programming-languages.png)
![Platform source-code Programming Language row highlighted in Details](/img/backoffice/software-source-platform-programming-language.png)

### Software Requirements

Describe software packages, libraries, services, or tools needed to build or run the code, for example `GDAL 3 and PostgreSQL 16`. Include versions where they matter for reproducibility. Put the execution environment or framework in **Runtime Platform** instead. This maps to [`schema:softwareRequirements`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwaresourcecode.softwarerequirements) and appears as **Requirements** in Platform Details.
![Backoffice source-code Software Requirements field highlighted](/img/backoffice/software-source-field-general-software-requirements.png)
![Platform source-code Requirements row highlighted in Details](/img/backoffice/software-source-platform-requirements.png)

### Runtime Platform

Name the runtime, framework, or execution environment needed by the code, such as `Python 3.12` or `Node.js 22`. This helps users determine where the software can execute; list supporting packages separately under **Software Requirements**. This maps to [`schema:runtimePlatform`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwaresourcecode.runtimeplatform) and appears as **Runtime Platform** in Platform Details.
![Backoffice source-code Runtime Platform field highlighted](/img/backoffice/software-source-field-general-runtime-platform.png)
![Platform source-code Runtime Platform row highlighted in Details](/img/backoffice/software-source-platform-runtime-platform.png)

## Creators

Search **Available Creators** by organization name and add the organization(s) that created the source code; then verify the selection under **Selected Creators**. Creator identifies who made the code, not necessarily who hosts the repository or operates software built from it. Search text only filters the available list. This maps to [`schema:creator`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwaresourcecode.creator) and appears as **Creator(s)** in Platform Details.
![Backoffice source-code Creators selector highlighted](/img/backoffice/software-source-field-creators.png)
![Platform source-code Creator(s) row highlighted in Details](/img/backoffice/software-source-platform-creators.png)

## Persistent identifiers

Use **Add identifier** when the source code has a stable external identifier, such as a DOI. Complete both fields; the scheme and value together identify the code resource. The identifier maps to [`adms:identifier`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwaresourcecode.identifier).
![Backoffice source-code Persistent Identifiers section highlighted](/img/backoffice/software-source-field-persistent-identifiers.png)

### Type

Choose the scheme that issued the identifier, such as **DOI**. Select the scheme matching the value you enter; do not choose DOI for an internal catalogue ID. Type and identifier value must be provided together.
![Backoffice source-code identifier Type field highlighted](/img/backoffice/software-source-field-identifier-type.png)

### Identifier value

Enter the identifier assigned by the selected scheme, for example `10.1234/example`. Enter the identifier itself, not a resolver URL, unless that is the value issued by the scheme. Type and value must be provided together. Platform displays DOI values under **Persistent Identifier(s)**; it does not display the identifier type as a separate field.
![Backoffice source-code identifier value field highlighted](/img/backoffice/software-source-field-identifier-value.png)
![Platform source-code Persistent Identifier(s) row highlighted in Details](/img/backoffice/software-source-platform-persistent-identifiers.png)

## Contact Points

Select existing contact points for questions about the code, repository, or build process. Verify the intended people or organizations under **Selected Contact Points**. Choose contacts able to answer source-code questions; do not add someone without their organization's approval. Contact points map to [`schema:contactPoint`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwaresourcecode.contactpoint). Platform does not list these contacts in Details; it offers a **Contact Us** action instead.
![Backoffice source-code Contact Points selector highlighted](/img/backoffice/software-source-field-contact-points.png)

## Categories

Choose the category or categories that describe the source code's subject or purpose, then confirm them under **Selected Categories**. Available categories come from the resource group's category hierarchy; if the appropriate term is missing, ask a group administrator rather than selecting an unrelated category. Categories map to [`dcat:theme`](https://epos-eu.github.io/EPOS-DCAT-AP/v3/#softwaresourcecode.category) and are shown in Platform Details. See [dataset Categories](./resource-fields.md#categories) for more about the shared category hierarchy.
![Backoffice source-code Categories selector highlighted](/img/backoffice/software-source-field-categories.png)
![Platform source-code Categories row highlighted in Details](/img/backoffice/software-source-platform-categories.png)
