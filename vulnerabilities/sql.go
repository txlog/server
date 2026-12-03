// Package vulnerabilities keeps the fleet's OSV data: it fetches advisories for
// every installed build, stores them, scores each transaction by what it fixed
// or introduced, and says which OSV ecosystem an operating system belongs to.
package vulnerabilities

import "strings"

const ecosystemSQL = `(CASE
	WHEN {os} ILIKE '%AlmaLinux%' THEN 'AlmaLinux:' || SUBSTRING({os} FROM '[0-9]+')
	WHEN {os} ILIKE '%Rocky%' THEN 'Rocky Linux:' || SUBSTRING({os} FROM '[0-9]+')
	WHEN {os} ILIKE '%Red Hat%' OR {os} ILIKE '%RHEL%' OR {os} ILIKE '%CentOS%' OR {os} ILIKE '%Oracle%'
		THEN 'Red Hat:enterprise_linux:' || SUBSTRING({os} FROM '[0-9]+')
END)`

// redHatEcosystem starts every ecosystem whose OSV name also carries the
// repository channel, as in "Red Hat:enterprise_linux:9::appstream".
const redHatEcosystem = "Red Hat:enterprise_linux:"

// Ecosystem returns a SQL expression giving the OSV ecosystem of the
// operating system in column os, such as "AlmaLinux:9", or NULL for an
// operating system OSV has no data for. Red Hat-family ecosystems stop before
// the repository channel.
func Ecosystem(os string) string {
	return strings.ReplaceAll(ecosystemSQL, "{os}", os)
}

// ItemAdvisory is the join condition between a package_vulnerabilities row
// "pv" and the transaction_items row "ti" of an asset "a": the advisory covers
// that build in the ecosystem of the asset's operating system.
var ItemAdvisory = `pv.package_name = ti.package AND pv.version = ti.version
	AND pv.release = COALESCE(ti.release, '')
	AND (pv.ecosystem = ` + Ecosystem("a.os") + ` OR pv.ecosystem LIKE ` + Ecosystem("a.os") + ` || '::%')`
