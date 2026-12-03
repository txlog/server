package controllers

import (
	"database/sql"
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/txlog/server/models"
	"github.com/txlog/server/vulnerabilities"
)

// GetPackagesIndex lists packages, 100 per page, from mv_package_listing,
// which the scheduler refreshes every five minutes. ?search matches the
// package name, with * as a wildcard.
func GetPackagesIndex(database *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		search := c.Query("search")
		const limit = 100
		page := pageParam(c)
		offset := (page - 1) * limit

		query := `
			SELECT package, version, release, arch, repo, other_versions_count, machine_count,
			       COUNT(*) OVER()
			FROM mv_package_listing
			WHERE $3 = '' OR package ILIKE $3
			ORDER BY package
			LIMIT $1 OFFSET $2`
		pattern := ""
		if search != "" {
			pattern = likePattern(search)
		}
		rows, err := database.QueryContext(c.Request.Context(), query, limit, offset, pattern)
		if err != nil {
			renderError(c, http.StatusInternalServerError, err)
			return
		}
		defer rows.Close()

		var total int
		packageNames := []models.PackageListing{}
		for rows.Next() {
			var p models.PackageListing
			if err := rows.Scan(&p.Package, &p.Version, &p.Release, &p.Arch, &p.Repo, &p.TotalVersions, &p.MachineCount, &total); err != nil {
				renderError(c, http.StatusInternalServerError, err)
				return
			}
			packageNames = append(packageNames, p)
		}
		if err := rows.Err(); err != nil {
			renderError(c, http.StatusInternalServerError, err)
			return
		}

		// A page past the end has no rows to carry the total.
		if len(packageNames) == 0 && offset > 0 {
			if err := database.QueryRowContext(c.Request.Context(),
				`SELECT COUNT(*) FROM mv_package_listing WHERE $1 = '' OR package ILIKE $1`, pattern).Scan(&total); err != nil {
				renderError(c, http.StatusInternalServerError, err)
				return
			}
		}

		render(c, "packages.html", gin.H{
			"title":        "Packages",
			"packageNames": packageNames,
			"page":         page,
			"totalPages":   (total + limit - 1) / limit,
			"totalRecords": total,
			"limit":        limit,
			"offset":       offset,
			"search":       search,
		})
	}
}

func GetPackageByName(database *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		name := c.Param("name")
		query := `
      SELECT
        ti.package,
        ti.version,
        ti.release,
        ti.arch,
        ti.repo,
        MAX(COALESCE(t.end_time, t.begin_time, a.first_seen)) AS last_seen,
        COALESCE(string_agg(DISTINCT pv.vulnerability_id, ','), '') AS vulns
      FROM
        public.transaction_items AS ti
      JOIN
        public.transactions AS t ON ti.transaction_id = t.transaction_id AND ti.machine_id = t.machine_id
      JOIN
        public.assets AS a ON t.machine_id = a.machine_id AND t.hostname = a.hostname
      LEFT JOIN
        public.package_vulnerabilities AS pv ON ` + vulnerabilities.ItemAdvisory + `
      WHERE
        ti.package = $1
      AND ti.repo != '@System'
      GROUP BY
        ti.package,
        ti.version,
        ti.release,
        ti.arch,
        ti.repo
      ORDER BY
        version_sort_key(ti.version) DESC,
        version_sort_key(ti.release) DESC;
    `
		rows, err := database.QueryContext(c.Request.Context(), query, name)

		if err != nil {
			renderError(c, http.StatusInternalServerError, err)
			return
		}
		defer rows.Close()

		packageNames := []models.PackageListing{}
		for rows.Next() {
			var packageName models.PackageListing
			var vulns string
			err := rows.Scan(
				&packageName.Package,
				&packageName.Version,
				&packageName.Release,
				&packageName.Arch,
				&packageName.Repo,
				&packageName.LastSeen,
				&vulns,
			)
			if err != nil {
				renderError(c, http.StatusInternalServerError, err)
				return
			}
			if vulns != "" {
				packageName.Vulnerabilities = strings.Split(vulns, ",")
			}
			packageNames = append(packageNames, packageName)
		}
		if err := rows.Err(); err != nil {
			renderError(c, http.StatusInternalServerError, err)
			return
		}

		if len(packageNames) == 0 {
			Get404(c)
			return
		}

		var archList, repoList []string
		for _, p := range packageNames {
			if !slices.Contains(archList, p.Arch) {
				archList = append(archList, p.Arch)
			}
			if !slices.Contains(repoList, p.Repo) {
				repoList = append(repoList, p.Repo)
			}
		}

		render(c, "package_name.html", gin.H{
			"packages": packageNames,
			"archList": archList,
			"repoList": repoList,
			"name":     name,
		})
	}
}
