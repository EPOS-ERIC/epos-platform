---
title: Backoffice troubleshooting
---

Use these checks if you get stuck in the [publishing walkthrough](./publish-a-dataset.md) or while adding your own service.

## I can't create a resource, submit, or publish

Open **My memberships** and check that your membership is **ACTIVE** for the resource's group. Check your roles and permissions, then check the version's status. An editor submits a draft; a reviewer publishes a submitted version. A read-only version will not show the same actions as an editable draft. See [Request access to a group](./join-a-group.md) and [role descriptions](./roles-and-access.md#which-role-do-i-need). In the walkthrough, see [create the dataset](./publish-a-dataset.md#2-create-the-dataset-record) or [submit and publish it](./publish-a-dataset.md#review-and-publish).

## I can't find a draft or submitted version

- **Backoffice:** Open the group and check **Filters -> Versioning status**. Include **DRAFT** or **SUBMITTED**, as appropriate; **PUBLISHED** alone hides them.
- **Platform:** Save the draft first. Sign in with an account that can access its group, activate **Metadata Preview**, and include **Draft** or **Submitted** in the status menu. Open the correct catalogue group.

See the walkthrough steps for [finding the group and its resources](./publish-a-dataset.md#1-open-your-groups-resource-list) and [previewing a draft](./publish-a-dataset.md#6-preview-the-draft-on-the-platform).

## Saving says "Default must be an allowed value."

Check the parameter's **Default values** and **Allowed values**. They must match exactly, including capital letters. For the example's `format_type`, add `GeoJSON` to **Allowed values** before saving with `GeoJSON` as the default. See [format parameter setup](./publish-a-dataset.md#format_type) and [parameter validation settings](./distribution-fields.md#validate-values).

## The service returns no map results

Start at [HTTP service setup](./publish-a-dataset.md#4-add-a-web-service-distribution) and [query parameter setup](./publish-a-dataset.md#add-query-parameters), then select **Set to defaults** in the distribution's advanced filters. Verify the following:

- **Visible on** includes **MAP**, and the service returns features with geometry for the requested format. Open **TABLE** to check whether records arrived even when no points are visible.
- The service accepts the generated parameter names, order, and dates. For the Iceland example, a default bounding box of `63,-25,68.5,-10` uses latitude before longitude. This need not match your own service.
- The coordinates and dates overlap the service's data. Widen the filters or test the endpoint directly with a known working request. Then apply the same values on the Platform.
- Compare the download dialog's **Copy URL** result with the known working request, as described in [Preview the draft](./publish-a-dataset.md#6-preview-the-draft-on-the-platform). Check any error notification for response details.
- If a direct request works but the Platform reports a connection error, ask the deployment operator to check reachability and access from the deployment. If data arrives but cannot be displayed, check its structure and the [supported view guidance](./distribution-fields.md#visible-on) or ask about a converter.

## I can see the resource signed in, but not signed out

Confirm that the reviewer published it and the version is **PUBLISHED**. **Public** in the dataset's access metadata does not publish a draft. Follow [the publication steps](./publish-a-dataset.md#review-and-publish). In a signed-out browser, open the correct concept and group, clear search filters, and check that the distribution is discoverable and its endpoint works without your session.
