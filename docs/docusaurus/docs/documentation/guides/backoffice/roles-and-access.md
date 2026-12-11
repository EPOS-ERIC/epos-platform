---
title: Backoffice roles and access
---

A **concept** is a top-level catalogue area such as **Data**. A **group** organizes resources within a concept and sets the scope of access. A **membership** connects your account to a group. Roles and direct permissions determine which actions you can take there.

## Which role do I need?

- To prepare a dataset or configure its service, request `EDITOR`.
- To check submitted records and publish them, request `REVIEWER`.
- To approve group membership requests or manage group settings, ask for `GROUP_ADMIN`.
- `ADMIN` is for deployment-wide administration, not dataset contribution.

For your first role, follow [Request access to a group](./join-a-group.md). Group administrators assign roles; the role you request is not guaranteed.

## Roles

Roles grant sets of permissions. A user can have more than one role, and administrators can grant individual permissions. Check **Direct permissions** and **Role permissions** in **My memberships** if the UI differs from what you expect.

### Global admin (`ADMIN`)

This role applies across the deployment. Administrators can manage groups, users, access, shared catalogue settings, and resource workflows across groups.

### Group admin (`GROUP_ADMIN`)

This role applies within its assigned group. Group admins can manage group membership and roles, categories, and group resources, including publishing and unpublishing.

### Editor (`EDITOR`)

This role applies within its assigned group. Editors can create and edit drafts, preview them on the Platform, submit them for review, and manage their own draft workflow.

### Reviewer (`REVIEWER`)

This role applies within its assigned group. Reviewers can review submitted versions and publish or reject them.

Administrators can grant additional direct permissions. Some permissions are global and others apply to one group. A direct permission adds access without assigning a role.

## Group permissions

These permissions apply to one group. An administrator can grant them directly to an active member. Roles provide some of the same permissions; check **Role permissions** and **Direct permissions** on the membership page.

### Resource workflow

**Create resources** <span id="group-resource-create"> </span> (`group.resource.create`) allows creating an empty draft, creating a draft from an existing resource, or copying a published resource into this group.

**Edit drafts** <span id="group-resource-edit"> </span> (`group.resource.edit`) allows changing metadata and links on draft resources owned by this group.

**Submit drafts** <span id="group-resource-submit"> </span> (`group.resource.submit`) submits this group's drafts for review. Submitted versions become immutable until withdrawn or rejected.

**Withdraw submissions** <span id="group-resource-withdraw"> </span> (`group.resource.withdraw`) returns this group's submitted resource versions to editable draft status.

**Reopen rejections** <span id="group-resource-reopen"> </span> (`group.resource.reopen`) returns this group's rejected resource versions to editable draft status.

**Discard changes** <span id="group-resource-discard"> </span> (`group.resource.discard`) permanently deletes this group's draft or rejected resource versions.

**Reject submissions** <span id="group-resource-reject"> </span> (`group.resource.reject`) rejects submitted resource versions in this group and allows a rejection note.

**Publish resources** <span id="group-resource-publish"> </span> (`group.resource.publish`) publishes submitted resource versions in this group. Existing publications are archived.

**Unpublish resources** <span id="group-resource-unpublish"> </span> (`group.resource.unpublish`) archives this group's currently published resource version without publishing a replacement.

### Group administration

**Manage memberships** <span id="group-membership-manage"> </span> (`group.membership.manage`) allows accepting, rejecting, or revoking membership requests for this group.

**Manage group roles** <span id="group-role-manage"> </span> (`group.role.manage`) allows assigning or removing `EDITOR` and `REVIEWER` roles for active group members. It does not manage `GROUP_ADMIN`.

**Manage group permissions** <span id="group-permission-manage"> </span> (`group.permission.manage`) allows granting or revoking group-scoped direct permissions for active members.

**Manage group notifications** <span id="group-notification-manage"> </span> (`group.notification.manage`) allows managing notification subscriptions for this group.

**Manage categories** <span id="group-category-manage"> </span> (`group.category.manage`) allows creating, editing, reparenting, or deleting canonical categories in this group.

## Global permissions

These permissions apply across the deployment. The `ADMIN` role includes the global permissions listed here. Administrators can also manage individual permissions where their access allows it.

### User access and administration

**Manage memberships** <span id="global-membership-manage"> </span> (`global.membership.manage`) allows listing users and accepting, rejecting, or revoking memberships in every group.

**Manage group roles** <span id="global-role-manage"> </span> (`global.role.manage`) allows listing users and assigning or removing group roles in every group, including `GROUP_ADMIN`.

