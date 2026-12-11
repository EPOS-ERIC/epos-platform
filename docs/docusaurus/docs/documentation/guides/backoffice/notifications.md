---
title: Backoffice email notifications
---

The Backoffice can send email for access requests, resource review, and conversion requests. Email depends on your deployment's configuration. When enabled, users with an active group membership can subscribe to eligible group events from **My memberships**. Global subscriptions are managed by an administrator. Direct emails about your own request or resource do not require a subscription.

![My Memberships page with the Notifications section expanded and group email subscriptions visible](/img/backoffice/backoffice-guide-own-notifications.png)

## Manage your subscriptions

1. Open **My memberships** and find an **ACTIVE** membership.
2. Expand **Notifications** and select or clear the events you want to receive.
3. A disabled topic requires a permission your account does not have. Ask a group or global administrator if you need that subscription.

Administrators can manage another member's group subscriptions in **Manage Group -> Members** and global subscriptions in **Admin -> Manage -> Members -> Global Notifications**, where available.

If **Notifications** is absent on an active membership, ask the deployment administrator whether email is enabled. If options are available but messages do not arrive, verify your subscription and spam folder, then ask the administrator to check mail delivery.

## Group membership requests

**Trigger:** A user requests membership in a group.

**Who can subscribe:** Active group members who have `group.membership.manage`. A global administrator can also subscribe to requests across groups if they have `global.membership.manage`.

**Email contains:** Requester's name, group name, and links to review the request in group or global administration.

## Global membership requests

**Trigger:** A user requests membership in any group.

**Who can subscribe:** Global users with `global.membership.manage`.

**Email contains:** Requester's name, requested group, and links to review group or global requests.

## Group role requests

**Trigger:** A group member requests an additional role.

**Who can subscribe:** Active group members who have `group.role.manage`. The eligible global role-request subscribers can also receive the event.

**Email contains:** Requester's name, group name, requested role, and links to review group or global requests.

## Global role requests

**Trigger:** A member requests an additional role in any group.

**Who can subscribe:** Global users with `global.role.manage`.

**Email contains:** Requester's name, group name, requested role, and links to review group or global requests.

## Group resource submissions

**Trigger:** An editor submits a resource for review in a group.

**Who can subscribe:** Active group members with either `group.resource.publish` or `group.resource.reject`. Global subscribers need either `global.resource.publish` or `global.resource.reject`.

**Email contains:** Resource name, a link to the resource, submitter, group, resource type, resource ID, version ID, revision, and status.

## Global resource submissions

**Trigger:** A resource is submitted for review in any group.

**Who can subscribe:** Global users with either `global.resource.publish` or `global.resource.reject`.

**Email contains:** The same resource and submitter details as a group submission email.

## Group resource publications

**Trigger:** A reviewer publishes a resource in a group.

**Who can subscribe:** Active group members. The resource submitter also receives a direct email. Global users can subscribe to publications across groups.

**Email contains:** Resource name, a link to the resource, publisher, group, resource type, resource ID, version ID, revision, and status.

## Global resource publications

**Trigger:** A resource is published in any group.

**Who can subscribe:** Global users. Group subscribers and the resource submitter receive their own publication email.

**Email contains:** The same resource and publisher details as a group publication email.

## Conversion requests

**Trigger:** A user requests conversion of a web-service distribution.

**Who can subscribe:** Global users with `global.converter.manage`.

**Email contains:** Requester, dataset and distribution names and IDs, web-service type, requested visualizations, input format, service default URL when available, and the request message.

## Direct emails

Direct emails go to the person whose request or access changed. They do not appear as subscription options.

### Membership accepted

Sent to the requester when an administrator accepts a membership request. The email identifies the group and administrator and links to **My memberships**.

### Membership rejected

Sent to the requester when an administrator rejects a membership request. The email identifies the group and administrator and links to **My memberships**.

### Role request accepted

Sent to the requester when an administrator accepts a role request. The email identifies the group, requested role, and administrator and links to **My memberships**.

### Role request rejected

Sent to the requester when an administrator rejects a role request. The email identifies the group, requested role, and administrator and links to **My memberships**.

### Role assigned

Sent to the user when an administrator assigns a role. The email names the role and assigning administrator. It also identifies the group for group-scoped access.

### Permission assigned

Sent to the user when an administrator grants a direct permission. The email names the permission and granting administrator. It also identifies the group for group-scoped access.

### Resource rejected

Sent to the resource submitter when a reviewer rejects a submission. The email includes the resource identity, status, and rejection note when one was entered.

### Resource unpublished

Sent to the resource submitter when a published resource is unpublished. The email includes the resource identity and current status.
