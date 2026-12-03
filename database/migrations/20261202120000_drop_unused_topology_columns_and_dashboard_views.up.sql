DROP MATERIALIZED VIEW IF EXISTS mv_dashboard_os_stats;
DROP MATERIALIZED VIEW IF EXISTS mv_dashboard_agent_stats;
DROP MATERIALIZED VIEW IF EXISTS mv_dashboard_most_updated;

ALTER TABLE topology_patterns
  DROP COLUMN IF EXISTS tag_positions,
  DROP COLUMN IF EXISTS env_group_index,
  DROP COLUMN IF EXISTS svc_group_index;
