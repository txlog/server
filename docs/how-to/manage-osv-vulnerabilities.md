# How to Manage OSV Vulnerabilities

This guide explains how administrators can manually manage, update, or completely reset the Open Source Vulnerabilities
(OSV) database records inside the Txlog server.

## Overview

The Txlog server automatically pulls the latest CVEs directly from the Google OSV API on a scheduled interval (e.g.,
using a CRON expression). However, there may be times when you need to force an update or completely rebuild the local
vulnerability database if the cached information is outdated or misaligned.

## Option 1: Trigger a Manual Update

If you want to pull down the newest vulnerabilities without waiting for the scheduled job:

1. Log in to your Txlog **Admin** panel as an Administrator.
2. In the **Vulnerabilities** section, locate the **Run Manually Now** button.
3. Click the button. A standard confirmation prompt will appear asking if you wish to proceed.
4. Confirm the action. The server will launch a background process to fetch and process the current ecosystem mappings
   against the Google OSV API.
5. You can check the server logs, or monitor the `vulnerabilities` table to see the incoming records.

## Option 2: Reset All Data and Rebuild

If you suspect data corruption, missing mapping for specific Linux environments, or you want to force the Txlog server
to repopulate all CVSS scores from zero:

1. Log in to the **Admin** panel.
2. In the **Vulnerabilities** section, click **Reset All Data & Rebuild**.
3. A critical warning prompt will appear. **Proceeding will truncate the package vulnerabilities and vulnerabilities
   tables** and reset every transaction tracking score to `0`.
4. After confirmation, the database is wiped clean and an intensive API data-fetch job starts.
5. Wait a few moments depending on the size of your asset network. Go to the `Analytics > Security` dashboard to watch
   the scores regenerate incrementally.

### What happens under the hood during a Reset?

1. **Deletion**: `package_vulnerabilities` and `vulnerabilities` tables are wiped.
2. **Transaction Reset**: Scoreboard counters (`vulns_fixed`, `vulns_introduced`, `critical_vulns_fixed`,
   `risk_score_mitigated`) are zeroed out.
3. **Fetching**: The underlying Go worker groups packages by their exact OS ecosystem (e.g., _AlmaLinux:9_, _Rocky
   Linux:9_, or _Red Hat:enterprise_linux:9::baseos_) and performs bulk REST API queries.
4. **Scoring Fallback**: The server extracts CVSS scores intrinsically (e.g., translating "Important" to `8.0`).
5. **Re-scoring**: It re-evaluates all historical package installations to map mitigating actions accurately back to
   your dashboard.

## How Vulnerability Counts Work

### The Badges

On the asset details page, up to two badges appear next to each transaction ID: a green one with the number of
vulnerabilities the transaction **fixed**, and a red one with the number it **introduced**.

### Counting Logic

Each vulnerability (ALSA/RHSA/RLSA/CVE) is counted **once**, regardless of how many packages it affects. For example, if
advisory `ALSA-2025:23279` (AlmaLinux) or `RHSA-2025:23279` (Red Hat) affects five kernel sub-packages (`kernel`,
`kernel-core`, `kernel-modules`, `kernel-modules-core`, `kernel-modules-extra`), it is counted as **1 vulnerability**,
not 5.

An advisory that affects both a build the transaction removed and a build it installed did not change, so it counts as
neither fixed nor introduced:

| Column                 | Counts                                                                          |
| ---------------------- | ------------------------------------------------------------------------------- |
| `vulns_fixed`          | Advisories that affect a removed build and no installed one.                    |
| `vulns_introduced`     | Advisories that affect an installed build and no removed one.                   |
| `critical_vulns_fixed` | The fixed advisories with Critical severity.                                    |
| `risk_score_mitigated` | CVSS scores of the fixed advisories minus those of the introduced ones.         |

"Removed" includes the old build of an upgrade or downgrade and a package made obsolete by another. "Installed" includes
the new build of an upgrade or downgrade, and reinstalls.

### Severity Classification

Severity levels (Critical, High, Medium, Low) are inferred from the vulnerability metadata provided by the
[OSV database](https://osv.dev). When the OSV API does not provide an explicit severity, the server attempts to infer it
from keywords in the vulnerability summary and details fields.

### Viewing Vulnerability Details

On the asset details page, each transaction row has a split button. The main "Details" button shows the transaction
packages, while the dropdown arrow reveals a "Vulnerabilities" option that opens a dedicated modal listing every CVE
associated with the transaction, including its severity, the affected package, and whether it was fixed or introduced.
The "Vulnerabilities" option is disabled for transactions that have no associated vulnerability data.

## Check a CVE Across the Fleet

On **Analytics > Security & Mitigations**, enter a CVE in the **CVE Exposure** card. The same data is available from
`GET /v1/vulnerabilities/{cve}/assets`. Every active asset is listed with one status:

| Status         | Meaning                                                                                  |
| -------------- | ---------------------------------------------------------------------------------------- |
| Vulnerable     | An affected package build is still installed. The builds are listed.                     |
| Not vulnerable | An affected build was installed and is gone. The date is when the last one was removed.  |
| Unknown        | The operating system has no OSV ecosystem, so the asset cannot be evaluated.             |
| Not affected   | No affected build was ever recorded for this asset.                                      |

**Not affected** only reflects what reached the DNF history. A package that was installed outside of it, for example
one baked into a machine image, is not visible to Txlog.

The CVE is matched through the `upstream` field of the OSV advisories (`ALSA`, `RLSA`, `RHSA`), which the OSV update job
stores. After upgrading to a version with this feature, run the OSV update once (Option 1 above). Until then, every
lookup reports that no advisory covers the CVE.
