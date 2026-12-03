ALTER TABLE topology_patterns
  ADD COLUMN IF NOT EXISTS tag_positions JSONB NOT NULL DEFAULT '[]',
  ADD COLUMN IF NOT EXISTS env_group_index INT,
  ADD COLUMN IF NOT EXISTS svc_group_index INT;

-- OS distribution stats
CREATE MATERIALIZED VIEW IF NOT EXISTS mv_dashboard_os_stats AS
SELECT os, COUNT(DISTINCT hostname) AS num_machines
FROM assets
WHERE is_active = TRUE AND os IS NOT NULL
GROUP BY os
ORDER BY num_machines DESC;

CREATE UNIQUE INDEX IF NOT EXISTS idx_mv_dashboard_os_stats ON mv_dashboard_os_stats (os);

-- Agent version distribution stats
CREATE MATERIALIZED VIEW IF NOT EXISTS mv_dashboard_agent_stats AS
SELECT agent_version, COUNT(DISTINCT hostname) AS num_machines
FROM assets
WHERE is_active = TRUE AND agent_version IS NOT NULL
GROUP BY agent_version
ORDER BY num_machines DESC;

CREATE UNIQUE INDEX IF NOT EXISTS idx_mv_dashboard_agent_stats ON mv_dashboard_agent_stats (agent_version);

-- Most updated packages in last 30 days
CREATE MATERIALIZED VIEW IF NOT EXISTS mv_dashboard_most_updated AS
SELECT
    ti.package,
    COUNT(*) AS total_updates,
    COUNT(DISTINCT t.hostname) AS distinct_hosts_updated
FROM public.transaction_items AS ti
JOIN public.transactions AS t ON ti.transaction_id = t.transaction_id AND ti.machine_id = t.machine_id
WHERE ti.action = 'Upgrade'
    AND t.end_time >= NOW() - INTERVAL '30 days'
    AND EXISTS (
        SELECT 1 FROM public.assets a WHERE a.hostname = t.hostname AND a.is_active = TRUE
    )
GROUP BY ti.package
ORDER BY total_updates DESC
LIMIT 10;

CREATE UNIQUE INDEX IF NOT EXISTS idx_mv_dashboard_most_updated ON mv_dashboard_most_updated (package);
