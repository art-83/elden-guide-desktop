package launcher

import "embed"

// The library is built by make beacon-mod. Launching is unavailable without it.
//
//go:embed all:embedded
var embedded embed.FS

func embeddedLibrary() []byte {
	data, _ := embedded.ReadFile("embedded/" + library)
	return data
}
