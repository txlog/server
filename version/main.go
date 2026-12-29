package version

import "sync/atomic"

// Version is this build's version (CalVer, YY.0M.PATCH), set at link time.
var Version = "0.0-dev"

var latest atomic.Value

// SetLatest records the newest released version.
func SetLatest(v string) { latest.Store(v) }

// Latest returns the newest released version, or "" until it is known.
func Latest() string {
	v, _ := latest.Load().(string)
	return v
}
