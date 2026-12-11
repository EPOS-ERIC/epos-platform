---
title: Set up the Backoffice (deployment administrators)
---

This page explains how concepts and groups organize the catalogue. The setup steps below are for deployment administrators. If you are joining an existing deployment, start with [Request access to a group](./join-a-group.md).

## Concepts and Groups {/* #concepts-and-groups */}

**Concepts** are the top-level catalogue sections in the Platform, shown as tabs such as **Data**, **Software**, and **Facilities**. In the Backoffice, a group belongs to one concept. For example, **Volcano Observations** belongs to **Data**, so its resources appear in the Platform's Data section.

A **group** is the catalogue area for a team or organization. It owns its resources and controls who can work on them. In the Platform, users can open the same group to browse its published resources. **Categories** classify resources within a group; they are separate from concepts. See [resource categories](./resource-fields.md#categories) and [roles and access](./roles-and-access.md) for more detail.

![Backoffice Groups and Categories page showing each group assigned to a concept](/img/backoffice/backoffice-guide-groups-categories.png)

![Platform Data section showing the Volcano Observations group and its published dataset](/img/backoffice/backoffice-platform-published.png)

## Set up a group (deployment administrators)

On a new deployment, create a group where contributors can prepare resources and reviewers can publish them. You need a global administrator account.

1. Open your deployment's Backoffice URL, select **Login**, and sign in as the configured administrator.
2. Select **Manage** in the left navigation, then choose **Groups & Categories**.

![Global Administration page with Groups & Categories highlighted](/img/backoffice/backoffice-guide-manage-home.png)

3. On the **Groups & Categories** page, select **Add New Group**. The screenshot above shows where to find it.

4. Enter **Volcano Observations** as the **Name** and select **Data** as the **Concept**. This places the group in the Platform's Data section. Default concepts are **Data**, **Software**, and **Facilities**.
5. Optional: add a **Logo URL** to show the group's icon on the Platform. This example uses `https://github.com/epos-eu/platform-gui-icons/blob/main/tcs_volcano_observations.png?raw=true`.

![Add New Group form over the Groups & Categories page, with the example name, concept, and logo URL](/img/backoffice/backoffice-group-logo-setting.png)

6. Select **Create group**. The new group appears in the list.
7. Have contributors [request access](./join-a-group.md). To assign roles, open **Manage -> Requests**, select a request, choose the roles the contributor needs, and select **Accept and assign**. For this walkthrough, assign `EDITOR` to one account and `REVIEWER` to another. Assign `GROUP_ADMIN` to someone who will manage future requests.

Continue with [Publish a dataset](./publish-a-dataset.md). See [Roles and access](./roles-and-access.md) for role descriptions.
