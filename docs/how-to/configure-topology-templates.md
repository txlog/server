# How to Configure Topology Templates

Topology puts your assets into environments, services and pods. It uses the hostname of each asset. To learn how this
operates, see [Topology Matching Engine](../explanation/topology-matching-engine.md).

Only an administrator can configure the topology. Open the **Topology** section of the **Admin Panel** (`/admin`).

## Step 1: Add the Environments

1. Under **Environment Names**, click **Add**.
2. In **Match Value**, enter the text that identifies the environment in your hostnames (for example, `prod`).
3. In **Display Name**, enter the name that the dashboard shows (for example, `Production`).
4. Save the environment.

## Step 2: Add the Services

1. Under **Service Names**, click **Add**.
2. Enter the **Match Value** (for example, `api-gateway`) and the **Display Name**.
3. Select the **Environments** of the service. The Topology page shows the service only in these environments.
4. To group the assets by the number in their hostnames, select **Group assets by pods**.
5. Save the service.

A match value can have alternatives. Put the character `|` between them. For example,
`auth-api|payment-api|inventory-api` puts the three names in one service.

## Step 3: Add a Hostname Template

1. Under **Hostname Templates**, click **Add**.
2. Drag the placeholders into the same order as in your hostnames:
   - `:env`: the environment.
   - `:svc`: the service.
   - `:seq`: the pod number.
   - `:any`: text that the engine ignores, such as separators, region codes or a domain.
3. Look at the preview. It shows hostnames that match the template.
4. Set the **Display Order**. The engine tries the lowest number first and uses the first template that matches.
5. Click **Save Template**.

Use low numbers for specific templates and high numbers for general templates.

> [!IMPORTANT]
> The template must match the full hostname, with its separators. If there is a hyphen or a period between two
> placeholders, put `:any` there.

## Examples

| Hostname                | Template                   | Pod  |
| ----------------------- | -------------------------- | ---- |
| `prod-web-01`           | `:env:any:svc:any:seq`     | `01` |
| `payment-api-prod-02`   | `:svc:any:env:any:seq`     | `02` |
| `us-east-db-staging-05` | `:any:svc:any:env:any:seq` | `05` |
| `web-01.example.com`    | `:any:seq:any`             | `01` |

## Step 4: Examine the Result

Open the **Topology** page. Select an environment and a service. If no template matches an asset, the page shows the
asset under **Out of Topology**.

You can also filter the **Assets** page with `env:`, `svc:` and `pod:`. See
[Search and Filter Assets](search-and-filter-assets.md).
