package models

// AssetTopologyJoins classifies each row of assets aliased "a". It adds:
//
//   - tp: the first topology pattern, in display order, the hostname matches
//     (tp.matched is NULL when none does) and its :seq capture, tp.seq
//   - env, svc: the environment and service whose value, or one of its
//     '|'-separated parts, appears in the hostname, longest part first
//
// AssetPod gives the pod the asset belongs to.
const AssetTopologyJoins = `
	LEFT JOIN LATERAL (
		SELECT TRUE AS matched,
		       (regexp_match(a.hostname, compiled_pattern))[seq_group_index] AS seq
		FROM topology_patterns
		WHERE a.hostname ~ compiled_pattern
		ORDER BY display_order, id
		LIMIT 1
	) tp ON true
	LEFT JOIN LATERAL (
		SELECT en.match_value, en.name
		FROM environment_names en, unnest(string_to_array(en.match_value, '|')) AS part
		WHERE a.hostname ILIKE '%' || part || '%'
		ORDER BY length(part) DESC
		LIMIT 1
	) env ON true
	LEFT JOIN LATERAL (
		SELECT sn.match_value, sn.name
		FROM service_names sn, unnest(string_to_array(sn.match_value, '|')) AS part
		WHERE a.hostname ILIKE '%' || part || '%'
		ORDER BY length(part) DESC
		LIMIT 1
	) svc ON true`

// AssetPod is the pod of an asset classified by AssetTopologyJoins: the :seq
// capture, "Default" for a pattern without one, and NULL when no pattern
// matches the hostname.
const AssetPod = `CASE WHEN tp.matched THEN COALESCE(NULLIF(tp.seq, ''), 'Default') END`
