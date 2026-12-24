package environment

type WikiSettings struct {
	ImageDownloads bool
	AdaptiveText   bool
	AdaptiveVoice  bool
	PersistentChat bool
}

func (m *EnvManager) WikiSettings() WikiSettings {
	return WikiSettings{
		AdaptiveText:   m.Get("WIKI_SEARCH_MODE") != "hybrid",
		AdaptiveVoice:  m.Get("WIKI_VOICE_SEARCH_MODE") == "adaptive",
		PersistentChat: m.Get("WIKI_CODEX_TRANSPORT") != "exec",
		ImageDownloads: m.Get("WIKI_IMAGE_DOWNLOADS") != "off",
	}
}
