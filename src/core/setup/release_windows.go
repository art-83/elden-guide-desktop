package setup

// Me3 is the pinned release. Update the address, size and digest together.
func Me3() Release {
	return Release{
		URL:    "https://github.com/garyttierney/me3/releases/download/v0.14.0/me3-windows-amd64.zip",
		Size:   7598225,
		SHA256: "9b8f07c83a6afb97c1e5d6c31cd61090eec284b35c37ec98f3d61a7bcc632b52",
		Files: []string{
			"LICENSE-APACHE", "LICENSE-MIT",
			"bin/me3_mod_host.dll", "bin/me3-launcher.exe", "bin/me3.exe",
		},
	}
}
