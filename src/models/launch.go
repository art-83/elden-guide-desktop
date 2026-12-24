package models

type GameLaunch struct {
	Status    string `json:"status"`
	ModLoaded bool   `json:"modLoaded"`
}

const (
	LaunchUnavailable = "unavailable"
	LaunchDirectory   = "needs_directory"
	LaunchIdle        = "idle"
	LaunchStarting    = "starting"
	LaunchStopping    = "stopping"
	LaunchRunning     = "running"
	LaunchExternal    = "external"
	LaunchFailed      = "failed"
)

type GameActivity struct {
	Running     bool   `json:"running"`
	ModLoaded   bool   `json:"modLoaded"`
	WorldStatus string `json:"worldStatus" jsonschema:"active when a loaded character is confirmed. inactive when closed or no character is loaded. unknown when live state cannot be verified."`
}
