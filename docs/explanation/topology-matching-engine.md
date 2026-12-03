# Topology Matching Engine

The topology matching engine puts assets into **environments**, **services** and **pods**. It uses only the hostname of
each asset.

The agent does not report the topology, and the server does not store it with the asset. The server calculates the
topology each time that a page uses it. As a result, a configuration change applies to all assets immediately.

To configure the topology, see [How to Configure Topology Templates](../how-to/configure-topology-templates.md).

## Two Questions

The engine answers two questions about each hostname. The answers are independent.

| Question                                          | Source of the answer   |
| ------------------------------------------------- | ---------------------- |
| Is the asset in the topology, and in which pod?   | The hostname templates |
| Which environment and which service does it have? | The match values       |

As a result, a template describes only the structure of a hostname. One template can apply to all services that use the
same name structure.

## Templates: Structure and Pod

A template is a sequence of tags. The server compiles it into a PostgreSQL regular expression. This expression must
match the full hostname.

| Tag            | Matches                                                         |
| -------------- | --------------------------------------------------------------- |
| `:env`, `:svc` | One of the configured match values. If there is none, any text. |
| `:seq`         | A full number.                                                  |
| `:any`         | Any text, or no text.                                           |

The engine tries the templates in their display order. It uses the first template that matches:

- The number that `:seq` captured is the pod.
- If the template has no `:seq`, the asset is in the "Default" pod.
- If no template matches, the asset is **out of topology**.

`:seq` always captures a full number. As a result, the engine does not confuse pod `18` with pod `8`. If `:any` is
immediately before `:seq`, then `:seq` captures the last number in the hostname. For example, `web2-prod-07` is in pod
`07`.

The server stores the compiled expressions with the templates. It compiles them again when you change an environment or
a service, and each time that it starts.

## Match Values: Environment and Service

Each environment and each service has a match value, such as `prod`. An asset belongs to an environment or a service if
its hostname contains the match value. The position and the letter case are not important.

If the hostname contains more than one match value, the engine uses the longest one. For example, a hostname with
`api-gateway` belongs to the service `api-gateway`, and not to the service `api`.

A match value can have alternatives, with the character `|` between them. With the match value `prd|prod`, `web-prd-01`
and `web-prod-01` are in the same environment.
