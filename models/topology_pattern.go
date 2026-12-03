package models

// TopologyPattern represents a hostname template used to classify assets
// into environments, services, and pods.
// Users define templates using :env, :svc, :seq tags (e.g. ":env-dc01-:svc-db:seq").
// The server compiles these to PostgreSQL-compatible regex patterns.
type TopologyPattern struct {
	ID              int
	Template        string
	CompiledPattern string
	SeqGroupIndex   *int // capture group of :seq, nil without one
	DisplayOrder    int
}
