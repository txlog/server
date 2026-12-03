# OSV Integration

Txlog Server gets vulnerability data from the **Open Source Vulnerabilities (OSV)** database of Google, at
`api.osv.dev`. It uses this data for the packages of all your servers.

This document explains how the server queries OSV, and how it calculates the severity and the score of each advisory.

## One Ecosystem for Each Distribution

OSV has a **different advisory database** for each Linux distribution. Each distribution has its own advisory
identifiers:

| Distribution             | OSV Ecosystem         | Advisory Prefix | Example          |
| ------------------------ | --------------------- | --------------- | ---------------- |
| AlmaLinux                | `AlmaLinux:<major>`   | ALSA            | `ALSA-2024:5529` |
| Rocky Linux              | `Rocky Linux:<major>` | RLSA            | `RLSA-2024:5529` |
| Red Hat Enterprise Linux | `Red Hat:<CPE>`       | RHSA            | `RHSA-2024:5529` |

### Why the Ecosystem Is Important

Different distributions have packages with the same name (for example, `curl` and `openssl`). A query without the
correct ecosystem gives advisories of the wrong distribution. For example, it shows an AlmaLinux advisory (ALSA) on a
Red Hat system.

### How Txlog Finds the Ecosystem

Txlog reads two fields:

- `assets.os` (for example, `"AlmaLinux 9.4"`).
- `transaction_items.repo` (for example, `"baseos"`).

Then it makes the ecosystem identifier:

1. **AlmaLinux** → `AlmaLinux:<major>` (for example, `AlmaLinux:9`)
2. **Rocky Linux** → `Rocky Linux:<major>` (for example, `Rocky Linux:9`)
3. **Red Hat / CentOS / Oracle Linux** → `Red Hat:enterprise_linux:<major>::<channel>` (for example,
   `Red Hat:enterprise_linux:9::baseos`)

The Red Hat identifiers end with a repository channel: `baseos`, `appstream` or `crb`. Txlog gets the channel from the
`repo` column of `transaction_items`. If the repository name does not show the channel, Txlog queries the three
channels.

OSV has no ecosystem for CentOS and Oracle Linux, and it answers `"Invalid ecosystem"` to such a query. These
distributions are binary-compatible with RHEL. For this reason, Txlog uses the Red Hat advisories (RHSA) for them.

## The Two Query Steps

The batch API of OSV (`/v1/querybatch`) is fast, but its answers do not contain all the fields. For this reason, the
update job has two steps.

### 1. The Batch Query (`POST`)

The job sends a maximum of 500 package builds in one `POST` request to `api.osv.dev/v1/querybatch`. The answer has only
the identifiers of the advisories, in the order of the packages in the request. Txlog uses this order to connect each
package to its advisories.

### 2. The Detail Query (`GET`)

The job keeps in memory the advisories that it read. If an advisory is not in memory, the job gets the full record from
`api.osv.dev/v1/vulns/[ID]`. The full record has the summary and the severity data. The job keeps this record in memory
until it ends.

## Severity and Score

Txlog has three sources for the severity and the CVSS score.

### 1. CVSS Vector

If the OSV record has a CVSS 3.x vector in `severity[]`, Txlog calculates an approximate CVSS base score. It uses the
components of the vector (AV, AC, PR, UI, S, C, I, A).

### 2. Severity from the Distribution

AlmaLinux and Rocky Linux write a severity in the `database_specific.severity` field, such as `"Important"` or
`"Moderate"`. If this field has a value, Txlog uses it as the severity. If not, Txlog gets the severity from the CVSS
score.

### 3. Words in the Text

If the record has neither of these, Txlog looks for a severity word in the `summary` and `details` fields. It looks only
for full words. As a result, "overflow" does not match "LOW".

- **"CRITICAL"** → `CRITICAL` (CVSS score: 9.5)
- **"IMPORTANT"** or **"HIGH"** → `HIGH` (CVSS score: 8.0)
- **"MODERATE"** or **"MEDIUM"** → `MEDIUM` (CVSS score: 5.5)
- **"LOW"** → `LOW` (CVSS score: 3.0)

If the text has none of these words, the severity is `UNKNOWN` and the score is 0.0.

The dashboard uses the severity and the score in its security charts.
