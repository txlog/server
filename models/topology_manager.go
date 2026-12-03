package models

import (
	"database/sql"
	"fmt"
	"log/slog"
	"regexp"
	"strings"

	"github.com/lib/pq"
)

// TopologyManager provides CRUD operations for topology configuration:
// patterns (hostname templates), environment names, and service names.
// It also handles compilation of user-friendly templates into PostgreSQL
// regex patterns.
type TopologyManager struct {
	db *sql.DB
}

// NewTopologyManager returns a new TopologyManager backed by the given DB.
func NewTopologyManager(db *sql.DB) *TopologyManager {
	return &TopologyManager{db: db}
}

// CompilationResult is a template compiled into an anchored PostgreSQL regex
// and the capture group of its :seq tag, if any.
type CompilationResult struct {
	CompiledPattern string
	SeqGroupIndex   *int
}

var tagRegex = regexp.MustCompile(`:env|:svc|:seq|:any`)

// CompileTemplate compiles a hostname template against the environment and
// service values currently configured.
func (tm *TopologyManager) CompileTemplate(template string) (*CompilationResult, error) {
	envVals, svcVals, err := tm.knownValues()
	if err != nil {
		return nil, err
	}
	return compileTemplate(template, envVals, svcVals)
}

// knownValues returns every configured environment and service value,
// regex-quoted, longest first.
func (tm *TopologyManager) knownValues() (envVals, svcVals []string, err error) {
	load := func(table string) ([]string, error) {
		rows, err := tm.db.Query(`SELECT match_value FROM ` + table + ` ORDER BY length(match_value) DESC`)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		var vals []string
		for rows.Next() {
			var v string
			if err := rows.Scan(&v); err != nil {
				return nil, err
			}
			for part := range strings.SplitSeq(v, "|") {
				if part != "" {
					vals = append(vals, regexp.QuoteMeta(part))
				}
			}
		}
		return vals, rows.Err()
	}
	if envVals, err = load("environment_names"); err != nil {
		return nil, nil, err
	}
	svcVals, err = load("service_names")
	return envVals, svcVals, err
}

// compileTemplate converts a hostname template into an anchored regex. Literal
// text matches exactly; the tags become:
//
//   - :env, :svc  a capture that prefers a known value (envVals, svcVals) and
//     otherwise takes as little as possible
//   - :seq        a capture of a whole number
//   - :any        anything, uncaptured; greedy before :seq, so :seq gets the
//     last number in the hostname
func compileTemplate(template string, envVals, svcVals []string) (*CompilationResult, error) {
	if !strings.Contains(template, ":env") && !strings.Contains(template, ":svc") && !strings.Contains(template, ":seq") {
		return nil, fmt.Errorf("template must contain at least one tag (:env, :svc or :seq), got: %q", template)
	}

	known := func(vals []string) string {
		if len(vals) == 0 {
			return `(.+?)`
		}
		return `((?:` + strings.Join(vals, "|") + `)|.+?)`
	}

	res := &CompilationResult{}
	var b strings.Builder
	b.WriteString("^")
	groups := 0
	last := 0
	matches := tagRegex.FindAllStringIndex(template, -1)
	for i, loc := range matches {
		b.WriteString(regexp.QuoteMeta(template[last:loc[0]]))
		last = loc[1]

		tag := template[loc[0]:loc[1]]
		if tag == ":any" {
			if i+1 < len(matches) && template[matches[i+1][0]:matches[i+1][1]] == ":seq" {
				b.WriteString(`.*`)
			} else {
				b.WriteString(`.*?`)
			}
			continue
		}

		groups++
		idx := groups
		switch tag {
		case ":env":
			b.WriteString(known(envVals))
		case ":svc":
			b.WriteString(known(svcVals))
		case ":seq":
			b.WriteString(`(?<!\d)(\d+)`)
			res.SeqGroupIndex = &idx
		}
	}
	b.WriteString(regexp.QuoteMeta(template[last:]))
	b.WriteString("$")
	res.CompiledPattern = b.String()
	return res, nil
}

// validatePattern checks that PostgreSQL accepts the regex.
func (tm *TopologyManager) validatePattern(pattern string) error {
	var ok bool
	err := tm.db.QueryRow(`SELECT '' ~ $1`, pattern).Scan(&ok)
	if err != nil {
		return fmt.Errorf("invalid pattern %q: %w", pattern, err)
	}
	return nil
}

