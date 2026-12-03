# How to Configure Topology Templates

Topology sorts your assets into environments, services and pods based on their
hostnames. This guide sets it up. For how the matching works, see
[Topology Matching Engine](../explanation/topology-matching-engine.md).

Everything is configured by an administrator in the **Topology** section of the
**Admin Panel** (`/admin`).

## Step 1: Add the Environments

1. Under **Environment Names**, click **Add**.
2. In **Match Value**, enter the text that identifies the environment in your
   hostnames, such as `prod`.
3. In **Display Name**, enter the name to show, such as `Production`.

## Step 2: Add the Services

1. Under **Service Names**, click **Add**.
2. Fill in **Match Value** (such as `api-gateway`) and **Display Name**.
3. Select the **Environments** where the service exists. It is listed on the
   Topology page only for those.
4. Check **Group assets by pods** to separate the service's assets by the number
   in their hostnames.

To accept several spellings, separate them with a pipe. The match value
`auth-api|payment-api|inventory-api` puts all three in one service.

## Step 3: Add a Hostname Template

1. Under **Hostname Templates**, click **Add**.
2. Drag the placeholders into the order in which they appear in your hostnames:
   - `:env`: the environment.
   - `:svc`: the service.
   - `:seq`: the pod number.
   - `:any`: text to ignore, such as separators, region codes or a domain.
3. Check the preview, which lists hostnames that match.
4. Set the **Display Order**. Templates with lower numbers are tried first, and
   the first match wins: use low numbers for specific templates and high numbers
   for generic ones.
5. Click **Save Template**.

> [!IMPORTANT]
> The template must cover the whole hostname, separators included. Put `:any`
> wherever there is a hyphen or a period between two placeholders.

## Examples

| Hostname                 | Template                       | Pod  |
| ------------------------ | ------------------------------ | ---- |
| `prod-web-01`            | `:env:any:svc:any:seq`         | `01` |
| `payment-api-prod-02`    | `:svc:any:env:any:seq`         | `02` |
| `us-east-db-staging-05`  | `:any:svc:any:env:any:seq`     | `05` |
| `web-01.example.com`     | `:any:seq:any`                 | `01` |

## Verify

Open the **Topology** page and select an environment and a service. Assets that
no template matches are listed as **Out of Topology**.

You can also filter the **Assets** page by `env:`, `svc:` and `pod:`. See
[Search and Filter Assets](search-and-filter-assets.md).
