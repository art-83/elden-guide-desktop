package core

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/core/ai/assistant"
	"github.com/art-83/elden-guide-desktop/src/core/ai/codex"
	"github.com/art-83/elden-guide-desktop/src/core/ai/embeddings"
	"github.com/art-83/elden-guide-desktop/src/core/ai/history"
	"github.com/art-83/elden-guide-desktop/src/core/ai/mcp"
	charactertools "github.com/art-83/elden-guide-desktop/src/core/ai/mcp/tools/characters"
	mcpconversations "github.com/art-83/elden-guide-desktop/src/core/ai/mcp/tools/conversations"
	gametools "github.com/art-83/elden-guide-desktop/src/core/ai/mcp/tools/game"
	mcpwiki "github.com/art-83/elden-guide-desktop/src/core/ai/mcp/tools/wiki"
	"github.com/art-83/elden-guide-desktop/src/core/ai/voice"
	"github.com/art-83/elden-guide-desktop/src/core/environment"
	"github.com/art-83/elden-guide-desktop/src/core/functions"
	"github.com/art-83/elden-guide-desktop/src/core/gamepath"
	"github.com/art-83/elden-guide-desktop/src/core/launcher"
	"github.com/art-83/elden-guide-desktop/src/core/savereader"
	"github.com/art-83/elden-guide-desktop/src/core/savewatcher"
	"github.com/art-83/elden-guide-desktop/src/core/setup"
	"github.com/art-83/elden-guide-desktop/src/core/wiki"
	"github.com/art-83/elden-guide-desktop/src/core/wiki/bundle"
	"github.com/art-83/elden-guide-desktop/src/core/wiki/images"
	"github.com/art-83/elden-guide-desktop/src/models"
	"github.com/art-83/elden-guide-desktop/src/services/bosses"
	"github.com/art-83/elden-guide-desktop/src/services/character"
	"github.com/art-83/elden-guide-desktop/src/services/game"
	"github.com/art-83/elden-guide-desktop/src/services/inventory"
	"github.com/art-83/elden-guide-desktop/src/services/save"
	setupservice "github.com/art-83/elden-guide-desktop/src/services/setup"
	chat "github.com/art-83/elden-guide-desktop/src/services/voice"
	wikiserver "github.com/art-83/elden-guide-desktop/src/services/wiki"
	"github.com/art-83/elden-guide-desktop/src/services/world"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type Lifecycle struct {
	images     *images.Library
	installer  *bundle.Installer
	me3        *setup.Installer
	radarDone  chan struct{}
	history    *history.Store
	tools      *sdk.Server
	assistant  *assistant.Window
	launcher   *launcher.Launcher
	server     *codex.Server
	voice      contracts.VoiceSession
	cancel     context.CancelFunc
	store      *wiki.Store
	vectors    *embeddings.VectorWorker
	watcher    *savewatcher.SaveWatcher
	env        *environment.EnvManager
	gamePath   *gamepath.Scanner
	saveReader contracts.SaveReader
	functions  *functions.FunctionInterface
}

