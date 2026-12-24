package models

const (
	AssistantReady     = "ready"
	AssistantMissing   = "missing"
	AssistantSignedOut = "signed_out"
	AssistantFailed    = "failed"
)

// AssistantCheck is the result of running a voice provider's command line tool.
type AssistantCheck struct {
	Status  string `json:"status"`
	Version string `json:"version,omitempty"`
}

// SetupState lists what the app found without starting other programs.
type SetupState struct {
	Platform string `json:"platform"`
	// Beacons is false when the executable was built without the beacon library.
	Beacons  bool `json:"beacons"`
	Launcher bool `json:"launcher"`
	Game     bool `json:"game"`
	// LauncherSize is the download size in bytes, or zero without a release for this system.
	LauncherSize int64 `json:"launcherSize"`
	Audio        bool  `json:"audio"`
}

type SetupProgress struct {
	Running bool  `json:"running"`
	Done    int64 `json:"done"`
	Total   int64 `json:"total"`
}
