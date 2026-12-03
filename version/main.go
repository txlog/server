package version

import "sync/atomic"

// SemVer is this build's version, set at link time.
var SemVer = "0.0-dev"

var latest atomic.Value

// SetLatest records the newest released version.
func SetLatest(v string) { latest.Store(v) }

// Latest returns the newest released version, or "" until it is known.
func Latest() string {
	v, _ := latest.Load().(string)
	return v
}
