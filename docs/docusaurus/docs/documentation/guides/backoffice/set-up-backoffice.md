---
title: Set up the Backoffice (deployment administrators)
---

Create a group to give a team a place to manage catalogue resources. This guide is for deployment administrators with the global `ADMIN` role. If you are joining an existing group, follow [Request access to a group](./join-a-group.md).

You must already have a Backoffice account with global `ADMIN` access. Ask the deployment operator to provision the first global administrator; the repository does not define a universal bootstrap procedure. In the local OSS AAI deployment, an initial login account may be seeded, but it is not automatically assigned the Backoffice `ADMIN` role.

## Concepts, groups, and categories {/* #concepts-and-groups */}

A **concept** is a top-level catalogue section in the Platform, such as **Data**, **Software**, or **Facilities**. Each group belongs to one concept: for example, resources in **Volcano Observations** appear under **Data**.

A **group** organizes resources for a team and scopes member access. **Categories** classify resources within a group; they are managed separately from the group's concept. See [Dataset categories](./resource-fields.md#categories) and [Roles and access](./roles-and-access.md).

![Volcano Observations group assigned to Data, with its category scheme managed separately](/img/backoffice/backoffice-setup-group-concept-categories.png)

## Create a group

1. Sign in to your deployment's Backoffice as a global administrator.
2. Select **Manage**, then open **Groups & Categories**.

   ![Global Administration page with Groups & Categories highlighted](/img/backoffice/backoffice-setup-manage-groups.png)

3. In the **Groups** section, select **Add New Group**.

   ![Groups list with Add New Group highlighted](/img/backoffice/backoffice-setup-groups-list.png)

4. Enter a **Name**, such as `Volcano Observations`, and choose its required **Concept**, such as **Data**. The concept determines which Platform section contains the group's resources.
5. Optionally add a **Logo URL**. The other optional fields let you set group display and descriptive metadata.

   ![New group form with Name, Concept, Logo URL, and Create group highlighted](/img/backoffice/backoffice-setup-add-group-form.png)

6. Select **Create group**. The group appears in the list. To add or maintain its categories, select that group's scheme in the **Categories** section and manage the category hierarchy there.
7. Have contributors [request access](./join-a-group.md). In **Manage -> Requests**, review their membership requests and assign the roles they need. Assign `EDITOR` to contributors preparing resources, `REVIEWER` to users reviewing submissions, and `GROUP_ADMIN` to someone managing group access and settings. See [Backoffice roles and access](./roles-and-access.md#approve-a-request).

Continue with [Publish a dataset](./publish-a-dataset.md) to create and publish the group's first resource.
