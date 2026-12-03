# How to Search and Filter Assets

This guide explains how to use the search and filtering capabilities in the Txlog Server dashboard to quickly locate
specific assets and identify stale or inactive systems.

## 🛠️ How-to: Finding Specific Assets

### Basic Search

1. Navigate to the **Assets** page from the main dashboard.
2. In the search bar at the top, type part of the **hostname**, or the whole **Machine ID**, of the asset you're looking
   for. Use `*` for text you don't know, as in `web*prod`.
3. Press **Enter** or click the search icon.

### Using Quick Filters

You can use the toggle icons next to the search bar for immediate filtering:

- **Needs restart**: Shows only assets that must be restarted after updates. They also have a pulsing dot on their OS
  icon.
- **Inactive**: Shows only assets that haven't sent data in the last 15 days.

Both can be combined with a search, and they are part of the page address (`/assets?restart=true&inactive=true`), so you
can bookmark them.

---

## 📖 Reference: Search Keywords

Keywords in the search bar filter by [topology](configure-topology-templates.md):

| Keyword | Description                                                           | Example           |
| :------ | :-------------------------------------------------------------------- | :---------------- |
| `env:`  | Assets of an environment, by its display name or match value.         | `env:production`  |
| `svc:`  | Assets of a service, by its display name or match value.              | `svc:api-gateway` |
| `pod:`  | Assets of a pod.                                                      | `pod:01`          |

A keyword's value ends at the first space. For a display name with spaces, use the match value instead.

> [!TIP] You can combine text with keywords. For example, searching `web env:production` finds the assets of the
> production environment with `web` in their hostname.
