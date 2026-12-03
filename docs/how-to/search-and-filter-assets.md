# How to Search and Filter Assets

This guide shows how to find assets on the **Assets** page of the dashboard.

## Search for an Asset

1. Open the **Assets** page.
2. In the search bar, enter a part of the **hostname**, or the full **Machine ID**.
3. Press **Enter** or click the search icon.

The character `*` replaces any text. For example, `web*prod` finds `web-01-prod`.

## Use the Filter Buttons

There are two buttons adjacent to the search bar:

- **Restart**: Shows only the assets that you must restart. These assets also have a dot on the OS icon.
- **Inactive**: Shows only the assets that did not send data in the last 15 days.

You can use the two buttons together, and with a search. The filters are part of the page address
(`/assets?restart=true&inactive=true`), so you can save them as a bookmark.

## Search Keywords

These keywords filter the assets by [topology](configure-topology-templates.md):

| Keyword | Result                                                                 | Example           |
| :------ | :--------------------------------------------------------------------- | :---------------- |
| `env:`  | The assets of an environment. Use its display name or its match value. | `env:production`  |
| `svc:`  | The assets of a service. Use its display name or its match value.      | `svc:api-gateway` |
| `pod:`  | The assets of a pod.                                                   | `pod:01`          |

The value of a keyword ends at the first space. If a display name contains a space, use the match value.

> [!TIP]
> You can use text and keywords together. For example, `web env:production` finds the assets of the production
> environment that have `web` in their hostname.