// ListPatterns returns all topology patterns ordered by display_order.
func (tm *TopologyManager) ListPatterns() ([]TopologyPattern, error) {
	rows, err := tm.db.Query(`
		SELECT id, template, compiled_pattern,
		       seq_group_index, display_order
		FROM topology_patterns
		ORDER BY display_order, id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var patterns []TopologyPattern
	for rows.Next() {
		var p TopologyPattern
		if err := rows.Scan(&p.ID, &p.Template, &p.CompiledPattern,
			&p.SeqGroupIndex, &p.DisplayOrder); err != nil {
			return nil, err
		}
		patterns = append(patterns, p)
	}
	return patterns, rows.Err()
}

// CreatePattern compiles the template and stores it.
func (tm *TopologyManager) CreatePattern(template string, displayOrder int) error {
	res, err := tm.CompileTemplate(template)
	if err != nil {
		return err
	}
	if err := tm.validatePattern(res.CompiledPattern); err != nil {
		return err
	}
	_, err = tm.db.Exec(`
		INSERT INTO topology_patterns (template, compiled_pattern, seq_group_index, display_order)
		VALUES ($1, $2, $3, $4)`, template, res.CompiledPattern, res.SeqGroupIndex, displayOrder)
	return err
}

// UpdatePattern recompiles and updates an existing topology_pattern row.
func (tm *TopologyManager) UpdatePattern(id int, template string, displayOrder int) error {
	res, err := tm.CompileTemplate(template)
	if err != nil {
		return err
	}
	if err := tm.validatePattern(res.CompiledPattern); err != nil {
		return err
	}

	_, err = tm.db.Exec(`
		UPDATE topology_patterns
		SET template = $1, compiled_pattern = $2, seq_group_index = $3, display_order = $4
		WHERE id = $5
	`, template, res.CompiledPattern, res.SeqGroupIndex, displayOrder, id)
	return err
}

// DeletePattern removes a topology_pattern row by ID.
func (tm *TopologyManager) DeletePattern(id int) error {
	_, err := tm.db.Exec(`DELETE FROM topology_patterns WHERE id = $1`, id)
	return err
}

// ListEnvironmentNames returns all environment name mappings ordered by display_order.
func (tm *TopologyManager) ListEnvironmentNames() ([]EnvironmentName, error) {
	rows, err := tm.db.Query(`
		SELECT id, match_value, name
		FROM environment_names
		ORDER BY name, id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var envs []EnvironmentName
	for rows.Next() {
		var e EnvironmentName
		if err := rows.Scan(&e.ID, &e.MatchValue, &e.Name); err != nil {
			return nil, err
		}
		envs = append(envs, e)
	}
	return envs, rows.Err()
}

// CreateEnvironmentName inserts a new environment name mapping.
func (tm *TopologyManager) CreateEnvironmentName(matchValue, name string) (*EnvironmentName, error) {
	var e EnvironmentName
	err := tm.db.QueryRow(`
		INSERT INTO environment_names (match_value, name)
		VALUES ($1, $2)
		RETURNING id, match_value, name
	`, matchValue, name).Scan(&e.ID, &e.MatchValue, &e.Name)
	if err != nil {
		return nil, err
	}
	return &e, tm.recompile()
}

// DeleteEnvironmentName removes an environment name mapping by ID.
func (tm *TopologyManager) DeleteEnvironmentName(id int) error {
	_, err := tm.db.Exec(`DELETE FROM environment_names WHERE id = $1`, id)
	if err != nil {
		return err
	}
	return tm.recompile()
}

// ListServiceNames returns all service name mappings ordered by display_order.
func (tm *TopologyManager) ListServiceNames() ([]ServiceName, error) {
	rows, err := tm.db.Query(`
		SELECT s.id, s.match_value, s.name, s.has_pods,
		       COALESCE(ARRAY_AGG(e.id   ORDER BY e.name) FILTER (WHERE e.id IS NOT NULL), '{}'),
		       COALESCE(ARRAY_AGG(e.name ORDER BY e.name) FILTER (WHERE e.id IS NOT NULL), '{}')
		FROM service_names s
		LEFT JOIN service_environments se ON se.service_name_id = s.id
		LEFT JOIN environment_names   e  ON e.id = se.environment_name_id
		GROUP BY s.id
		ORDER BY s.name, s.id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var svcs []ServiceName
	for rows.Next() {
		var s ServiceName
		if err := rows.Scan(&s.ID, &s.MatchValue, &s.Name, &s.HasPods,
			pq.Array(&s.EnvironmentIDs), pq.Array(&s.EnvironmentNames)); err != nil {
			return nil, err
		}
		svcs = append(svcs, s)
	}
	return svcs, rows.Err()
}

// setServiceEnvironments replaces the environment associations of a service.
func setServiceEnvironments(tx *sql.Tx, serviceID int, envIDs []int) error {
	if _, err := tx.Exec(`DELETE FROM service_environments WHERE service_name_id = $1`, serviceID); err != nil {
		return err
	}
	for _, envID := range envIDs {
		if _, err := tx.Exec(`
			INSERT INTO service_environments (service_name_id, environment_name_id)
			VALUES ($1, $2) ON CONFLICT DO NOTHING
		`, serviceID, envID); err != nil {
			return err
		}
	}
	return nil
}

// CreateServiceName inserts a new service name mapping.
func (tm *TopologyManager) CreateServiceName(matchValue, name string, hasPods bool, envIDs []int) (*ServiceName, error) {
	tx, err := tm.db.Begin()
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var s ServiceName
	err = tx.QueryRow(`
		INSERT INTO service_names (match_value, name, has_pods)
		VALUES ($1, $2, $3)
		RETURNING id, match_value, name, has_pods
	`, matchValue, name, hasPods).Scan(&s.ID, &s.MatchValue, &s.Name, &s.HasPods)
	if err != nil {
		return nil, err
	}
	if err := setServiceEnvironments(tx, s.ID, envIDs); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &s, tm.recompile()
}

// UpdateServiceName updates an existing service name mapping.
func (tm *TopologyManager) UpdateServiceName(id int, matchValue, name string, hasPods bool, envIDs []int) error {
	tx, err := tm.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`
		UPDATE service_names
		SET match_value = $1, name = $2, has_pods = $3
		WHERE id = $4
	`, matchValue, name, hasPods, id); err != nil {
		return err
	}
	if err := setServiceEnvironments(tx, id, envIDs); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return tm.recompile()
}

// DeleteServiceName removes a service name mapping by ID.
func (tm *TopologyManager) DeleteServiceName(id int) error {
	_, err := tm.db.Exec(`DELETE FROM service_names WHERE id = $1`, id)
	if err != nil {
		return err
	}
	return tm.recompile()
}

// PreviewPattern returns up to 20 active hostnames the compiled regex
// matches.
func (tm *TopologyManager) PreviewPattern(compiledPattern string) ([]string, error) {
	return tm.hostnames(`
		SELECT hostname
		FROM assets
		WHERE is_active = TRUE
		  AND hostname ~ $1
		ORDER BY hostname
		LIMIT 20
	`, compiledPattern)
}

// PreviewMatchValue returns up to 20 active hostnames that some topology
// pattern matches and that contain one of the '|'-separated parts of
// matchValue.
func (tm *TopologyManager) PreviewMatchValue(matchValue string) ([]string, error) {
	return tm.hostnames(`
		SELECT a.hostname
		FROM assets a
		WHERE a.is_active = TRUE
		  AND EXISTS (
			  SELECT 1 FROM unnest(string_to_array($1, '|')) AS part
			  WHERE a.hostname ILIKE '%' || part || '%'
		  )
		  AND EXISTS (
			  SELECT 1 FROM topology_patterns tp
			  WHERE a.hostname ~ tp.compiled_pattern
		  )
		ORDER BY a.hostname
		LIMIT 20
	`, matchValue)
}

func (tm *TopologyManager) hostnames(query string, args ...any) ([]string, error) {
	rows, err := tm.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var hostnames []string
	for rows.Next() {
		var h string
		if err := rows.Scan(&h); err != nil {
			return nil, err
		}
		hostnames = append(hostnames, h)
	}
	return hostnames, rows.Err()
}

// SyncCompiledPatterns recompiles every stored template and stores the regexes
// that changed, which happens when the configured values or the compiler
// itself change. It returns how many patterns it updated.
func (tm *TopologyManager) SyncCompiledPatterns() (int, error) {
	envVals, svcVals, err := tm.knownValues()
	if err != nil {
		return 0, err
	}
	patterns, err := tm.ListPatterns()
	if err != nil {
		return 0, err
	}

	updated := 0
	for _, p := range patterns {
		res, err := compileTemplate(p.Template, envVals, svcVals)
		if err != nil {
			slog.Warn(fmt.Sprintf("Topology: pattern %d (%q) no longer compiles: %v", p.ID, p.Template, err))
			continue
		}
		if res.CompiledPattern == p.CompiledPattern {
			continue
		}
		_, err = tm.db.Exec(`
			UPDATE topology_patterns SET compiled_pattern = $1, seq_group_index = $2 WHERE id = $3`,
			res.CompiledPattern, res.SeqGroupIndex, p.ID)
		if err != nil {
			return updated, err
		}
		updated++
	}
	return updated, nil
}

// recompile brings the stored patterns up to date after the environment or
// service values they prefer changed.
func (tm *TopologyManager) recompile() error {
	if _, err := tm.SyncCompiledPatterns(); err != nil {
		return fmt.Errorf("saved, but recompiling the topology patterns failed: %w", err)
	}
	return nil
}
