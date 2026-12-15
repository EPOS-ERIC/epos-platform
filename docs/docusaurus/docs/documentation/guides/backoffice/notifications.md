---
title: Backoffice email notifications
---

Use this guide to choose which Backoffice events you hear about and to find out who receives each email. Email notifications must be enabled in your deployment. Group subscriptions cover one group; global subscriptions cover events across groups. Direct emails about your own requests, access, or resources do not require a subscription.

## Manage your subscriptions

Let's choose the group events you want to receive. You need an **ACTIVE** membership in that group.

1. Open **My memberships** and find the group.
2. Expand **Notifications**. This will show the group's available email topics.
3. Select or clear the events you want to receive. Your selection will be saved as you make changes.

![Active membership with the Notifications section and group email topics highlighted](/img/backoffice/backoffice-guide-own-notifications.png)

A disabled topic requires a permission you do not have. Ask a group or global administrator if you need it; see [roles and access](./roles-and-access.md) for the available permissions.

## Manage another member's notifications

Administrators with notification-management permission can change subscriptions for other users. Before changing a setting, check the selected user and group; changes are saved as they are made.

### Group subscriptions

1. Open the group and select **Manage Group -> Members**.
2. Find an active member and select **Manage**. This will open the member's settings.
3. Under **Notifications**, select or clear the eligible group events for that member.

![Group member settings with notification topics and unavailable options highlighted](/img/backoffice/backoffice-notifications-group-admin.png)

### Global subscriptions

1. Select **Manage -> Members**, find the user, and select **Manage**.
2. Under **Global Notifications**, select or clear the eligible deployment-wide events. In the same dialog, expand **Notifications** on an active group membership to manage that group's subscriptions.

![Global user settings with group and global notification options highlighted](/img/backoffice/backoffice-notifications-global-admin.png)

Unavailable topics indicate that the selected user lacks a required permission. Global notification management requires `global.notification.manage`; group notification management requires `group.notification.manage` or `global.notification.manage`. The event descriptions below list recipient requirements.

## Not receiving emails?

If **Notifications** is absent on an active membership, ask your deployment administrator whether email is enabled. If options are available but messages do not arrive, check the subscription and spam folder, then ask the administrator to check mail delivery.

## Which events send email?

The following sections describe each subscription topic and direct email. A user must meet the listed permission requirements as well as have the relevant subscription for subscribed events.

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

Direct emails go to the person whose request, access, or resource changed. They do not appear as subscription options.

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

### Resource published

Sent to the resource submitter when a reviewer publishes the resource. This direct email does not require a publication subscription.

### Resource rejected

Sent to the resource submitter when a reviewer rejects a submission. The email includes the resource identity, status, and rejection note when one was entered.

### Resource unpublished

Sent to the resource submitter when a published resource is unpublished. The email includes the resource identity and current status.