**Manage permissions** <span id="global-permission-manage"> </span> (`global.permission.manage`) allows listing users and granting or revoking global permissions.

**Manage global admins** <span id="global-admin-manage"> </span> (`global.admin.manage`) allows assigning or removing the global `ADMIN` role.

**Block users** <span id="global-user-block"> </span> (`global.user.block`) allows blocking or unblocking users. **Revoke user API tokens** <span id="global-user-api-token-revoke"> </span> (`global.user_api_token.revoke`) allows revoking another user's API token.

**Manage global notifications** <span id="global-notification-manage"> </span> (`global.notification.manage`) allows managing global and group notification subscriptions.

### Resource workflow

Global resource permissions apply to resources in any group.

**Read resources** <span id="global-resource-read"> </span> (`global.resource.read`) allows reading all resource versions and contact points.

**Create resources** <span id="global-resource-create"> </span> (`global.resource.create`) allows creating an empty draft, creating a draft from an existing resource, or copying a published resource into any group.

**Edit drafts** <span id="global-resource-edit"> </span> (`global.resource.edit`) allows changing metadata and links on drafts owned by any group.

**Submit drafts** <span id="global-resource-submit"> </span> (`global.resource.submit`) submits drafts from any group for review. Submitted versions become immutable until withdrawn or rejected.

**Withdraw submissions** <span id="global-resource-withdraw"> </span> (`global.resource.withdraw`) returns submitted versions from any group to editable draft status. **Reopen rejections** <span id="global-resource-reopen"> </span> (`global.resource.reopen`) returns rejected versions to editable draft status.

**Discard changes** <span id="global-resource-discard"> </span> (`global.resource.discard`) permanently deletes draft or rejected versions from any group.

**Reject submissions** <span id="global-resource-reject"> </span> (`global.resource.reject`) rejects submitted versions from any group and allows a rejection note.

**Publish resources** <span id="global-resource-publish"> </span> (`global.resource.publish`) publishes submitted versions from any group. Existing publications are archived. **Unpublish resources** <span id="global-resource-unpublish"> </span> (`global.resource.unpublish`) archives currently published versions without publishing a replacement.

### Catalogue and deployment settings

**Manage organizations** <span id="global-organization-manage"> </span> (`global.organization.manage`) allows creating, editing, and deleting canonical organizations and managing their identifiers and hierarchy.

**Manage contact points** <span id="global-contact-point-manage"> </span> (`global.contact_point.manage`) allows creating, editing, and deleting canonical contact points.

**Manage groups** <span id="global-group-manage"> </span> (`global.group.manage`) allows creating, editing, and deleting groups and their metadata. **Manage concepts** <span id="global-concept-manage"> </span> (`global.concept.manage`) allows creating, editing, and deleting concepts.

**Manage categories** <span id="global-category-manage"> </span> (`global.category.manage`) allows creating, editing, reparenting, or deleting canonical categories in any group.

**Manage configurations** <span id="global-configuration-manage"> </span> (`global.configuration.manage`) allows managing official configurations and every user's personal configurations.

### Conversions and monitoring

**Manage converters** <span id="global-converter-manage"> </span> (`global.converter.manage`) allows managing conversion plugins and their distribution relations.

**Read monitoring targets** <span id="global-monitoring-read"> </span> (`global.monitoring.read`) allows reading published distribution monitoring targets.

## Request access or another role

On an active membership card, select **Request role** if you need an additional role in the same group. `GROUP_ADMIN` is assigned by an authorized administrator; it isn't a contributor request option. For a first membership, follow [Request access to a group](./join-a-group.md).

## Approve a request

1. As a group admin, open the group and select **Manage Group -> Requests**. As a global admin, select **Manage -> Requests** for requests across the deployment.
2. Check the group and requested role. Select the roles the user needs, then choose **Accept and assign**. If the request isn't appropriate, choose **Reject**.
3. Ask the contributor to check their **My memberships** page for the result.

![Global Administration page with Requests highlighted](/img/backoffice/backoffice-guide-manage-requests-home.png)

The Requests page separates membership requests from requests for additional roles. Open a pending membership request, select the roles to assign, and choose **Accept and assign**.

![Global Requests page with a pending membership request and role choices](/img/backoffice/backoffice-guide-manage-requests.png)

Use **Manage Group -> Members** to inspect active members and adjust roles or permissions if your account allows it. To change email preferences, see [Email notifications](./notifications.md).