var start = sync.OnceValues(func() (*Lifecycle, error) {
	env, err := environment.LoadOptional(".env")
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	reader := &savereader.SaveForge{}
	scanner := gamepath.NewSystemScanner()
	watcher := savewatcher.New(ctx, reader, time.Second)
	go func() {
		paths := <-scanner.Scan(ctx)
		if ctx.Err() == nil && len(paths.SaveDirectories) == 1 {
			dir := paths.SaveDirectories[0]
			watcher.WatchIfIdle(filepath.Join(dir, gamepath.SaveFilename), filepath.Join(dir, gamepath.LauncherSaveFilename))
		}
	}()
	root := wiki.Root()
	vectors := embeddings.NewVectorWorker(root)
	store := wiki.New(filepath.Join(root, "data/sqlite/wiki.sqlite"), vectors)
	installer := bundle.NewInstaller(root, store)
	settings := env.WikiSettings()
	retrieval := wikiserver.Retrieval{Index: store, Adaptive: settings.AdaptiveText}
	search := wikiserver.Search{Context: ctx, Index: retrieval}
	var responder contracts.WikiResponder = codex.Client{}
	var server *codex.Server
	if settings.PersistentChat {
		server = codex.NewServer("")
		responder = server
	}
	section := wikiserver.Section{Context: ctx, Reader: store}
	voiceSearch := wikiserver.Search{Context: ctx, Index: wikiserver.Retrieval{Index: store, Adaptive: settings.AdaptiveVoice}}
	snapshots := save.GetSnapshot{Context: ctx, Watcher: watcher, Graces: store}
	nearby := &wikiserver.Nearby{Context: ctx, Reader: store, Snapshot: snapshots}
	beacons := launcher.NewBeacons(launcher.CacheDirectory(), launcher.System())
	tools := mcp.Server(store, beacons, snapshots, store)
	bossProgress := bosses.Progress{Context: ctx, Reader: store, Snapshots: snapshots}
	charactertools.RegisterBosses(tools, bossProgress)
	items := inventory.Items{Context: ctx, Titles: store, Snapshots: snapshots}
	charactertools.RegisterInventory(tools, items)
	radar := &world.Radar{Snapshots: snapshots, Game: beacons, Reader: wiki.ExplorationMap{Store: store}}
	gametools.RegisterSilence(tools, radar.Silence)
	evidence := wikiserver.VoiceEvidence{Retrieval: voiceSearch, Nearby: nearby}
	mcpwiki.Register(tools, evidence)
	var archive *history.Store
	var conversations contracts.Conversations
	if dir, e := os.UserConfigDir(); e == nil {
		archive, e = history.Open(filepath.Join(dir, "elden-guide", "conversations.sqlite"))
		if e == nil {
			conversations = archive
		}
	}
	mcpconversations.Register(tools, conversations)
	session := voice.NewCalls(ctx, map[string]contracts.VoiceProvider{
		"antigravity": voice.AntigravityProvider{History: conversations, Audio: voice.SystemAudio{}, Tools: tools},
		"codex":       voice.CodexProvider{History: conversations, Audio: voice.SystemAudio{}, Index: evidence, Tools: tools},
	})

	session.Prepare = func(lang string) {
		_, _ = store.Search(ctx, models.WikiQuery{Query: "Elden Ring", Language: lang, Mode: "vector", Limit: 1})
	}

	options := launcher.Options{Root: root, Cache: launcher.CacheDirectory(), Game: launcher.System(), Find: func() []string {
		return (<-scanner.Scan(ctx)).GameDirectories
	}}
	if dir, err := os.UserConfigDir(); err == nil {
		options.Settings = filepath.Join(dir, "elden-guide", "launcher.json")
	}
	play := launcher.New(options)
	me3 := setup.NewInstaller(filepath.Join(root, "build", "me3"), setup.Me3(), nil)
	gametools.RegisterOpenGame(tools, play)
	gametools.RegisterCloseGame(tools, play)

	var window *assistant.Window
	app := &Lifecycle{
		installer: installer,
		me3:       me3,
		images:    images.NewLibrary(ctx, root, store, settings.ImageDownloads),
		radarDone: make(chan struct{}),
		history:   archive,
		tools:     tools,
		launcher:  play,
		voice:     session, server: server,
		store: store, vectors: vectors,
		env:        env,
		gamePath:   scanner,
		saveReader: reader,
		watcher:    watcher,
		cancel:     cancel,
		functions: functions.NewFunctionInterface(map[string]contracts.Service{
			"game.launch":                game.Launch{Launcher: play},
			"game.stop":                  game.Stop{Context: ctx, Launcher: play},
			"game.choose_directory":      game.ChooseDirectory{Launcher: play},
			"game.state":                 game.State{Launcher: play},
			"setup.state":                setupservice.State{Launcher: play, Installer: me3, Probe: setup.Probe{}},
			"setup.check_assistant":      setupservice.CheckAssistant{Context: ctx, Probe: setup.Probe{}},
			"setup.install_launcher":     setupservice.InstallLauncher{Context: ctx, Installer: me3},
			"setup.progress":             setupservice.Progress{Installer: me3},
			"setup.cancel":               setupservice.Cancel{Installer: me3},
			"conversations.list":         chat.ListConversations{Store: conversations},
			"conversations.read":         chat.ReadConversation{Store: conversations},
			"conversations.delete":       chat.DeleteConversation{Store: conversations},
			"conversations.rename":       chat.RenameConversation{Store: conversations},
			"voice.open":                 chat.OpenWindow{Open: func() error { return window.Open() }},
			"voice.confirmWorkspace":     chat.ConfirmWorkspace{Session: session},
			"voice.start":                chat.Start{Session: session},
			"voice.state":                chat.State{Session: session},
			"voice.mute":                 chat.Mute{Session: session},
			"voice.send":                 chat.Send{Session: session},
			"voice.stop":                 chat.Stop{Session: session},
			"wiki.catalog":               wikiserver.Catalog{Context: ctx, Browser: store},
			"wiki.install":               wikiserver.Install{Context: ctx, Library: installer},
			"wiki.editions":              wikiserver.Editions{Context: ctx, Library: installer},
			"wiki.activate":              wikiserver.Activate{Context: ctx, Library: installer},
			"wiki.progress":              wikiserver.Progress{Library: installer},
			"wiki.remove":                wikiserver.Remove{Context: ctx, Library: installer},
			"wiki.map":                   wikiserver.Map{Context: ctx, Reader: store, Snapshot: snapshots},
			"wiki.nearby":                nearby,
			"wiki.map_point":             wikiserver.MapPoint{Context: ctx, Reader: store, Snapshot: snapshots},
			"wiki.search":                search,
			"wiki.article":               wikiserver.Article{Context: ctx, Reader: store},
			"wiki.section":               section,
			"wiki.ask":                   wikiserver.Ask{Search: search, Nearby: nearby, Reader: store, Responder: responder},
			"wiki.requirements":          wikiserver.Requirements{Section: section, Snapshot: watcher.Snapshot},
			"save.snapshot":              snapshots,
			"world.exploration":          radar,
			"world.state":                world.State{Snapshots: snapshots},
			"bosses.progress":            bossProgress,
			"inventory.items":            items,
			"character.profile":          character.Profile{Snapshots: snapshots},
			"character.check_self_state": character.CheckSelfState{Snapshots: snapshots},
		}),
	}
	go radar.Run(ctx, app.radarDone)
	window = assistant.New(ctx, app.functions)
	app.assistant = window
	return app, nil
})

