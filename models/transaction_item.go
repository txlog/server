package models

type TransactionItem struct {
	Action   string `json:"action"`
	Name     string `json:"name"`
	Version  string `json:"version"`
	Release  string `json:"release"`
	Epoch    string `json:"epoch"`
	Arch     string `json:"arch"`
	Repo     string `json:"repo"`
	FromRepo string `json:"from_repo,omitempty"`
}

// Transaction item actions, as the agent records them, that put a build on
// the machine or take one off it. Any other action (such as "Reason Change")
// names a build without installing or removing it.
const (
	InstallActions = `('Install', 'Upgrade', 'Downgrade', 'Reinstall', 'installed', 'upgrade')`
	RemoveActions  = `('Removed', 'Upgraded', 'Downgraded', 'Obsoleted', 'removed')`
)

// ChangeActions is every action in InstallActions or RemoveActions.
var ChangeActions = InstallActions[:len(InstallActions)-1] + ", " + RemoveActions[1:]
