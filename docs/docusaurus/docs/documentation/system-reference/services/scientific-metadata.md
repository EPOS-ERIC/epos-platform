---
title: Scientific Metadata Service
---

import MermaidFullScreen from '@site/src/components/MermaidFullScreen';

# Scientific Metadata Service

Scientific Metadata manages the Platform's catalogue and the lifecycle of its dataset and software metadata. The Backoffice is a separate application: it uses the Orchestrator API to work with this service, rather than a dedicated Backoffice backend service.

## Key Features

* **Catalogue metadata:** Manages datasets, their distributions and web services, software applications, and software source code.
* **Resource lifecycle:** Stores resource versions and supports drafting, submission, review, publication, and archival.
* **Shared metadata:** Manages groups, categories, organizations, and contact points used by resources.
* **Access control:** Manages users, group memberships, roles, and permissions for catalogue operations.
* **Notifications:** Prepares notification work for metadata and access events; the Orchestrator handles email delivery when configured.

## Metadata Workflow and Entity Lifecycle

Datasets, software applications, and software source code follow the same version lifecycle. Each logical resource belongs to one group and keeps a stable identifier across its versions.

### Possible Statuses

* **Draft (`DRAFT`):** An editable version being prepared.
* **Submitted (`SUBMITTED`):** An immutable version waiting for review.
* **Rejected (`REJECTED`):** An immutable version returned with a review note; it can be reopened as a draft.
* **Published (`PUBLISHED`):** The current public version.
* **Archived (`ARCHIVED`):** A former public version, replaced by another publication or unpublished.

### Life Cycle of an Entity

<MermaidFullScreen
title="Resource version lifecycle"
chart={`
flowchart LR
    D[DRAFT] -->|Submit| S[SUBMITTED]
    S -->|Withdraw| D
    S -->|Reject| R[REJECTED]
    R -->|Reopen| D
    S -->|Publish| P[PUBLISHED]
    P -->|Unpublish or replace| A[ARCHIVED]
    P -.->|Create new draft version| D
    A -.->|Create new draft version| D
    D -->|Discard| X[Deleted]
    R -->|Discard| X
`}
/>

A resource can have at most one published version and one active change version (`DRAFT`, `SUBMITTED`, or `REJECTED`). Publishing a submitted version archives any previous publication. Discarding a draft or rejected version permanently deletes that version; discard is not a lifecycle status. Draft edits use revision checks to prevent overwriting concurrent changes.

Organizations, contact points, and categories are shared live records rather than versioned resources. Changes to them affect referencing versions; deleting a shared record can remove its links from published or historical versions.

## Access Control and Roles

Access is based on group membership, roles, and additional permissions. Active group members can read their group's non-public versions; editing and review actions require the appropriate group or global permission. Published resources are publicly readable, but contact-point details are restricted.

* **`EDITOR`:** Creates and edits drafts and submits them for review.
* **`REVIEWER`:** Publishes or rejects submitted versions.
* **`GROUP_ADMIN`:** Manages group access and resources, including publishing and unpublishing.
* **`ADMIN`:** Manages access and resources across the deployment.

Users can hold multiple roles and receive additional permissions. There is no separate viewer role: active membership grants group read access. See [Backoffice roles and access](../../guides/backoffice/roles-and-access.md) for role and permission details.

## Accessing Scientific Metadata

Scientific Metadata exposes a gRPC interface to the Orchestrator and uses PostgreSQL with PostGIS for storage. Applications and external clients use the Orchestrator HTTP API rather than connecting directly to the service. For a practical metadata workflow, see [Publish a dataset](../../guides/backoffice/publish-a-dataset.md).