func Start() (*Lifecycle, error) {
	return start()
}

func (l *Lifecycle) EnvManager() *environment.EnvManager {
	return l.env
}

func (l *Lifecycle) GamePath() *gamepath.Scanner {
	return l.gamePath
}

func (l *Lifecycle) FunctionInterface() *functions.FunctionInterface {
	return l.functions
}

func (l *Lifecycle) GameLauncher() *launcher.Launcher {
	return l.launcher
}

func (l *Lifecycle) WikiInstaller() *bundle.Installer {
	return l.installer
}

func (l *Lifecycle) WikiImages() *images.Library {
	return l.images
}

func (l *Lifecycle) SaveReader() contracts.SaveReader {
	return l.saveReader
}

func (l *Lifecycle) SaveWatcher() *savewatcher.SaveWatcher {
	return l.watcher
}

func (l *Lifecycle) Shutdown() {
	l.cancel()
	<-l.radarDone
	l.installer.Wait()
	l.me3.Wait()
	l.assistant.Wait()
	l.voice.Stop()
	if l.history != nil {
		_ = l.history.Close()
	}
	if l.server != nil {
		l.server.Close()
	}
	<-l.watcher.Done()
	l.vectors.Close()
	_ = l.store.Close()
}
func (l *Lifecycle) MCP() *sdk.Server { return l.tools }
