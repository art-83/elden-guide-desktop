package backend_test

import (
	"strings"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/core/environment"
)

func TestWikiSettings(t *testing.T) {
	defaults := environment.WikiSettings{AdaptiveText: true, PersistentChat: true, ImageDownloads: true}
	for _, tc := range []struct {
		config string
		want   environment.WikiSettings
	}{
		{"", defaults},
		{"WIKI_SEARCH_MODE=adaptive\nWIKI_VOICE_SEARCH_MODE=hybrid\nWIKI_CODEX_TRANSPORT=server", defaults},
		{"WIKI_SEARCH_MODE=hybrid\nWIKI_VOICE_SEARCH_MODE=adaptive\nWIKI_CODEX_TRANSPORT=exec", environment.WikiSettings{AdaptiveVoice: true, ImageDownloads: true}},
		{"WIKI_CODEX_TRANSPORT=exec", environment.WikiSettings{AdaptiveText: true, ImageDownloads: true}},
		{"WIKI_IMAGE_DOWNLOADS=off", environment.WikiSettings{AdaptiveText: true, PersistentChat: true}},
	} {
		var env environment.EnvManager
		if err := env.LoadFrom(strings.NewReader(tc.config)); err != nil {
			t.Fatal(err)
		}
		if got := env.WikiSettings(); got != tc.want {
			t.Fatalf("got %+v, want %+v", got, tc.want)
		}
	}
}
