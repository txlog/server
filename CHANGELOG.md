# Changelog

<!-- markdownlint-disable MD024 -->

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project uses [Calendar Versioning](https://calver.org) with the format
`YY.0M.PATCH`: the year, the month with two digits, and a patch number that
starts at 0 each month. Versions before 26.12.0 use [Semantic
Versioning](https://semver.org/spec/v2.0.0.html).

<!--

`Added` for new features.
`Changed` for changes in existing functionality.
`Deprecated` for soon-to-be removed features.
`Removed` for now removed features.
`Fixed` for any bug fixes.
`Security` in case of vulnerabilities.
-->

## [26.12.0] - 2026-12-29

### Changed

- **Versioning**: the server uses Calendar Versioning (`YY.0M.PATCH`) instead of
  Semantic Versioning. The version number no longer shows if a release has
  incompatible changes. Read this changelog before you upgrade.
- **Dashboard**: the lines of small text, which includes the tables, are higher.
  This change comes from `@cloudflare/kumo` 2.22.0.
- **Build**: Go changed from 1.27.4 to 1.27.5. The CI workflows use Node.js 24,
  Cosign 2.6.6 and the latest major versions of the GitHub Actions.
- **Dependencies**: `gin` changed from 1.12.0 to 1.13.0, `go-oidc/v3` from 3.21.0
  to 3.22.0 and `@cloudflare/kumo` from 2.18.1 to 2.22.0. The indirect Go modules
  also changed, which includes `golang.org/x/crypto` 0.62.0 and
  `golang.org/x/net` 0.65.0.

### Security

- **Authentication**: the user lookup accepts only the columns `id`, `sub` and
  `email`. The server never used a column name from a request, so earlier
  versions are not vulnerable.

## [1.40.0] - 2026-12-03

### Fixed

- **Assets**: a transaction sent by the agent no longer clears the operating
  system, agent version and restart state that the last execution reported, so
  the asset pages, `/v1/machines` filters and CVE exposure keep showing them.
- **Asset page**: an unknown machine ID answers 404 instead of an error page,
  and an asset whose executions were removed by retention opens again.
- **Analytics**: the anomaly report lists packages changed more than three
  times in a day again; the query result was read incorrectly and silently
  dropped.
- **Statistics**: installed and upgraded package counts join items to their
  own machine's transaction, so machines sharing a transaction ID are no longer
  counted twice.
- **Topology**: environment and service filters on `/assets` match every
  `|`-separated value of a mapping, and `/topology` lists assets that match no
  pattern as out of topology.
- **Monthly report**: lists the builds installed or upgraded to during the
  month; it listed the builds that upgrades replaced. The operating system of
  each build comes from the asset instead of the last execution, so it no
  longer turns into "Unknown OS" after execution retention.
- **Asset page**: the delete button works again (it called a route that does
  not exist), and the transaction list shows how many vulnerabilities each
  transaction introduced, which was always 0.
- **Anomalies**: a downgrade anomaly reports the version it came from in
  `from_version`, which was always empty.
- **Vulnerabilities**: an error answer from the OSV batch API fails the
  update instead of reading as "no vulnerabilities".
- **Authentication**: a database error while reading the session answers
  500 instead of signing the user out.
- **Errors**: every list the dashboard and the API read from the database
  now fails instead of coming back incomplete when the read is interrupted.
- **Security**: hostnames, package names, advisories and error messages that
  dashboard pages load from the API are escaped before they are shown, so a
  value reported by an agent can no longer inject HTML or scripts.
- **Pagination**: the page links of `/assets` and `/packages` keep the search
  and filters of the current page.
- **Packages**: `GET /v1/packages/{name}/{version}/{release}/assets` lists the
  active assets whose latest event for that build installed it, by their
  current hostname. It missed machines that downgraded to the build, that keep
  it beside a newer one (as the kernel does) or whose last item for the
  package was a reason change. A package page no longer fails when a
  transaction has no end time.
- **Vulnerabilities**: an advisory the OSV batch API returns without details
  no longer overwrites the stored one, and a failed batch is logged instead of
  ending the update in silence.
- **Transactions**: a transaction with more than 6,500 items is stored in
  batches instead of exceeding the PostgreSQL parameter limit.
- **Executions**: a non-numeric execution ID answers 404.
- **Version check**: fetching the latest server version gives up after 10
  seconds and ignores error answers.
- **Migrations**: running migrations no longer closes the server's database
  pool, and a migration that failed runs again instead of being marked as
  applied with its changes missing.
- **Assets**: an old transaction sent by the agent no longer moves an asset's
  last seen time back, which made active machines look inactive (and eligible
  for the inactive-asset cleanup).
- **Dashboard**: the OS and agent version lists open the assets of versions
  that contain `+` or `&`, and the "Undefined OS" / "undefined version" rows
  open the assets that never reported one. `/v1/machines` selects those with an
  empty `os` or `agent_version` parameter.
- **Vulnerabilities**: an advisory without a score is rated from whole words
  in its text, so "overflow" or "allow" no longer rate it LOW and "highly" no
  longer rates it HIGH.
- **Package progression**: the weekly chart counts upgrades by the same
  action as the statistics and the most updated packages.
- **Security**: an OIDC sign-in takes over an existing account with the same
  email (such as one created by LDAP) only when the provider verified that
  email. Users are recognized by their OIDC subject first.
- **Executions**: `GET /v1/executions` returns the `needs_restarting` and
  `restarting_reason` each execution reported, which were stored but never
  read.
- **Vulnerabilities**: the advisories shown for a transaction use the
  operating system of the asset that recorded it, instead of every asset the
  machine ever had.
- **Dashboard**: the most updated packages count the transactions of active
  machines by machine ID, so a renamed machine is still counted.
- **Topology**: an invalid display order for a template answers 400 instead
  of being saved as 0.
- **Scheduler**: the server starts without `CRON_RETENTION_EXPRESSION` and
  `CRON_STATS_EXPRESSION`, using the documented defaults. It panicked when
  either was missing, as in the Kubernetes guide's manifest. The admin page
  shows the values in effect.
- **Documentation**: the guides and references match the current server again,
  including the API endpoints, the database schema, topology, LDAP log messages
  and vulnerability counts.

### Changed

- **Authentication**: when neither OIDC nor LDAP is configured, the session,
  admin and API key middlewares are no longer installed at all. OIDC sign-in
  no longer asks for offline access, since the server never used the refresh
  token.
- **Database**: a migration drops the unused dashboard materialized views and
  the unused `tag_positions`, `env_group_index` and `svc_group_index` columns
  of `topology_patterns`. A second one drops the scoreboard columns
  nothing read (severity breakdown, `is_security_patch`, `max_severity_fixed`,
  `vulnerable_packages_updated`) and the advisory `details`, `modified_at`
  and `published_at` columns.
- **API**: `/v1/machines`, `/v1/machines/ids` and
  `/v1/assets/requiring-restart` answer with the same asset list, which now
  includes `begin_time` (when the asset was first seen) everywhere, and are
  documented as `models.AssetInfo` in the Swagger spec.
- **Actions**: the lowercase action names `installed`, `upgrade` and `removed`,
  which neither dnf nor the agent ever sends, are no longer matched.
- **Internals**: OSV ecosystem matching, DNF action lists, asset upserts and
  the monthly report query each have a single definition shared by the
  dashboard, the API and the scheduler.

### Removed

- **Admin**: the "Skip TLS Verify" rows, which showed a setting the server
  never had, the "Force Clean State" button, which posted to a route that does
  not exist ("Force Clean & Run" does the same and works), and the unused
  `POST /admin/topology/environments/update` route.
- **API**: never-filled vulnerability fields of `models.Transaction` and the
  `arch`/`repo` fields of `models.Package` in the Swagger spec.

## [1.39.3] - 2026-11-16

### Changed

- **Build**: Go toolchain bumped from 1.27.3 to 1.27.4 in `go.mod`, the CI
  workflows and the README setup instructions.
- **Dependencies**: `golang.org/x/crypto` updated from 0.58.0 to 0.59.0 and
  `@cloudflare/kumo` from 2.18.0 to 2.18.1.

## [1.39.2] - 2026-11-10

### Fixed

- **Transactions**: `GET /v1/transactions/ids` no longer lists transactions
  stored with the epoch as end time. An agent records a transaction that way
  when dnf is still running it or interrupted it, and until now never sent it
  again, so its package changes stayed missing and could leave an asset
  reported with the wrong builds installed (for example, in the **CVE
  Exposure** card). Leaving these transactions out makes the agent send them
  again until dnf records their end. Agents released with this fix also parse
  the items of these transactions correctly. A transaction that dnf aborted
  never gets an end time, so it is sent again on every agent run.
- **Vulnerabilities**: the list of vulnerabilities fixed or introduced by a
  transaction counts only install and removal actions. Items such as
  `Reason Change`, which only mark an installed build, are no longer counted
  as introduced.

## [1.39.1] - 2026-11-10

### Changed

- **Dependencies**: direct Go modules `golang.org/x/oauth2` updated to 0.38.0
  and `golang.org/x/sync` to 0.25.0. Indirect modules refreshed as well:
  `go-jose/v4` 4.1.9, `golang.org/x/sys` 0.50.0, `golang.org/x/text` 0.44.0,
  `golang.org/x/mod` 0.43.0, `golang.org/x/arch` 0.33.0, `mongo-driver/v2`
  2.10.0 and `gin-contrib/sse` 1.2.1.
- **Frontend**: Tailwind CSS rebuilt with 4.3.5 (from 4.3.4) and
  `@cloudflare/kumo` updated to 2.18.0 (from 2.17.0).

## [1.39.0] - 2026-11-10

### Added

- **Vulnerabilities**: a CVE can be checked across the fleet. The new
  `GET /v1/vulnerabilities/{cve}/assets` endpoint lists the advisories that
  cover the CVE and every active asset with one status: `vulnerable` (with the
  affected builds still installed), `fixed` (with the date the last affected
  build was removed), `unknown` (operating system without OSV data) or
  `not_affected`. Each build is evaluated on its own, so installonly packages
  such as the kernel are handled correctly. The same data is shown in the new
  **CVE Exposure** card on **Analytics > Security & Mitigations**.
- **OSV**: the update job stores the `upstream` identifiers (usually CVEs) of
  each distribution advisory (`ALSA`, `RLSA`, `RHSA`) in a new
  `vulnerabilities.upstream` column, which is what makes the lookup by CVE
  possible. A new index on `package_vulnerabilities (vulnerability_id)` speeds
  up the lookup. Run the OSV update once after upgrading; until then every CVE
  lookup reports that no advisory covers it.

### Fixed

- **Database**: the server now waits up to 30 seconds for PostgreSQL to accept
  connections before running migrations. Previously, when the database was
  still starting, the migrations were skipped and the server kept running on an
  outdated schema.

## [1.38.2] - 2026-11-06

### Changed

- **Build**: Go toolchain bumped from 1.27.2 to 1.27.3 in `go.mod`, the CI
  workflows and the README setup instructions.
- **Dependencies**: `github.com/go-jose/go-jose/v4` (used by the OIDC token
  verification in `go-oidc`) updated from 4.1.5 to 4.1.8, together with
  indirect Go modules: `golang.org/x/net` 0.62.0, `quic-go` 0.65.0,
  `gin-contrib/sse` 1.2.0, `go-playground/validator` 10.30.6, `bytedance/sonic`
  1.15.5 and others.
- **Frontend**: Tailwind CSS rebuilt with 4.3.4 (from 4.3.3); npm dev
  dependencies refreshed in `package-lock.json`.

### Security

- **Frontend**: `source-map-js` bumped to 1.2.2, fixing GHSA-68fv-2mgg-jv7q
  (CVE-2026-93749). It is a transitive dev dependency of `@tailwindcss/cli`,
  used only at CSS build time and never shipped in the server binary.

## [1.38.1] - 2026-10-15

### Changed

- **Build**: Go toolchain moved from 1.26.6 to 1.27.2 in `go.mod`, the CI
  workflows and the README setup instructions. `golangci-lint` in CI bumped
  from v2.13.2 to v2.14.0.
- **Dependencies**: direct Go modules updated: `go-oidc/v3` 3.21.0,
  `golang.org/x/oauth2` 0.37.0, `go-ldap/ldap/v3` 3.4.15, `golang-migrate`
  4.20.1, `swaggo/swag/v2` 2.0.0-rc6 and `golang.org/x/sync` 0.24.0. Indirect
  modules were refreshed as well (`golang.org/x/crypto` 0.58.0,
  `golang.org/x/net` 0.61.0, `go-jose/v4` 4.1.5, among others), and the
  Docker, OpenTelemetry and testify modules dropped out of `go.mod`.

## [1.38.0] - 2026-09-02

### Added

- **Transactions**: `POST /v1/transactions` accepts a `replace` query parameter.
  Without it the endpoint behaves as before, ignoring a transaction the server
  already holds for that `machine_id`. With `replace=true` the stored
  transaction is updated and its item list is deleted and rewritten from the
  payload, inside the same database transaction as the insert.

  This exists because a host cannot otherwise be repaired in place. When an
  agent upgrade changes how DNF output is parsed, the transaction IDs on the
  server still match the local history, so the agent's diff finds nothing to
  send, while the stored package data no longer matches what the agent would
  send today. The only remedy was `DELETE /admin/assets/:machine_id`, which also
  discards the host's execution history and asset row. Txlog Agent 1.21.0 sends
  `replace=true` when run as `txlog build --force`.

### Fixed

- **Assets**: the **Delete all** button on an asset page did nothing. The
  confirmation dialog's spinner is rendered by a shared icon template that only
  takes a CSS class, so it never carried the `id` the click handler looked for.
  The resulting `null` threw before the `DELETE` request was ever sent, leaving
  the dialog open with no visible error.

## [1.37.0] - 2026-08-31

### Added

- **Dark mode**: a theme toggle in the header. The choice is kept in
  `localStorage` and falls back to `prefers-color-scheme`, and an inline script
  in `<head>` applies it before the first paint so a dark session never flashes
  light. `icon-moon` had been defined in `templates/icons.html` all along
  without a single caller; `icon-sun` joins it.

### Removed

- **Scheduler**: the `cron_lock` table, dropped by migration
  `20260831210000_drop_cron_lock`. Scheduled jobs now coordinate through
  PostgreSQL advisory locks (`pg_try_advisory_lock`), taken on a connection
  pinned for the duration of the job.

  This removes a whole failure mode rather than a few lines. A row-based lock
  outlives the process that took it, so an instance killed mid-job left the row
  behind and every later run of that job logged "another instance is running"
  and skipped — until a reaper deleted locks older than twelve hours. That
  reaper was itself a hazard: a job legitimately running past twelve hours
  would have its own lock deleted and a second instance would start. An
  advisory lock belongs to a session, so PostgreSQL releases it when the
  backend goes away, and there is nothing to reap.

  The four jobs each carried their own copy of the acquire/defer/release
  dance; they now pass a closure to `withLock`. "Another instance is running
  this job" moves from INFO to DEBUG, because the materialized-view refresh
  runs every five minutes and would otherwise fill the log on any multi-replica
  deployment.

  The admin panel's "OSV update running" indicator reads `pg_locks` through
  `scheduler.IsJobRunning`, which has no side effect on the lock it reports on.
  `PostAdminResetOSV` no longer deletes a lock row: there is no stuck lock to
  clear.
- **Logging**: the `logger` package. Its `Error`, `Info`, `Debug` and `Warn`
  were four wrappers forwarding to `log/slog`, which has had package-level
  functions of the same names since Go 1.21. The 240 call sites use `slog`
  directly, and `InitLogger` — the only part with any logic, reading
  `LOG_LEVEL` — becomes a nine-line `initLogger` in `main.go`, its only caller,
  which now installs the handler with `slog.SetDefault`.

  Output is unchanged for the server: text format, stdout, level from
  `LOG_LEVEL`. A test binary, which never called `InitLogger`, previously got a
  stdout handler from the package's own default and now gets `slog`'s, which
  writes to stderr.
- **Documentation**: `docs/schema-compare.md` and `docs/txlog_expected.json`.
  The document was a 1,013-line design proposal for embedding a schema snapshot
  in the binary and validating the live database against it at runtime — a
  feature that was never built. No Go code reads the JSON, and `docs/README.md`
  never linked to either. The `komparo` Makefile target, whose only job was
  regenerating that JSON, is gone too; its help text was a copy of the `doc`
  target's and described swagger generation. The
  `komparo-snapshot.yml` workflow still runs and still uploads its snapshot as
  a CI artifact.
- **Documentation**: nine LDAP documents become five, and `ldap-discovery.sh`
  moves from `docs/` — where it belonged to no Diátaxis category — to
  `scripts/`. There were three documents per category for one subject, several
  filed under the wrong one, and links to four files that do not exist. See
  Changed below for what replaced them; 3,071 lines become 614.
- **Build**: `scripts/embed_uikit_css.py`, which pasted the whole 88 KB of
  `static/css/style.css` into `docs/UI-KIT.html` on every `make css` and
  committed the result. The page now links the stylesheet, as a page in the
  same repository can; it drops from 105 KB to 16 KB and stops changing
  wholesale on every build.
- **Dependencies**: `github.com/tavsec/gin-healthcheck`. It served a single
  route — `GET /health`, a database ping plus six "is this environment
  variable set" checks — and dragged the MongoDB, Redis, InfluxDB and RabbitMQ
  clients into the build for the checks the server never used. `/health` is
  now nine lines in `main.go`. The compiled package count drops from 536 to
  433, the module graph loses nine modules, and the binary loses 2.1 MB.

  **Breaking for anyone parsing the response body.** It was a JSON array of
  `{"name","pass"}` objects, one per check; it is now `{"status":"ok"}` or
  `{"status":"unhealthy"}`. The status codes are unchanged — 200 healthy, 503
  unhealthy — so Kubernetes liveness and readiness probes are unaffected. The
  reason for a failure is logged rather than returned, since the endpoint is
  unauthenticated and the error names the database host and port.

  The six environment-variable checks are gone with it: `PGSQL_HOST` and its
  siblings cannot be wrong while the ping succeeds.
- **Utilities**: `util.Db`, a package-level `*sql.DB` that nothing ever read
  or assigned, alongside `util.Check` and `util.CheckConfig`.
- **Dashboard**: the `/insights` route. It rendered `insights.html`, a template
  that does not exist in `templates/`, so every request to it returned 500.
  The route and its controller are gone; the path now answers 404 like any
  other unknown one.
- **Admin**: `PostAdminForceCleanMigration`, a handler that was never wired to
  a route. `PostAdminRunMigrations` already forces a dirty database clean
  before applying migrations, which is the path the admin panel actually uses.
- **Controllers**: `Get500`, referenced from nowhere. Handlers render
  `500.html` directly.
- **Database**: the blank import of `golang-migrate`'s `source/file` driver.
  Migrations are read from the embedded filesystem through `source/iofs`.
- **Documentation**: `docs/generate_schema.sh`, which concatenated the
  migrations into a `schema.sql` that nothing consumed and that was not even
  covered by `.gitignore`.
- **Build**: `vscode-langservers-extracted` from the npm dependencies. It is a
  bundle of editor language servers and takes no part in the CSS build. The
  `main` field, pointing at a `tailwind.config.js` that Tailwind v4 no longer
  uses, is gone as well.

### Changed

- **Documentation**: the LDAP documentation is one document per Diátaxis
  category. `explanation/ldap-authentication.md` explains the login flow and
  the service-account trade-off, replacing the deep dive, the implementation
  summary — which was a stale pull-request changelog, not documentation — and
  the service-account FAQ. `reference/ldap-configuration.md` merges the
  cheatsheet and the filter reference, which answered the same question.
  `reference/ldap-error-codes.md` keeps its code table and one diagnosis
  procedure instead of repeating the same ❌/✅ pair for every kind of DN.
  `how-to/configure-ldap.md` absorbs the anonymous-bind variant, and
  `how-to/discover-ldap-filters.md` is the procedure rather than an
  `ldapsearch` tutorial.
- **Templates**: the 46 icon glyphs that appeared more than once are defined
  once each in `templates/icons.html` and called as
  `{{ template "icon-trash" "w-4 h-4 text-kumo-danger" }}`. The close icon
  alone was pasted 16 times, the warning triangle 8. 151 of the 199 inline
  `<svg>` blocks are now calls; the 48 glyphs used exactly once stay where
  they are, and the 17 inside `<script>` blocks are untouched. The templates
  shrink from 383 KB to 332 KB, `admin.html` from 169 KB to 124 KB.

  The glyphs carry no `width`/`height` of their own — the size comes from the
  Tailwind class passed in, which is what already governed it wherever a class
  was present. The rendered HTML of `/`, `/assets`, `/admin`, `/license` and
  `/topology` is unchanged.
- **Statistics**: `CountExecutions`, `CountInstalledPackages` and
  `CountUpgradedPackages` were three copies of the same forty lines differing
  only in the query and the metric name. They now share a `countStat` helper
  and are three calls. As a side effect the percentage calculation and the
  upsert exist once, so they can no longer drift apart.
- **Templates**: `FormatInteger` and `FormatPercentage` shared a duplicated
  thousand-separator loop, now extracted as `groupThousands`. On a value with
  no decimal point — `NaN`, `+Inf` — `FormatPercentage` used to panic on an
  out-of-range index; it now returns the value unformatted.
- **Templates**: `Brand` lowercased its argument once per candidate
  distribution across six identical branches; it lowercases once and walks a
  table. The `hasPrefix` and `trimPrefix` template helpers now point at
  `strings.HasPrefix` and `strings.TrimPrefix` directly, so the two wrapper
  functions that only forwarded to them are gone.
- **Admin**: the OSV update trigger is called directly. The handlers went
  through a package-level `schedulerOSVTrigger` variable, injected from
  `main` by `SetSchedulerOSVTrigger`, to work around an import cycle between
  `controllers` and `scheduler` — a cycle that does not exist, since
  `scheduler` never imports `controllers`. The handlers now call
  `scheduler.UpdateVulnerabilitiesJob` themselves.
- **Analytics**: `GetAnalyticsAnomalies` and `GetAnalyticsSecurity` are plain
  handlers again. Both took a `*sql.DB` they never used and wrapped it in a
  closure; the pages fetch their data from `/v1/reports/*` in the browser.
- **Templates**: a `page-header` partial replaces the wrapper, container,
  heading and subtitle that opened ten pages identically. The copies had
  already drifted — four spaced the subtitle with `mt-0.5` and three with
  `mt-1` — and they settle on `mt-1`. Seven pages use it; `machine_id`,
  `package_name` and `topology` keep their own markup, since their headers
  carry action buttons alongside the title. A `dict` helper carries the two or
  three values, because a `{{ template }}` action takes a single argument.
- **Templates**: an `empty-state` partial replaces the eight copies of the
  "Start by running Txlog Agent" block — three on the dashboard, two on the
  asset page, one each on assets, packages and package progression. Those had
  split into two spacings (`py-12` with `mb-1`, `py-16` with `mb-2`) and two
  title sizes. The partial takes the headline and, where the list is
  searchable, the term to echo back, and adds an icon so a screen with nothing
  on it reads as empty rather than broken.
- **Dashboard**: `getStatistics` returns a `map[string]models.Statistic`
  instead of a slice. Each of the three cards used to scan that slice four
  times — value, colour class, percentage, arrow — sixteen passes over the same
  list to show three numbers. A card is now one lookup, and the
  percentage-and-arrow block is a `stat-trend` partial. `TestGetStatistics`
  ranges over the result and reads `stat.Name`, which works unchanged on a map.
- **Templates**: the remaining repeated glyphs join `templates/icons.html`,
  which gains `icon-shield`, `icon-star` and the three glyphs that were still
  inline in `header.html` itself. Ten inline blocks were byte-for-byte copies
  of an icon already defined, and two spinner styles ran side by side — the
  library's, and a 24-viewBox Tailwind one in four places. `package_name`'s
  stroke-drawn external-link arrow gives way to the library's, so one style
  holds across the app. Inline glyphs drop from 47 to 27; each of those 27 is
  used exactly once on one page, where a shared definition buys indirection
  rather than reuse.
- **Admin**: `templates/admin.html` was 1,940 lines and 120 KB, 38% of the
  project's HTML in one file. The seven sections of the content area move into
  `admin_server`, `admin_auth`, `admin_housekeeping`, `admin_users`,
  `admin_apikeys`, `admin_topology` and `admin_migrations`, included by
  filename the way `header.html` and `footer.html` already are. The markup is
  unchanged; the shell — navigation, the two page-level modals and the
  section-switching script — stays at 634 lines.
- **Templates**: `text-[10px]` appeared 34 times, with two strays at 11px, on
  badges, uppercase labels and the admin panel's mono blocks. It is an
  arbitrary value outside the type scale and below a comfortable reading size,
  and the same labels were already `text-xs` on the dashboard. All of them are
  now `text-xs`, so the smallest type in the interface is 12px.
- **Assets**: every page blocked on three third-party resources — Inter
  requested as the whole `wght@100..900` variable axis, plus the ApexCharts
  stylesheet and script on all eighteen templates although only two draw a
  chart. Inter now asks for the four weights the markup uses (400, 500, 600,
  700), and ApexCharts moves into a partial included only by package
  progression and security analytics.

### Fixed

- **Documentation**: `LDAP_SKIP_TLS_VERIFY` was documented in `README.md` and
  in the LDAP cheatsheet, and does not exist. `auth/ldap.go` never reads it;
  TLS certificates are always verified. Anyone who set it to `true` expecting a
  self-signed certificate to be accepted got a connection failure and no
  explanation.
- **Documentation**: `LDAP_GROUP_FILTER` was missing from the environment
  variable reference, despite being the setting most often responsible for
  "not a member of any authorized group".
- **Documentation**: `docs/how-to/run-tests.md` linked to `../TESTING.md`,
  which does not exist; it now points at the testing strategy document.
- **Dark mode**: the token override block listed `[data-mode="dark"]`
  alongside `:root` and `[data-mode="light"]`, so switching to dark reapplied
  the light values with `!important` and nothing changed. Splitting dark out
  was not enough on its own: the selector still led with `:root`, which matches
  `<html>` in both modes, and its `!important` values kept winning — only the
  few controls using `bg-kumo-base`, a token the block never overrode,
  actually changed colour. The light values now key off `[data-mode="light"]`
  alone, which is safe because the attribute is always present. Kumo ships a
  complete dark palette; only the brand hue is overridden, lifted to `#8ba4fc`
  so it stays legible against a dark canvas, along with
  `--text-color-kumo-muted`, the one surface token Kumo's dark block leaves
  unset.
- **Navigation**: all eight links carried the same classes on every page, so
  nothing told the reader — or a screen reader — where they were. A `navAttrs`
  helper derives the class list and `aria-current` from the request path, which
  `header.html` already reaches through `.Context.Request.URL.Path`. It matches
  the subtree as well as the exact path, so `/analytics/security` highlights
  Analytics and `/assets/<machine-id>` highlights Assets.
- **Accessibility**: the whole project carried 19 `aria-*` attributes across
  5,103 lines of template. The three header menus were plain buttons toggling a
  hidden `div`, with nothing conveying that they open anything or whether they
  were open; they now carry `aria-haspopup`, `aria-controls` and an
  `aria-expanded` kept in sync, and Escape closes them. The twenty modals are
  marked `role="dialog" aria-modal="true"`, `openModal` labels each from its
  own heading, moves focus into the panel and restores it on close, and Tab
  cycles inside the open dialog instead of walking into the page behind the
  overlay.
- **Header**: the mobile menu had drifted from the desktop bar, listing Assets,
  Topology, Packages where the desktop lists Assets, Packages, Topology. The
  "New version" badge was written out twice, once inside each arm of the
  signed-in check, though it does not depend on the user at all; it moves above
  the check and the two mutually exclusive arms collapse into one `if`/`else`.
- **Charts**: the two ApexCharts pages carried their own hex — `#D9556A` and
  `#6AA2FB` on package progression, `#0ea5e9`, `#ef4444` and `#10b981` plus
  `#64748b` axes and an `#e2e8f0` grid on security analytics. None of it came
  from the design system, and none of it would have followed the dark palette.
  A `chartTheme` helper reads the tokens off the document, so both charts and
  the two legend swatches resolve to the same palette as the rest of the page;
  the hues are unchanged in light mode. The ApexCharts stylesheet also had no
  `integrity` attribute though the script beside it did, and security analytics
  pulled a second, unpinned copy of ApexCharts of its own.

## [1.36.0] - 2026-08-30

### Fixed

- **Scheduler**: the retention cleanup never deleted anything. `INTERVAL $1
  day` is a syntax error in PostgreSQL — an interval literal cannot take a
  placeholder — and the statement discarded its error, so every run failed
  silently and executions accumulated no matter what `CRON_RETENTION_DAYS`
  was set to.
- **Assets**: `/assets/{machine_id}` returned 500 whenever one of the asset's
  executions had a NULL `details`. That column is nullable and the handler
  read it into a plain string. The four queries reading `details`,
  `transactions_processed` and `transactions_sent` now coalesce them.
- **API**: `POST /v1/executions` returned 500 and dropped the execution when
  the agent omitted `executed_at`. The column is NOT NULL; an omitted
  timestamp now means "now".
- **API**: `GET /v1/transactions/ids` answered 400 for a request carrying
  neither query parameters nor a body. No parameters is an empty result.
- **Server**: a failure to bind the listening port no longer exits silently
  with status 0. `r.Run()` now logs the error and exits non-zero, and a
  failure to register the `/health` endpoint is logged instead of discarded.
- **Scheduler**: a failed lock release is now logged. `releaseLock` deletes
  the `cron_lock` row, and when the delete failed silently the row stayed
  behind, making the next runs of the statistics, retention, materialized
  view and OSV jobs log "Another instance is running this job" and skip,
  until `acquireLock` reaped the stale lock twelve hours later.
- **Assets**: `DnfUser` no longer panics on a `dnf` user string where `>`
  precedes `<`, such as `a>b<c`. The two indexes were taken independently,
  producing an inverted slice range.
- **Migrations**: added the missing `202603020002_add_ecosystem.down.sql`, the
  only migration without a down counterpart. It drops the `ecosystem` column
  and restores the primary key from `202603020001`, truncating the table as
  the up migration does — without `ecosystem` the remaining columns are no
  longer unique, which is why the column was added to the key. The data is
  repopulated by the OSV job.
- **Documentation**: the "Run Database Migrations" how-to said the server does
  **not** apply migrations on startup and that they had to be triggered by
  hand. `ConnectDatabase()` has always run them before serving traffic, so
  deploying a new image is enough. `tests/README.md` likewise still told the
  reader to migrate the test database manually.

### Changed

- **Codebase**: adopted the modern Go idioms available in the go 1.26
  toolchain: `errors.Is` for `sql.ErrNoRows`, `any`, builtin `min`/`max`,
  `for i := range n`, `slices`/`maps` iterator helpers, `strings.Cut`,
  `strings.SplitSeq`, `cmp.Or`, `wg.Go` and `t.Context()` in tests. No
  behavior change beyond the `DnfUser` fix above.
- **Auth**: LDAP connections use `ldap.DialURL` instead of the deprecated
  `ldap.Dial` and `ldap.DialTLS`. `LDAP_HOST`, `LDAP_PORT` and
  `LDAP_USE_TLS` keep their current meaning and default ports.
- **Codebase**: added a `.golangci.yml` and cleared every finding it
  reports. The config disables `max-issues-per-linter` and
  `max-same-issues`, whose defaults truncate the report, and excludes
  non-actionable cleanup calls from `errcheck`.
- **Codebase**: the test suite runs against PostgreSQL again. It applies the
  migrations itself from a `TestMain` in each package with database-backed
  tests, and its fixtures were realigned with the current schema; they had
  drifted unnoticed because the tests skip themselves when no database is
  reachable. `make test` runs the suite against a throwaway PostgreSQL
  container managed with Podman, and a new Check workflow runs gofmt, vet,
  golangci-lint and the tests, with a PostgreSQL service, on every push and
  pull request. Both set `TXLOG_TEST_REQUIRE_DB`, which turns an unreachable
  database into a failure instead of a skip, so a database that fails to
  start cannot leave the run green with nothing exercised.
- **Migrations**: new migration filenames must now use the full 14-digit
  `YYYYMMDDHHMMSS` prefix. golang-migrate reads the prefix as an integer
  version rather than as text, so `20260901` is 20,260,901 while
  `20260309201502` is 20,260,309,201,502: a migration added today with a
  shorter prefix would sort *before* every 14-digit one already applied and be
  skipped in silence. Existing files mix 8-, 12- and 14-digit prefixes, and
  their ranges do not overlap, so the current order is correct. `CLAUDE.md`
  and the "Run Database Migrations" how-to now state the rule and the reason.
- Bump `github.com/tavsec/gin-healthcheck` from 1.7.16 to 1.7.18.

> **Note:** review `CRON_RETENTION_DAYS` **before** upgrading. The retention
> job has never actually deleted anything, so whatever value is configured has
> been inert. This release fixes it, and on the first run after the upgrade —
> at the time set in `CRON_RETENTION_EXPRESSION`, `0 2 * * *` in the
> documented examples — every execution older than the retention period is
> deleted for good. Installations that have accumulated months of history
> while the job was broken will lose all of it at once. The default is 7 days,
> and the sample `.env` in the README uses 1. Raise `CRON_RETENTION_DAYS` if
> that history matters. Note that `CRON_RETENTION_EXPRESSION` cannot be
> cleared to disable the job: an empty value fails to parse and the server
> panics on startup. To postpone the cleanup, schedule it far out instead.

## [1.35.1] - 2026-08-26

### Fixed

- **Packages**: version ordering is now numeric instead of textual. The version
  timeline in `/packages/{name}` was sorting `1.9.4` above `1.18.0`, and the
  same textual `ORDER BY` made `/packages` and the `/v1/packages/.../assets`
  endpoint pick the wrong "latest" version. A new `version_sort_key()`
  PostgreSQL function zero-pads numeric runs in version and release strings and
  is now used by every version ordering, including the `mv_package_listing`
  materialized view.

## [1.35.0] - 2026-08-21

### Added

- **Topology**: services now belong to one or more environments. The service
  form in `/admin#topology` has an Environments checkbox group (at least one is
  required), and the services table shows each service's environments.

### Changed

- **Topology**: the Service dropdown in `/topology` only lists services
  associated with the selected environment. Selecting an environment a service
  does not belong to clears the selection instead of rendering an empty pod
  list. Existing services are associated with every existing environment by the
  migration, preserving current behavior.

## [1.34.2] - 2026-08-17

### Added

- **API**: `GET /v1/transactions/ids` now accepts `machine_id` and `hostname` as
  query parameters, documented in the Swagger spec. Agents up to v1.x send these
  fields as a JSON body on a GET request, which some proxies and load balancers
  reject or strip.

### Changed

- **API**: `GET /v1/transactions/ids` only reads the request body when neither
  query parameter is given, and an empty body is no longer treated as invalid
  JSON. Existing agents keep working unchanged.

## [1.34.1] - 2026-08-17

### Fixed

- **Templates**: Replaced the leftover Lucide icons in the admin and license
  pages with inline Phosphor SVGs. The Kumo migration dropped the Lucide script
  tag but left `data-lucide` icons and `lucide.createIcons()` calls behind,
  which threw `lucide is not defined` on `/admin`.
- **Analytics**: The chart and report-prompt script on
  `/analytics/progression` now only runs when there is graph data. It targets
  elements that exist solely in the populated branch of the template, so with no
  data the page raised an ApexCharts "Element not found" error and a null
  `appendChild`.
- **Startup**: On-disk templates and static assets are now used only when the
  `templates/` directory actually exists, instead of whenever `GIN_MODE` was
  set. Container images ship no `templates/` directory, so the documented
  `GIN_MODE=release` made `LoadHTMLGlob` panic at startup.

## [1.34.0] - 2026-08-16

### Removed

- Kernel vulnerability flags **Copy Fail (CVE-2026-31431)**, **Dirty Frag** and
  **Fragnesia**, along with the CF/DF/FN badges, the "Vulnerabilities Found"
  panel, the `copyfail:true/false` search keyword and the
  `explanation/copy-fail-detection` documentation page. These three were only
  the first of a large and still growing group of kernel vulnerabilities, and
  keeping up with all of them was not feasible — tracking only the first three
  gave a false sense of coverage. Vulnerability tracking is now handled
  exclusively by the OSV pipeline. A migration drops the `copy_fail`,
  `dirty_frag` and `fragnesia` columns from the `assets` and `executions`
  tables, so the historical values are discarded on upgrade. Agents still
  sending these fields keep working: the unknown JSON keys are ignored.

### Changed

- Update Go version to 1.26.6.
- Bump `@cloudflare/kumo` from 2.8.0 to 2.10.0 and regenerate the minified
  Tailwind CSS and the UI Kit reference page.
- Bump `github.com/bytedance/sonic/loader` from 0.5.1 to 0.5.2.
- Bump `github.com/gabriel-vasile/mimetype` from 1.4.13 to 1.4.15.
- Bump `github.com/go-openapi/swag/*` from 0.27.3 to 0.28.0.
- Bump `github.com/klauspost/compress` from 1.19.1 to 1.19.2.
- Bump `github.com/leodido/go-urn` from 1.4.0 to 1.5.0.
- Bump `github.com/mattn/go-isatty` from 0.0.23 to 0.0.24.
- Bump `github.com/montanaflynn/stats` from 0.12.2 to 0.12.3.
- Bump `github.com/oapi-codegen/runtime` from 1.6.0 to 1.7.0.
- Bump `github.com/quic-go/quic-go` from 0.60.0 to 0.61.0.
- Bump `github.com/rabbitmq/amqp091-go` from 1.12.0 to 1.13.0.
- Bump `github.com/redis/go-redis/v9` from 9.21.0 to 9.22.0.
- Bump `github.com/ugorji/go/codec` from 1.3.1 to 1.3.2.
- Bump `go.yaml.in/yaml/v3` from 3.0.4 to 3.0.5.
- Bump `golang.org/x/arch` from 0.29.0 to 0.30.0.
- Bump `golang.org/x/crypto` from 0.54.0 to 0.55.0.
- Bump `golang.org/x/mod` from 0.38.0 to 0.40.0.
- Bump `golang.org/x/net` from 0.57.0 to 0.58.0.
- Bump `golang.org/x/text` from 0.40.0 to 0.41.0.
- Bump `golang.org/x/tools` from 0.48.0 to 0.49.0.
- Bump `google.golang.org/protobuf` from 1.36.11 to 1.36.12.

### Fixed

- **Tests**: Fixed `UpsertAsset` calls in the integration test suite that were
  still missing the `dirty_frag` and `fragnesia` arguments, restoring `go vet`
  on the `tests` package.

- **Assets**: The `/assets` page and search no longer return inactive assets
  when searching by `machine_id`.
- **Assets**: Fixed an issue where the same hostname could appear multiple times
  in the active assets list if a machine was reprovisioned with a new
  `machine_id`. Re-claiming a hostname now correctly deactivates the old asset.
- **Dashboard**: The OS distribution, Agent distribution, and Most updated
  packages charts now correctly consider only the most recent active hostname
  when a machine has been reprovisioned.
- **Controllers**: Fixed missing `rows.Err()` checks in `root_controller.go` to
  ensure proper error handling during database row iteration.

## [1.33.1] - 2026-07-23

### Fixed

- **Header**: Standardize dropdown chevron icon next to Analytics menu item.
- **Header**: Restrict user avatar picture display to when OIDC is enabled and
  picture is present.

## [1.33.0] - 2026-07-21

### Changed

- **UI Overhaul**: Complete transition of the frontend interface to the Kumo UI
  design system for a neutral, corporate, and data-dense aesthetic.
- **Styling**: Migrated all templates and components to semantic CSS tokens.
- **Iconography**: Replaced the entire icon library from Lucide to Phosphor.
- **Typography**: Removed the `Poppins` display font to unify all application
  typography under `Inter`.
- Update Go version to 1.26.5.
- Bump `github.com/coreos/go-oidc/v3` from 3.19.0 to 3.20.0.
- Bump `github.com/go-openapi/jsonpointer` from 0.23.1 to 1.0.0.
- Bump `github.com/go-openapi/jsonreference` from 0.21.6 to 1.0.0.
- Bump `github.com/go-openapi/spec` from 0.22.5 to 0.22.9.
- Bump `github.com/go-openapi/swag/*` from 0.26.1 to 0.27.3.
- Bump `github.com/klauspost/compress` from 1.18.6 to 1.19.1.
- Bump `github.com/klauspost/cpuid/v2` from 2.3.0 to 2.4.0.
- Bump `github.com/mattn/go-isatty` from 0.0.22 to 0.0.23.
- Bump `github.com/montanaflynn/stats` from 0.9.0 to 0.12.2.
- Bump `github.com/oapi-codegen/runtime` from 1.4.1 to 1.6.0.
- Bump `github.com/pelletier/go-toml/v2` from 2.3.1 to 2.4.3.
- Bump `github.com/rabbitmq/amqp091-go` from 1.11.0 to 1.12.0.
- Bump `github.com/redis/go-redis/v9` from 9.20.1 to 9.21.0.
- Bump `github.com/tavsec/gin-healthcheck` from 1.7.15 to 1.7.16.
- Bump `go.mongodb.org/mongo-driver/v2` from 2.6.0 to 2.8.0.
- Bump `golang.org/x/arch` from 0.28.0 to 0.29.0.
- Bump `golang.org/x/mod` from 0.37.0 to 0.38.0.
- Bump `golang.org/x/tools` from 0.47.0 to 0.48.0.

## [1.32.0] - 2026-06-13

### Changed

- Update Go version to 1.26.4.
- Bump `golang.org/x/arch` from 0.24.0 to 0.28.0.
- Bump `golang.org/x/crypto` from 0.48.0 to 0.53.0.
- Bump `golang.org/x/mod` from 0.33.0 to 0.37.0.
- Bump `golang.org/x/net` from 0.51.0 to 0.56.0.
- Bump `golang.org/x/sync` from 0.20.0 to 0.21.0.
- Bump `golang.org/x/sys` from 0.42.0 to 0.46.0.
- Bump `golang.org/x/text` from 0.34.0 to 0.38.0.
- Bump `golang.org/x/tools` from 0.42.0 to 0.46.0.
- Bump `github.com/bytedance/sonic` from 1.15.0 to 1.15.2.
- Bump `github.com/gin-contrib/sse` from 1.1.0 to 1.1.1.
- Bump `github.com/go-openapi/jsonpointer` from 0.22.4 to 0.23.1.
- Bump `github.com/go-openapi/spec` from 0.22.3 to 0.22.5.
- Bump `github.com/go-openapi/swag/*` from 0.25.4 to 0.26.1.
- Bump `github.com/go-playground/validator/v10` from 10.30.1 to 10.30.3.
- Bump `github.com/klauspost/compress` from 1.18.5 to 1.18.6.
- Bump `github.com/montanaflynn/stats` from 0.7.1 to 0.9.0.
- Bump `github.com/pelletier/go-toml/v2` from 2.2.4 to 2.3.1.
- Bump `github.com/quic-go/quic-go` from 0.59.0 to 0.60.0.
- Bump `github.com/rabbitmq/amqp091-go` from 1.10.0 to 1.11.0.
- Bump `github.com/redis/go-redis/v9` from 9.18.0 to 9.20.1.
- Bump `go.mongodb.org/mongo-driver/v2` from 2.5.0 to 2.6.0.

## [1.31.1] - 2026-05-21

### Changed

- Update Go version to 1.26.3 and rename PGSQL environment variable.
- Update Komparo installation URL to use jpillora installer.
- Update `upload-artifact` GitHub action to v7 and disable archiving.

### Fixed

- Adjust grid padding and optimize xaxis label rendering for better visibility in the Package Progression chart.

## [1.31.0] - 2026-05-15

### Added

- Support for **Dirty Frag** and **Fragnesia** kernel vulnerability detection,
  expanding the security auditing capabilities beyond Copy Fail.
- New visual indicators in the Topology view using "CF", "DF", and "FN" badges
  for real-time vulnerability status.
- Consolidated "Vulnerabilities Found" panel in Asset details with quick-access
  links to technical documentation.

## [1.30.2] - 2026-05-09

### Added

- Support for logical OR (`|`) in environment and service `match_value` fields,
  allowing a single entry to match multiple hostname patterns (e.g.,
  `api-xpto|db-xpto`).

## [1.30.1] - 2026-05-07

### Added

- New `:any` placeholder for hostname templates, replacing the old "Add Text"
  manual literals with a more flexible "ignore-and-pivoting" segment.
- Dynamic capture group indexing in the database, allowing arbitrary ordering of
  `:env`, `:svc`, and `:seq` tags within templates.

### Changed

- Refactored topology hostname matching engine to use a delimiter-agnostic,
  positional resolution system ("grep-like").
- Improved Environment and Service name lookup to prioritize the longest global
  match in the hostname, increasing resolution robustness.
- Updated Admin UI Template Builder to support the new `:any` chip and
  simplified template construction.

### Fixed

- Resolve mixed pod numbering issues (e.g., Pod 18 being grouped into Pod 8) by
  refining greedy/non-greedy wildcards and implementing negative lookbehind in
  sequence extraction.
- Fix broken environment/service previews in the administrative area caused by
  overly restrictive regex capture groups.

## [1.30.0] - 2026-05-05

### Added

- Create topology dashboard asset classification using more robust hostname
  regex patterns to isolate sequence numbers (pods).

### Fixed

- Fix `copyfail:false` search returning zero results by ensuring it correctly
  identifies assets that are either not vulnerable or have no scan data (NULL).

## [1.29.0] - 2026-05-03

### Added

- Implement detection and tracking for **CVE-2026-31431 (Copy Fail)**
  vulnerability.

## [1.28.0] - 2026-04-21

### Security

- Enforce `Secure` cookie flag based on `GIN_MODE`: when not set to `debug`,
  session and state cookies are marked `Secure`, ensuring they are only
  transmitted over HTTPS (e.g., behind a TLS-terminating reverse proxy such as
  HAProxy).
- Add `SameSite=Lax` to all session and OIDC state cookies via a global
  middleware, providing CSRF mitigation for all state-mutating POST endpoints.
- Move `DELETE /assets/:machine_id` route into the admin-protected group,
  preventing non-admin authenticated users from permanently destroying asset
  data.
- Remove `OIDC_SKIP_TLS_VERIFY` and `LDAP_SKIP_TLS_VERIFY` environment
  variable support. TLS certificate verification is now always enforced for
  OIDC provider and LDAP server connections, eliminating the risk of
  man-in-the-middle attacks on authentication flows.
- Replace raw database and internal error messages in all `/v1/` API responses
  with generic messages (`"Internal server error"`, `"Database error"`).
  Detailed error context is retained in server-side logs only.
- Fix `GET /login` handler to no longer redirect users based solely on the
  presence of a `session_id` cookie without validating it against the database.
  The authentication middleware now handles this correctly.
- Reuse the application's existing database connection pool in the health check
  endpoint instead of opening a separate unmanaged connection per startup.
- `MaskString()` now returns a fixed-length mask (`"********"`) regardless of
  input length, preventing credential length disclosure in the admin panel.

## [1.27.0] - 2026-04-11

### Changed

- Refactor the scheduler and vulnerability jobs to use explicit database dependency
  injection instead of global state, improving testability and architectural
  decoupling.
- Update all controller database operations to be context-aware, using
  `QueryContext`, `QueryRowContext`, and `BeginTx` to ensure request-scoped
  cancellation and prevent database connection pool exhaustion.

### Fixed

- Prevent goroutine leaks in API key middleware by implementing bounded timeouts
  using `context.WithTimeout` for asynchronous `last_used_at` updates.
- Improve panic recovery in asset deletion by logging the affected machine ID
  context before re-panicking to Gin's middleware.
- Fix test suite compatibility by updating function signatures in all existing
  test files to match the new context-aware and dependency-injected
  architecture.

## [1.26.1] - 2026-03-31

### Added

- Include assets with undefined (NULL or empty) agent version or OS in the
  dashboard distribution counts using `COALESCE`, ensuring all active assets are
  categorized.

### Fixed

- Fix broad agent version filtering in the assets modal by ensuring the fallback
  query only matches the version from each machine's latest execution.
- Improve handling of "Undefined" values in API filters for OS and Agent Version
  by correctly matching both NULL and empty string values.

## [1.26.0] - 2026-03-31

### Added

- Add inactive server cleanup option to the administration interface. This
  feature identifies servers that haven't sent data in the last 15 days and
  allows for bulk deletion of all associated records (transactions, items,
  executions, and asset entries) in a single database transaction.

### Fixed

- Fix vulnerability ecosystem isolation: each distribution now queries only its
  own OSV ecosystem. AlmaLinux systems return only ALSA-\* advisories, Rocky
  Linux only RLSA-\*, and Red Hat only RHSA-\*. Previously, all RHEL-family
  systems were incorrectly mapped to the AlmaLinux ecosystem.
- CentOS and Oracle Linux (which have no dedicated OSV ecosystem) are now
  correctly mapped to Red Hat advisories (RHSA-\*) instead of AlmaLinux.
- Use the `repo` column from `transaction_items` to derive the exact Red Hat
  CPE channel (`baseos`, `appstream`, `crb`) for precise OSV queries.

### Changed

- `ExtractOSVEcosystems` now accepts a `repo` parameter in addition to the OS
  string, used to derive the Red Hat CPE channel.
- Scoreboard SQL updated to use `LIKE` pattern matching for Red Hat CPE
  ecosystems instead of exact match against AlmaLinux.
- Update OSV integration documentation to reflect per-distribution ecosystem
  isolation and severity extraction details.

> **Note:** After upgrading, administrators should truncate
> `package_vulnerabilities` via the Admin panel and re-run the vulnerability
> job to repopulate with correctly isolated advisory data.

## [1.25.2] - 2026-03-23

### Added

- Extract CVSS scores and structured vulnerability severity natively from the
  OSV ecosystem arrays.
- Add optimized database indexes (`idx_pv_pkg_ver_rel_eco` and
  `idx_ti_pkg_ver_rel_action`) to accelerate vulnerability lookups.

### Changed

- Improve OSV fetch performance using 10-worker concurrent HTTP pools.
- Optimize vulnerability database update using 200-row batch SQL upserts.
- Refactor transaction scoreboard calculation with incremental tracking to
  evaluate only affected packages instead of historical data.
- Fix severe database bottleneck in scoreboard calculation by replacing
  nested loops with a single-pass boolean aggregation query and `MATERIALIZED`
  CTEs, reducing query times from hours to milliseconds.

## [1.25.1] - 2026-03-19

### Added

- Improve vulnerability counting logic and display in the UI.
- Refactor scoreboard updates to use batch processing.

### Changed

- Regenerate minified Tailwind CSS and modify the machine ID template.
- Update database migration for statistics percentage.
- Update Go version to 1.26.1.
- Bump `github.com/lib/pq` from 1.11.2 to 1.12.0.
- Bump `github.com/go-ldap/ldap/v3` from 3.4.12 to 3.4.13.

### Fixed

- Improve vulnerability tracking by incorporating machine ID in transaction updates and filtering package
  vulnerabilities by asset OS ecosystem.

## [1.25.0] - 2026-03-12

### Changed

- Refresh UI color palette.

## [1.24.2] - 2026-03-11

### Added

- Add `release` field to the package vulnerability model and database migration,
  improving vulnerability matching accuracy by considering the full
  package-version-release tuple.
- Add tooltip for security patch counts explaining how fixed/introduced
  vulnerabilities are calculated. Clarify vulnerability summary labels in the
  vulnerabilities modal.

### Changed

- Redesign the admin page layout.
- Remove hover action tooltip from transaction ID display.
- Bump `golang.org/x/oauth2` from 0.35.0 to 0.36.0.
- Bump `golang.org/x/sync` from 0.19.0 to 0.20.0.

## [1.24.1] - 2026-03-04

### Added

- Add `GET /v1/vulnerabilities` API endpoint to retrieve detailed CVE
  information (ID, summary, severity, CVSS score, package, version, status) for
  a given transaction.
- Add dedicated vulnerabilities modal accessible via a split button dropdown on
  each transaction row, showing summary cards (fixed, introduced, critical,
  high) and a table of CVEs with links to OSV.
- Add explanatory text to the vulnerabilities modal describing how counts are
  calculated and what fixed/introduced statuses mean.
- Document vulnerability counting logic, security patch badge behavior, and the
  new vulnerabilities modal in the OSV how-to guide.

### Changed

- Replace the single "Details" button on transaction rows with a split button
  dropdown, where the main button opens transaction details and the dropdown
  provides access to the vulnerabilities modal.

### Fixed

- Fix vulnerability counting inflating numbers by counting the same CVE once
  per affected sub-package. Now uses `COUNT(DISTINCT vulnerability_id)` so each
  CVE is counted once regardless of how many packages it affects.
- Fix OSV vulnerability fetching not querying old package versions for removed
  or upgraded packages, causing `vulns_fixed` to show 0 when vulnerabilities
  were actually fixed.

## [1.24.0] - 2026-03-03

### Added

- Integrate Open Source Vulnerabilities (OSV) API to fetch real-time
  vulnerability data for installed Linux packages.
- Calculate and aggregate synthetic CVSS risk scores, abstracting natural
  language severity flags (e.g., "Critical", "Important") for packages lacking
  native metric data.
- Display "Risk Score Mitigated" and real-time vulnerability statistics (Total
  Fixed, Critical Fixed, Moderate Fixed) across a new Security Dashboard and
  transactions detail view.
- Introduce a comprehensive background caching mechanism handling dual-tier OSV
  API queries (batch queries coupled with detail fallbacks for truncated payload
  fields).
- Implement explicit administration endpoints to instantly trigger OSV re-fetch
  or complete vulnerability database rebuilds via the Admin UI.

### Removed

- Remove Package Comparison, Package Freshness, and Package Adoption endpoints, templates, and API functions.

## [1.23.2] - 2026-02-23

### Changed

- Harmonize OS distribution SVG icons with the new Tailwind color palette.

## [1.23.1] - 2026-02-23

### Fixed

- Fix login page CSS returning HTTP 307 by allowing unauthenticated access to the
  `/css/` path in the authentication middleware.

## [1.23.0] - 2026-02-20

### Added

- Expand the migration status grid to four columns and display the database
  migration state.
- Introduce a fallback query for the agent version filter to handle cases where
  the column is undefined in the assets table.
- Configure the API key page to automatically reload after closing the API Key
  creation modal.
- Add hover tooltips to action icons in the machine ID view.
- Add a new design document outlining an embedded database schema validation
  system.

### Changed

- Convert the user interface to use Tailwind CSS and integrate the build step
  into the CI workflow.
- Replace legacy CSS classes with Tailwind utilities for elements such as status
  indicators, UI components, and modals.
- Standardize link styling across all HTML templates and compact Go template
  expressions.
- Increase the width of the API Key creation modal to prevent content overflow
  and add a stronger shadow effect to dropdown menus.
- Update the Visual Identity documentation with refined color palettes, UI
  component specifications, and WCAG compliance details.
- Update OIDC and LDAP configuration links in the admin panel and remove
  outdated research documents.

### Fixed

- Adjust asset image styling by removing `overflow-hidden` from container and
  applying rounded corners directly to the image.

## [1.22.0] - 2026-02-16

### Added

- Add pagination (`limit` and `offset` parameters) to `GET /v1/machines`
  endpoint.
- Add pagination (`limit` and `offset` parameters) to `GET /v1/transactions`
  endpoint.

### Changed

- Update Go version to 1.26.0.
- Update Swagger/OpenAPI documentation with improved comment formatting.
- Bump `github.com/quic-go/quic-go` from 0.57.0 to 0.59.0.
- Bump `golang.org/x/crypto` from 0.45.0 to 0.48.0.
- Bump `golang.org/x/net` from 0.47.0 to 0.50.0.
- Bump `github.com/go-playground/validator/v10` from 10.27.0 to 10.30.1.
- Bump `github.com/klauspost/compress` from 1.18.0 to 1.18.4.
- Bump `github.com/redis/go-redis/v9` from 9.17.2 to 9.18.0.
- Bump `github.com/bytedance/sonic` from 1.14.0 to 1.15.0.
- Bump `github.com/gabriel-vasile/mimetype` from 1.4.8 to 1.4.13.
- Bump `go.mongodb.org/mongo-driver` from 1.17.7 to 1.17.9.

### Removed

- Remove `GET /v1/machines/ids` endpoint.

## [1.21.0] - 2026-02-11

### Added

- Implement detection and force-cleaning of dirty database migration states via
  the admin panel.
- Add `agent_version` to assets and create dashboard materialized views.
- Add pagination to `GetTransactions` endpoint.
- Add pagination to `GetExecutions` endpoint.
- Add `golang.org/x/sync` as a direct dependency.

### Changed

- Update Go version to 1.25.6.
- Bump `golang.org/x/oauth2` from 0.34.0 to 0.35.0.
- Bump `github.com/lib/pq` to 1.11.2.
- Bump `github.com/tavsec/gin-healthcheck`.
- **Performance**: Batch insert transaction items in `PostTransactions`.
- **Performance**: Add `LIMIT 50` to transactions query in `GetMachineID`.
- **Performance**: Simplify `getAssetsByOS` to query assets table directly.
- **Performance**: Execute dashboard queries in parallel.
- **Performance**: Add composite indexes for critical query patterns.
- **Performance**: Configure connection pool limits.

### Fixed

- Fix concurrent map write panic in `EnvironmentVariablesMiddleware` by creating
  a per-request copy of the environment map.
- Fix backward compatibility for `agent_version` column in models.

## [1.20.0] - 2026-01-25

### Added

- Add Reports UI pages (`/reports/anomalies`, `/reports/compare`,
  `/reports/progression`) and consolidate all analytics API endpoints under
  `/v1/reports/*` for consistent naming.
- Update Contributor Covenant badge to version 3.0.

### Fixed

- Fix GitHub Actions build workflow not triggering for branches with slashes
  (e.g., `feat/advanced-analysis`) by changing branch pattern from `*` to `**`.
- Fix Docker image tags containing invalid characters by sanitizing branch names
  (replacing `/` with `-`) before using them as tags.
- Fix package comparison (`/analytics/compare`) incorrectly showing packages as
  "Version Differences" when all assets have the same version. The comparison
  now uses original version strings instead of re-constructed values.
- Fix package comparison displaying only version without release, making it
  appear that packages with different releases had the same version. Now
  displays full `version-release` format (e.g., `3.1.5-1.el9`).
- Fix anomaly badges text color for better readability by adding explicit white
  text color.

### Changed

- Allow session-authenticated users to access `/v1` API endpoints directly,
  enabling UI pages to call API endpoints without requiring an API key header.
- Optimize API key middleware to check for API key header before session cookie,
  avoiding unnecessary database queries for API requests that include an API
  key.
- Consolidate duplicate `/web/*` endpoints into `/v1/*` endpoints:
  - `/web/machines` → `/v1/machines`
  - `/web/packages/:name/:version/:release/assets` →
    `/v1/packages/:name/:version/:release/assets`
  - `/web/items` → `/v1/items`

### Removed

- Remove duplicate `/web/*` routes and their corresponding `*Web` controller
  functions (`GetMachinesWeb`, `GetAssetsUsingPackageVersionWeb`).

## [1.19.1] - 2026-01-11

### Changed

- Add `VERSION` and `BUILD_DATE` build arguments to Docker build workflow,
  populating OCI image labels (`org.opencontainers.image.version` and
  `org.opencontainers.image.created`) with accurate build metadata.

## [1.19.0] - 2025-12-30

### Added

- Add `GET /v1/reports/monthly` API endpoint to expose management report data in
  JSON format. Returns `month`, `year`, `asset_count`, and a `packages` array
  containing `os_version`, `package_rpm`, and `assets_affected` for each package
  updated in the specified period.
- Add comprehensive unit tests for the new reports endpoint covering parameter
  validation, response structure, and edge cases.

## [1.18.7] - 2025-12-17

### Changed

- Replace magic numbers with HTTP status constants (`http.StatusOK`,
  `http.StatusBadRequest`, `http.StatusInternalServerError`) across all API
  controllers for improved code readability and maintainability.
- Optimize `GET /v1/items` endpoint by replacing `Query` with `QueryRow` for
  single-row transaction lookup, reducing database round-trips.
- Simplify code structure in `GET /v1/transactions/ids` with early returns
  instead of nested if-else blocks.

### Fixed

- Fix resource leak in `GET /v1/items` where `defer rows.Close()` was
  incorrectly placed after the loop instead of immediately after query success.
- Fix resource leak in `GET /v1/items/ids` with same `defer rows.Close()`
  positioning issue.
- Fix resource leak in `GET /v1/transactions/ids` with same `defer rows.Close()`
  positioning issue.

### Added

- Add comprehensive unit tests for `GET /v1/version` endpoint covering version
  formats, content-type, and closure behavior.
- Add comprehensive unit tests for `GET /v1/items` and `GET /v1/items/ids`
  endpoints covering validation, empty results, and data retrieval scenarios.
- Add comprehensive unit tests for `GET /v1/transactions/ids` endpoint covering
  JSON validation, filtering, and result ordering.
- Add comprehensive unit tests for `POST /v1/transactions` endpoint covering
  transaction creation, duplicate handling, and multi-item transactions.

## [1.18.6] - 2025-12-16

### Changed

- Optimize `/packages` endpoint performance with materialized view for faster
  package listing queries. Previously, each request executed multiple complex
  CTEs scanning the entire `transaction_items` table; now uses pre-computed data
  refreshed every 5 minutes.
- Add scheduled job to refresh `mv_package_listing` materialized view every 5
  minutes for near real-time data with dramatically improved query performance.
- Optimize `/assets` endpoint performance by storing the `os` field directly in
  the `assets` table. Previously, each request executed expensive `LEFT JOIN
  LATERAL` subqueries to fetch the OS from the latest execution for each asset;
  now uses a simple direct query on the `assets` table.
- Update `UpsertAsset` to save the OS with each execution, ensuring the assets
  table always has the latest OS information in real-time.

### Fixed

- Fix "Replaced assets" card on dashboard not showing any results. The previous
  query incorrectly looked for hostnames with multiple active assets, but by
  design only one asset can be active per hostname. Now correctly identifies
  hostnames with assets that were deactivated (replaced) in the last 30 days.

## [1.18.5] - 2025-12-15

### Security

- Fix HTTP/3 QPACK Header Expansion DoS vulnerability by updating
  `github.com/quic-go/quic-go` from 0.54.1 to 0.57.0.

## [1.18.4] - 2025-12-04

### Changed

- Update Go version to 1.25.5.
- Change version definition to `.version` file.
- Overhaul and expand documentation with new tutorials, how-to guides, and
  reference material.
- Translate LDAP documentation from Portuguese to English.
- Update copyright year range in LICENSE.
- Bump `github.com/golang-migrate/migrate/v4`.
- Bump `github.com/coreos/go-oidc/v3` from 3.16.0 to 3.17.0.
- Bump `github.com/tavsec/gin-healthcheck`.

### Removed

- Remove 'New' badge from Admin navigation link.

## [1.18.3] - 2025-11-19

### Added

- Empty states for the Package Progression screen when no data is available.

## [1.18.2] - 2025-11-19

### Fixed

- Fixed a bug where deleting an asset would incorrectly delete transaction items
  from other assets that shared the same transaction_id.

## [1.18.1] - 2025-11-13

### Changed

- Monthly package data retrieval now uses OS version from `executions` table
  instead of `transactions.release_version` for more accurate OS information.
- CSV output for management reports now includes full RPM package names in
  format `package-version-release.arch` (e.g., `nginx-1.20.1-14.el9.x86_64`).
- Enhanced `PostTransactions` endpoint to handle existing transactions and
  return appropriate status messages.

### Dependencies

- Bumped `golang.org/x/oauth2` from 0.32.0 to 0.33.0.

## [1.18.0] - 2025-11-07

### Added

- AI report generator for package updates on the Package Progression page with
  month and year selection.
- Automatic CVE research instruction in generated prompts using Red Hat errata
  as reference.
- Support for multiple AI assistants (ChatGPT, Claude, Gemini).
- Modal dialogs for displaying prompts and error messages.
- Assets table for centralized server identity and lifecycle management.
- Automatic detection and tracking of replaced servers (same hostname, different
  machine ID).
- Real-time asset count throughout the application.
- Comprehensive test coverage for assets, statistics, scheduler, and
  controllers.
- Time-based status indicators for server last activity.
- `needs_restarting` field to track servers requiring reboot.
- Complete database schema documentation with table and column comments.

### Changed

- Package update reports now prioritize servers affected over total transaction
  count.
- AI prompts translated to English for broader compatibility.
- Package filtering uses both version and release fields for precise
  identification.
- Asset queries now use dedicated assets table instead of complex window
  functions.
- All statistics and listings reflect only active servers.
- Package order changed to ascending in weekly progression view.
- API endpoints updated to `/packages/:name/:version/:release/assets` format.

### Fixed

- Consistent button styling across all modals.
- Package counts now exclude inactive servers from statistics.
- Dashboard cards show only active server data.
- NULL handling in asset queries using proper SQL types.
- Improved template readability with better formatting.

### Removed

- Cached server count statistics (now computed in real-time).
- `IGNORE_EMPTY_EXECUTION` environment variable and related logic.

## [1.17.0] - 2025-10-29

### Added

- Prioritize OIDC `sub` over LDAP `sub` for user authentication, ensuring
  consistent user identification across different identity providers.

### Changed

- Bump `github.com/tavsec/gin-healthcheck` from 1.7.9 to 1.8.0.
- Add new database indexes to improve query performance.

### Fixed

- Fix modal for asset details.
- Fix a bug related to the Tabler javascript library.
- Check for existing user by email before creating a new user to prevent
  duplicates.

## [1.16.2] - 2025-10-14

### Fixed

- Package listing page showing incorrect version counts due to 'Change ' prefix
  in package names.

### Security

- Fix CVE-2025-59530 in github.com/quic-go/quic-go via minor version upgrade
  from 0.54.0 to 0.54.1

## [1.16.1] - 2025-10-13

### Changed

- Show a full empty-state component on the package details page when no assets
  run the selected version, improving the user experience.

### Fixed

- Fixed package details page failing to load asset lists when an API key was
  missing by adding a web-only endpoint that uses session-based authentication.
- Fixed assets list endpoint returning `null` instead of `[]` when no assets
  were found, preventing frontend failures.

## [1.16.0] - 2025-10-11

### Added

- Add inactive filter to asset search functionality.

### Changed

- Update Go version to 1.25.2 across documentation and build files.
- Bump `golang.org/x/oauth2` from 0.31.0 to 0.32.0.

### Fixed

- Adjust formatting of note regarding `make run` command in `GEMINI.md`.
- Update Docker image tags handling and clean branch images in build workflow.

## [1.15.2] - 2025-10-08

### Changed

- New `formatDate` and `formatDateTime` template functions for consistent date
  and time formatting.

## [1.15.1] - 2025-10-08

### Fixed

- API key authentication is now only required when OIDC or LDAP authentication
  is enabled. When both are disabled, /v1 endpoints are accessible without API
  key

## [1.15.0] - 2025-10-07

### Added

- LDAP authentication support with comprehensive integration
- User avatar display with initials extraction from DN
- Markdownlint configuration file (`.markdownlint.json`)

### Changed

- Enhanced login interface to support LDAP authentication with improved error
  handling
- Updated authentication controller to handle both OIDC and LDAP login requests
- Modified authentication middleware to allow requests when neither OIDC nor
  LDAP is configured
- Improved admin panel with LDAP-specific user management features
- Updated header template with conditional LDAP/OIDC authentication state checks
- Updated dependencies in `go.mod` and `go.sum` for LDAP functionality
- Bumped `github.com/coreos/go-oidc/v3` from 3.15.0 to 3.16.0

### Fixed

- Conditional rendering for user avatar in admin template
- Markdown linting comments for consistency in README

## [1.14.0] - 2025-10-03

### Added

- API Key authentication system for /v1 endpoints
- Swagger/OpenAPI security definitions for API key authentication
- Admin panel accessible without OIDC authentication
- Server Configuration card in admin panel with comprehensive settings display
- First user auto-promotion to administrator when using OIDC
- Enhanced admin panel styling

### Changed

- Moved Settings functionality from footer offcanvas to admin panel
- Environment variables middleware expanded
- Admin middleware behavior refined
- Admin panel route structure reorganized

### Security

- API keys stored as bcrypt hashes (cost 10) in database
- API key secrets masked in admin interface
- Password and sensitive data consistently masked
- API endpoints protected by API key authentication
- Admin panel endpoints properly protected

### Fixed

- Admin panel card label contrast improved using `fw-bold` class
- OIDC authentication empty state provides link to documentation
- API key creation modal closes and refreshes list automatically
- Delete and revoke operations redirect properly (no 404 errors)

## [1.13.1] - 2025-10-01

### Fixed

- Enhance database migration scripts with error handling and conditional index
  creation

## [1.13.0] - 2025-10-01

### Added

- OIDC support for authentication
- Admin interface for user management and database migrations

## [1.12.1] - 2025-09-23

### Fixed

- Remove simulated delay in package history endpoint

## [1.12.0] - 2025-09-23

### Added

- Package listing and package history

### Changed

- `Details` button on asset and package listing
- bumps github.com/gin-gonic/gin from 1.10.1 to 1.11.0

## [1.11.1] - 2025-09-09

### Fixed

- Fix version badge display logic to handle version format mismatches

## [1.11.0] - 2025-09-01

### Changed

- Switch base image from `alpine` to `scratch` in `Dockerfile`
- Bumps github.com/swaggo/swag from 1.16.5 to 1.16.6
- Bumps github.com/golang-migrate/migrate/v4 from 4.18.3 to 4.19.0

### Added

- Asset data deletion
- `txlog` user on docker image

## [1.10.2] - 2025-07-17

### Changed

- Bump github.com/tavsec/gin-healthcheck from 1.7.8 to 1.7.9 by @dependabot[bot]
  in <https://github.com/txlog/server/pull/62>
- Bump github.com/swaggo/swag from 1.16.4 to 1.16.5 by @dependabot[bot] in
  <https://github.com/txlog/server/pull/63>

## [1.10.1] - 2025-07-14

### Changed

- Increased the time range for the "updated packages by week" graph from 12 to
  15 weeks for improved historical insight.
- Updated frontend dependencies:
  - Bootstrap upgraded from 5.3.6 to 5.3.7
  - Tabler upgraded from 1.3.2 to 1.4.0 (CSS & JS)
  - ApexCharts upgraded from 4.7.0 to 5.2.0 (CSS & JS)

## [1.10.0] - 2025-07-10

### Changed

- Bump github.com/tavsec/gin-healthcheck from 1.7.7 to 1.7.8 by @dependabot in
  <https://github.com/txlog/server/pull/58>
- Show number of updated packages by week by @rdeavila in
  <https://github.com/txlog/server/pull/59>

## [1.9.1] - 2025-06-05

### Changed

- Optimize asset restart query with ranked executions index

## [1.9.0] - 2025-05-29

### Changed

- Bump github.com/gin-gonic/gin from 1.10.0 to 1.10.1 by @dependabot in
  <https://github.com/txlog/server/pull/55>
- Bump github.com/tavsec/gin-healthcheck from 1.7.6 to 1.7.7 by @dependabot in
  <https://github.com/txlog/server/pull/56>
- Implement Restart Tracking for Assets (UI & API) by @rdeavila in
  <https://github.com/txlog/server/pull/57>

## [1.8.3] - 2025-05-20

### Security

- Added HTML escaping in `Text2HTML` function to prevent potential XSS
  vulnerabilities

### Changed

- Bump tabler version to 1.3.0

## [1.8.2] - 2025-05-16

### Changed

- Update brand detection for Red Hat
- Add utility functions for template processing
- Fix settings page

## [1.8.1] - 2025-05-16

### Changed

- Fix asset search
- Fix execution listing from agent

### Docker Image

```bash
docker pull ghcr.io/txlog/server:v1.8.1
```

**Full Changelog**: <https://github.com/txlog/server/compare/v1.8.0...v1.8.1>

## [1.8.0] - 2025-05-16

### Changed

- Implements restart detection by @rdeavila in
  <https://github.com/txlog/server/pull/52>

### Docker Image

```bash
docker pull ghcr.io/txlog/server:v1.8.0
```

**Full Changelog**: <https://github.com/txlog/server/compare/v1.7.4...v1.8.0>

## [1.7.4] - 2025-05-08

### Changed

- Fix version check URL

### Docker Image

```bash
docker pull ghcr.io/txlog/server:v1.7.4
```

**Full Changelog**: <https://github.com/txlog/server/compare/v1.7.3...v1.7.4>

## [1.7.3] - 2025-05-06

### Changed

- Move settings to a offcanvas by @rdeavila in
  <https://github.com/txlog/server/pull/44>
- Show new server version by @rdeavila in
  <https://github.com/txlog/server/pull/45>

### Docker Image

```bash
docker pull ghcr.io/txlog/server:v1.7.3
```

**Full Changelog**: <https://github.com/txlog/server/compare/v1.7.2...v1.7.3>

## [1.7.2] - 2025-05-06

### Changed

- List of Replaced assets and Most updated packages, by @rdeavila in
  <https://github.com/txlog/server/pull/41>

### Docker Image

```bash
docker pull ghcr.io/txlog/server:v1.7.2
```

**Full Changelog**: <https://github.com/txlog/server/compare/v1.7.1...v1.7.2>

## [1.7.1] - 2025-05-01

### Changed

- Enhance transaction display with user action icons and improved user handling

### Docker Image

```bash
docker pull ghcr.io/txlog/server:v1.7.1
```

**Full Changelog**: <https://github.com/txlog/server/compare/v1.7.0...v1.7.1>

## [1.7.0] - 2025-04-30

### Changed

- Add asset listing for OS and Agent distribution by @rdeavila in
  <https://github.com/txlog/server/pull/38>

### Docker Image

```bash
docker pull ghcr.io/txlog/server:v1.7.0
```

**Full Changelog**: <https://github.com/txlog/server/compare/v1.6.3...v1.7.0>

## [1.6.3] - 2025-04-24

### Changed

- Bump github.com/golang-migrate/migrate/v4 from 4.18.2 to 4.18.3 by @dependabot
  in <https://github.com/txlog/server/pull/37>

### Docker Image

```bash
docker pull ghcr.io/txlog/server:v1.6.3
```

**Full Changelog**: <https://github.com/txlog/server/compare/v1.6.2...v1.6.3>

## [1.6.2] - 2025-04-22

### Changed

- [Aikido] Fix CVE-2025-22872 in golang.org/x/net via minor version upgrade from
  0.36.0 to 0.38.0 by @aikido-autofix in
  <https://github.com/txlog/server/pull/36>

### Docker Image

```bash
docker pull ghcr.io/txlog/server:v1.6.2
```

**Full Changelog**: <https://github.com/txlog/server/compare/v1.6.1...v1.6.2>

## [1.6.1] - 2025-04-14

### Changed

### Enhancements

- Added descriptive Docker image labels, including source, description, and
  license information, for better container metadata.
- Enhanced the transaction modal in `machine_id.html` to handle missing
  command-line data gracefully and improved the visual display for empty items.

### Updates

- Upgraded to Go version **1.24.2*- to fix CVE-2025-22871

### Bug Fixes

- Fixed UI issues in the transaction details modal, ensuring better error
  handling and dynamic updates for missing or empty data.

### Docker Image

```bash
docker pull ghcr.io/txlog/server:v1.6.1
```

**Full Changelog**: <https://github.com/txlog/server/compare/v1.6.0...v1.6.1>

## [1.6.0] - 2025-04-11

### Changed

### Features

- We move the asset listing to a new **Assets Page*- (`/assets`) for searching
  assets by hostname or machine ID.
- Enhanced the `/` root page to display aggregated **Operating System*- and
  **Agent version distribution*- statistics.
- Minor UI improvements on the homepage and footer, introducing better styling
  and new icons.

### Bug Fixes

- Addressed error handling issues in controllers, ensuring better logging and
  error responses for database queries.
- Fixed inconsistencies in routing and removed unused paths.

### Docker Image

```bash
docker pull ghcr.io/txlog/server:v1.6.0
```

**Full Changelog**:
[v1.5.0...v1.6.0](<https://github.com/txlog/server/compare/v1.5.0...v1.6.0>)

## [1.5.0] - 2025-04-08

### Changed

### Features

- Added support for searching assets by hostname or machine ID in the root index
  page.
- Introduced a new `transactions` section in the machine details page,
  displaying transaction details for each asset.
- Added a new brand icon for AlmaLinux in the assets directory.
- Enhanced the execution controller to include transactions in the machine
  details page.

### Improvements

- Updated dependency versions in `go.mod` and `go.sum`:
  - `golang.org/x/sync` updated from v0.12.0 to v0.13.0
  - `github.com/tavsec/gin-healthcheck` updated from v1.7.5 to v1.7.6
- Replaced Red Hat brand icon with AlmaLinux brand icon throughout the
  templates.
- Improved SQL queries for better performance when searching assets.

### Bug Fixes

- Corrected environment variable names from `IGNORE_EMPTY_TRANSACTION` to
  `IGNORE_EMPTY_EXECUTION` in the documentation and codebase.
- Fixed an issue where empty transactions were not being ignored correctly in
  the executions controller.
- Improved error handling and logging in various controllers.

### Documentation

- Updated README.md to reflect the changes in environment variable names and new
  features.

## Docker image

```bash
docker pull ghcr.io/txlog/server:v1.5.0
```

**Full Changelog**: <https://github.com/txlog/server/compare/v1.4.0...v1.5.0>

## [1.4.0] - 2025-04-03

### Changed

- feat: implement `IGNORE_EMPTY_TRANSACTION` by @rdeavila in
  <https://github.com/txlog/server/pull/25>

## Docker image

```bash
docker pull ghcr.io/txlog/server:v1.4.0
```

**Full Changelog**: <https://github.com/txlog/server/compare/v1.3.2...v1.4.0>

## [1.3.2] - 2025-04-03

### Added

- Added `GetMachineID` function to handle machine details requests.
- Introduced a new `GetSponsorIndex` function for sponsor page requests.
- Added new templates: `execution_id.html`, `machine_id.html`, `sponsor.html`.

### Changed

- Refactored routes to include new endpoints for executions and machines.
- Improved query handling and limited total executions displayed to 1000.
- Updated existing templates with new styles and improved layouts.
- Updated `ExecutionID` struct field to include URI binding.

### Deprecated

- Removed unnecessary import of `strconv` in `executions_controller.go`.

## [1.3.1] - 2025-03-26

### Changed

- Increased Pagination Limit: The default pagination limit in
  `root_controller.go` was increased from 10 to 100, allowing for more items to
  be displayed per page.

### Added

- New template functions in `main.go`:
  - `formatPercentage`: Formats a float percentage to a string with comma as the
    decimal separator.
  - `formatInteger`: Formats an integer to a string with thousands separators.
- Tooltip functionality for execution details in `index.html`, showing details
  only when status is a failure, improving the user interface.

### Updated

- Footer link in `footer.html` to point to the specific version tag in the
  repository.
- Modified `index.html` to use the new `formatInteger` and `formatPercentage`
  functions for displaying statistics values.

## [1.3.0] - 2025-03-25

### Added

- Add Agent Version and OS Fields to Executions

## [1.2.0] - 2025-03-25

### Changed

- Bump `github.com/go-co-op/gocron/v2` from 2.15.0 to 2.16.0
- Bump `github.com/tavsec/gin-healthcheck` from 1.7.4 to 1.7.5
- Bump `github.com/go-co-op/gocron/v2` from 2.16.0 to 2.16.1

### Fixed

- Fix for 3rd party Github Actions should be pinned

### Added

- Add interface
- Add statistics

## [1.1.1] - 2025-02-24

### Fixed

- Fix for Potential SQL injection via string-based query concatenation

### Changed

- Bump `github.com/tavsec/gin-healthcheck` from 1.7.3 to 1.7.4

## [1.1] - 2025-02-14

### Fixed

- Fix typo on `macine_id` endpoint

## [1.0] - 2025-02-13

### Changed

- Changed base base image to Scratch
- Refactored API endpoints
- Refactor endpoints and documentation to use plural nouns for consistency

### Added

- Added endpoint to retrieve executions by machine ID and success status
- Added endpoint to retrieve machine IDs by hostname
- Added endpoint to retrieve saved transactions for a host by machine ID
- Added endpoints to retrieve saved items and item IDs for a transaction

## [0.4] - 2025-02-11

### Added

- Add scheduled housekeeping job to delete old executions

### Changed

- Bump Go version to 1.24.0

## [0.3] - 2025-02-08

### Added

- Add Swagger documentation
- Add execution endpoint for creating new executions

## [0.2] - 2025-02-06

### Changed

- Bump `github.com/tavsec/gin-healthcheck` from 1.7.2 to 1.7.3

### Fixed

- Refactor environment variable loading
