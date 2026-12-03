# How to Manage OSV Vulnerabilities

This guide shows how an administrator can update the Open Source Vulnerabilities (OSV) data, or build it again from
zero.

The server gets new vulnerabilities from the OSV API of Google on a schedule (`CRON_OSV_EXPRESSION`). Use this guide if
you do not want to wait for the schedule, or if the data is incorrect.

## Option 1: Update the Data

1. Open the **Admin Panel** (`/admin`).
2. Open the **Vulnerabilities** section.
3. Click **Run Manually Now**.
4. Accept the confirmation message.

The update runs in the background. The server log shows its progress.

## Option 2: Delete All Data and Build It Again

Use this option if the data is damaged, or if vulnerabilities of an operating system are missing.

> [!CAUTION]
> This operation deletes all the data in the `vulnerabilities` and `package_vulnerabilities` tables. It also sets the
> vulnerability counts of each transaction to `0`.

1. Open the **Admin Panel** (`/admin`).
2. Open the **Vulnerabilities** section.
3. Click **Reset All Data & Rebuild**.
4. Accept the confirmation message.

The server then does these steps in the background:

1. It gets the advisories of all the packages again.
2. It calculates the counts of each transaction again.

The duration depends on the number of assets. To see the new counts, open **Analytics** > **Security & Mitigations**.

For the details, see [OSV Integration](../explanation/osv-integration.md).

## How Vulnerability Counts Work

### The Badges

The asset page can show two badges adjacent to each transaction ID:

- **Green**: the number of vulnerabilities that the transaction **fixed**.
- **Red**: the number of vulnerabilities that the transaction **introduced**.

### How the Server Counts

The server counts each advisory (ALSA, RHSA, RLSA or CVE) **one time**, for any number of packages. For example,
`ALSA-2025:23279` affects five kernel packages (`kernel`, `kernel-core`, `kernel-modules`, `kernel-modules-core` and
`kernel-modules-extra`). The count is **1**, not 5.

An advisory can affect a removed build and also an installed build. The transaction did not change the exposure to this
advisory. As a result, the server does not count it as fixed or as introduced.

| Column                 | Value                                                                            |
| ---------------------- | -------------------------------------------------------------------------------- |
| `vulns_fixed`          | The advisories that affect a removed build and no installed build.               |
| `vulns_introduced`     | The advisories that affect an installed build and no removed build.              |
| `critical_vulns_fixed` | The fixed advisories with Critical severity.                                     |
| `risk_score_mitigated` | The CVSS scores of the fixed advisories minus the scores of the introduced ones. |

- **Removed builds** include the old build of an upgrade or downgrade, and a package that a different package made
  obsolete.
- **Installed builds** include the new build of an upgrade or downgrade, and a build that DNF installed again.

### Severity

The severity (Critical, High, Medium or Low) comes from the [OSV database](https://osv.dev). If OSV does not give a
severity, the server looks for it in the text of the advisory.

### See the Vulnerabilities of a Transaction

1. Open the page of the asset.
2. Click the arrow adjacent to the **Details** button of the transaction.
3. Click **Vulnerabilities**.

The window shows each advisory, its severity and the affected package. It also shows if the transaction fixed or
introduced the advisory. If the transaction has no vulnerability data, you cannot click **Vulnerabilities**.

## Find the Assets That a CVE Affects

1. Open **Analytics** > **Security & Mitigations**.
2. Enter the CVE in the **CVE Exposure** card.

You can get the same data from `GET /v1/vulnerabilities/{cve}/assets`. The result shows each active asset with one
status:

| Status         | Meaning                                                                                     |
| -------------- | ------------------------------------------------------------------------------------------- |
| Vulnerable     | The asset has an affected build. The result shows the builds.                               |
| Not vulnerable | The asset had an affected build, but not now. The date shows when the last one was removed. |
| Unknown        | The operating system has no OSV ecosystem. The server cannot calculate the status.          |
| Not affected   | The server has no record of an affected build on this asset.                                |

**Not affected** uses only the DNF history. Txlog cannot see a package that is not in that history (for example, a
package that is part of a machine image).

The server finds the CVE in the `upstream` field of the OSV advisories (`ALSA`, `RLSA` and `RHSA`). If you upgraded from
a version without this function, do an update (Option 1). Until then, the result shows that no advisory covers the CVE.
