# Topology Matching Engine

The topology matching engine sorts assets into **environments**, **services**
and **pods** by looking only at their hostnames. The agent reports nothing about
topology, and nothing about it is stored on the asset: the server works it out
each time a page needs it, so a configuration change applies to the whole fleet
at once.

To set it up, see
[How to Configure Topology Templates](../how-to/configure-topology-templates.md).

## Two Separate Questions

The engine asks two questions about each hostname, and answers them
independently.

| Question                       | Answered by                          |
| ------------------------------ | ------------------------------------ |
| Is it in the topology? Which pod? | The hostname templates            |
| Which environment? Which service? | The match values                  |

Keeping them apart means that a template only has to describe the shape of a
hostname. One template can cover every service that follows the same naming
convention.

## Templates: Shape and Pod

A template is a sequence of tags. The server compiles it into a PostgreSQL
regular expression that must match the whole hostname:

| Tag            | Matches                                                                   |
| -------------- | ------------------------------------------------------------------------- |
| `:env`, `:svc` | One of the configured match values, or any text when none of them is there |
| `:seq`         | A whole number                                                            |
| `:any`         | Anything, including nothing                                               |

The templates are tried in display order, and the first one that matches wins.
The number its `:seq` tag captured is the pod. A template without `:seq` puts
its assets in the "Default" pod. An asset that no template matches is **out of
topology**.

`:seq` always takes a whole number, so pod `18` is never mistaken for pod `8`.
When `:any` comes right before it, `:seq` takes the last number in the hostname:
`web2-prod-07` is pod `07`.

The compiled expressions are stored with the templates. The server compiles them
again when environments or services change, and when it starts, so an upgrade
that changes the compiler needs no manual step.

## Match Values: Environment and Service

Each environment and each service has a match value, such as `prod`. An asset
belongs to the one whose match value appears in its hostname, in any position
and in upper or lower case.

When several appear, the longest wins. A hostname with `api-gateway` therefore
belongs to that service and not to `api`.

A match value can hold alternatives separated by `|`. With `prd|prod`, both
`web-prd-01` and `web-prod-01` are in the same environment.
