package setup

// Me3 is the pinned release. Update the address, size and digest together.
func Me3() Release {
	return Release{
		URL:    "https://github.com/garyttierney/me3/releases/download/v0.14.0/me3-linux-amd64.tar.gz",
		Size:   11599276,
		SHA256: "0284fe3e7b223f3f8d7cfbd6011915f3916375e94f417dc266613a10adcfba17",
		Files: []string{
			"LICENSE-APACHE", "LICENSE-MIT",
			"bin/win64/me3-launcher.exe", "bin/win64/me3.exe", "bin/win64/me3_mod_host.dll", "bin/me3",
		},
	}
}
