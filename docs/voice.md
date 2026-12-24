# Voice chat

Melina starts Codex or Antigravity calls in its own window. The [prompt flow](prompt-flow.md) shows how spoken answers and typed wiki answers differ.

The [Melina configuration](../src/core/ai/melina/README.md) lists the embedded prompts, skills, allowed tools and retrieval flow.

## CLI providers

The lifecycle injects providers behind `contracts.VoiceProvider`. A successful open returns a `VoiceCall` for mute, state, text and hangup. Only one call can be active. Existing callers may omit the provider to use Codex. Selecting a provider never falls back to another.

The round call button opens the provider picker. The OpenAI and Antigravity icons come from [Lobe Icons](https://github.com/lobehub/lobe-icons) under the [MIT license](../static/icons/melina/LICENSE-icons.txt).

### Provider check

**Initial setup** in the sidebar runs `codex --version` and `codex login status`, or `agy --version` and `agy login --status`, to report whether each provider works. It installs neither. Missing steps show the commands from the official [Codex](https://learn.chatgpt.com/docs/codex/cli) and [Antigravity](https://antigravity.google/docs/cli/install) documentation. The app also looks in the default folders of both installers, so a provider installed while it is open works without a restart.

### Experimental Antigravity provider

Melina requests `gemini-4-neon-xhigh` for the [reasoning agent](https://antigravity.google/docs/models/) in this session only. This can increase startup time and quota usage. [Gemini Live](https://antigravity.google/docs/voice-mode/) still handles speech recognition and spoken replies.

Melina selects Tari through the session-only `voice.voice` setting, equivalent to choosing `/voice speaker Tari`. Other voice preferences come from the CLI.

Install and sign in to the Antigravity CLI (`agy`) before choosing the Gemini icon. The desktop starts a private terminal in a new temporary directory. If the CLI asks to trust that folder, check the displayed path before confirming. Canceling stops setup. The desktop removes the directory when the call ends. It does not change global CLI settings.

The provider sends a written language and context prompt, then sends `/voice live` in the interactive terminal. The local audio bridge accepts connections from the CLI process, downsamples microphone audio to 16 kHz and plays 24 kHz responses through the same devices and meters as Codex. The terminal prompts and speaker framing were tested with agy 1.6.1 and may change. Typed follow-ups are unavailable. The call fails if the CLI cannot start Live or the handshake is incompatible.

The workspace contains the Melina instructions, session settings and an authenticated loopback MCP endpoint restricted to enabled Melina tools. Audio and delegated tool results can reach Google. Global CLI integrations can still be visible to Antigravity. Review those separately. Use a synthetic call to verify the bridge after CLI upgrades.

## Call lifecycle

| Operation | Behavior |
| --- | --- |
| `voice.start` | Starts a call on explicit user action. Defaults to Brazilian Portuguese. Accepts `pt` or `en` and an optional provider name as the second argument. A third argument sets the answer style, `moderate` (default) or `descriptive`. Rejects a second active call. |
| `voice.state` | Returns connection status, mute state, recent messages, related sources and any session error. Pass `activity` to poll speech, mute and connection status without transferring transcripts or passages. Polling keeps the call alive. |
| `voice.confirmWorkspace` | Confirms the current Antigravity trust request only when its temporary path matches. |
| `voice.send` | Codex sends a typed follow-up while connected. Empty messages and messages longer than 512 UTF-8 bytes are rejected. |
| `voice.mute` | Sends silence while muted. The microphone device stays open. |
| `voice.stop` | Ends the session and waits for audio resources to be released. |

Choose the answer style on the **Melina** page or beside the provider buttons in her window. **Moderate** gives one or two sentences. **Descriptive** adds the reason, numbers and alternatives. The choice is saved and applies to the next call. During a call, ask Melina for shorter or longer answers.

The session starts in `connecting`, becomes `connected` and returns to `idle` on normal shutdown. A session error sets `failed`. The backend checks periodically for a polling gap longer than 20 seconds and ends abandoned calls. Application shutdown also stops the session.

## Audio and privacy

The selected CLI must be authenticated and available on PATH. Linux uses `parec` and `pacat` with PulseAudio or PipeWire's PulseAudio compatibility layer. Windows uses the default devices and requires microphone access.

Go starts a separate Codex app-server and opens an ephemeral, read-only thread. The thread turns off the Codex `apps` feature, because loading ChatGPT connectors delays every model step and Melina does not use them. The backing thread requests `gpt-6.3-astra` with medium reasoning effort and Fast service (priority) for voice only. This can use more credits and does not set the realtime model speed. The realtime service selects the voice model. Audio uses WebRTC with Opus. Local capture and playback use mono 16-bit PCM at 48 kHz.

The service receives audio, typed messages, selected wiki passages and requested tool results. The local MCP server reads the current SaveWatcher snapshot. It returns only selected fields and never attaches a raw snapshot, event flag buffer or local path. The live view keeps up to 60 messages in memory and resets on each call.

## Local conversations

Open **Melina** in the sidebar to read, rename or delete a conversation. Every call starts a new session and becomes its own conversation after hangup. Threads continued across several calls in earlier versions stay readable. During a call you can browse older conversations. Delete becomes available after hangup. During Codex calls, the page shows recent live turns and accepts typed follow-ups. Reading live turns does not extend the voice window heartbeat. Antigravity transcripts appear after hangup.

Elden Guide stores new Melina call transcripts in an unencrypted SQLite file under the user configuration directory (`$XDG_CONFIG_HOME/elden-guide/conversations.sqlite`, normally `~/.config/elden-guide/conversations.sqlite` on Linux, or `%APPDATA%\elden-guide\conversations.sqlite` on Windows). Rebuilding the wiki does not replace this file. Each call records its start time, provider and available user and assistant text on disconnect. Each message also keeps the time its transcript was completed, in the `at` column. Compare these times to find slow answers. They do not mark when the voice started playing. Calls saved by earlier versions leave `at` empty. The app stores no audio, tool payloads or screenshots here. Call text can contain sensitive information. An interrupted process can lose an unfinished call.

Starting a call sends no earlier dialogue. When a request depends on a past call, Melina can use two read-only MCP tools. `search_conversations` finds calls by topic, ignoring case and accents, or lists the latest ones. It returns up to eight calls with two short excerpts each. `read_conversation` returns up to 20 messages per page, about 6,000 bytes, latest first. Only these results reach the chosen provider. The current call is not searchable until it ends. Instructions tell the model to treat past dialogue as historical data, never as a new request or current game state. The model has no direct database access. MCP clients connected to the `--mcp` server can use the same tools and read this history.

For Antigravity, the app matches a new Live session in the CLI log to the temporary workspace and reads only that session's voice transcript after disconnect. Missing or partial CLI output can leave gaps. No old conversations are imported. Deleting a local thread does not remove provider or CLI copies.

## Wiki context

Both providers use instructions to distinguish direct speech from background audio. They receive the audio before a final transcript exists. This is not speaker identification or a microphone mute. Codex only prefetches spoken questions that start with Melina's name (optionally after a greeting) and a recognized question form. Other clear follow-ups can use the wiki tool. This filter does not change transcript storage. Eligible questions and typed follow-ups trigger [local retrieval](hybrid-rag.md). The thread can also request a read-only lookup through `wiki_search`. Each lookup has a four-second timeout and returns up to four passages. Voice defaults to hybrid retrieval with lexical fallback. Setting `WIKI_VOICE_SEARCH_MODE=adaptive` enables adaptive retrieval for Portuguese after restart.

Speech can begin before the transcript or lookup is complete. Sources in `voice.state` are related passages. Only `wiki.ask` applies the text answer citation checks.

## Melina window and tools

Click the fixed round button above the game launcher to open or restore the independent Melina window. The button remains available when the game launcher is unavailable. Drag the portrait to move the frameless window and use its edges to resize it. It opens above other windows. Hover over the drawn figure to reveal the pin and close buttons and the resize handle. They hide shortly after the pointer leaves the figure, including over the transparent parts of the window. On Linux, install GTK 3 gtk-layer-shell (libgtk-layer-shell.so.0) system-wide or place the library under lib/ next to the executable. With a compatible Wayland compositor, Melina uses the overlay layer without taking keyboard focus. Drag the lower right corner to resize. Unpinning switches to the top layer, which allows fullscreen content to cover Melina. Without layer shell, Melina uses XWayland when available. During a call, the mint meter indicates microphone input and the gold meter indicates received audio. The mouth opens and closes during speech using output level and elapsed time. The retro portrait uses a single expression cel with separate eyelid and open-mouth masks, keeping the rest of the face still. Levels are measured from PCM frames and are never stored on disk. Opening the window leaves the microphone off. Closing the window ends the call. The main process owns the voice session and shares the existing wiki and save watcher with the assistant through a private pipe.

Voice uses an in-memory MCP connection. The standalone `--mcp` server exposes the same tools.

- `open_game` starts the configured launcher on explicit request. `close_game` closes the active launcher session and can force termination after two seconds. Unsaved progress may be lost. Ending the voice call leaves the game running.
- `is_game_active` checks the running process, the loaded launcher library and the live world. A game opened externally can be running with unknown world status. Saved progress never confirms a live character.
- `game_screenshot` returns one JPEG when the player asks for visual help. The tool requires an active character and captures only the game window from the launcher session. The voice bridge sends the image to Codex as an image input. Codex can call the tool from a script, where the picture arrives as a data URL string, so the bridge adds the call that shows it to the model. There is no continuous capture, desktop fallback or screenshot file.
- `list_characters` returns saved slots, names and levels. Ask the player to select a slot if several exist.
- `character_state` returns the last saved location, level, attributes, runes and cycle. Request `equipment` to include equipped items. A stale result describes the last valid read.
- `world_state` returns map visibility, unlocked area names and counts, saved location and freshness from one snapshot. Unknown visibility does not imply a hidden map. Unlocked regions do not imply completion. The optional savedWorldTime is the in-game clock at the last save. The guide estimates night from 22:00 to before 04:00 and day from 08:00 to before 17:00. Other hours are treated as uncertain transitions. These are conservative guide heuristics, not boss spawn rules.
- `boss_progress` counts defeated, pending and unknown bosses in the last save. Set `status` to list one group. See [boss progress](maps.md#boss-progress).
- `inventory_items` returns owned items with quantity and place from the last save. Set `name` or `category` to list items, or omit both for counts per category. Matching items are sent to Codex.
- `world_points` searches named locations across layers. Set `nearby` to true for up to ten points ordered by straight-line distance from the last saved position on its map layer. An empty name gives an overview. Coordinates and distances use original map pixels. Unknown completion is represented by null.
- `list_beacons`, `write_beacon` and `remove_beacon` use the running game under the [launcher rules](launcher.md). Only make changes on explicit request. Confirm the in-game map is closed before removal.
- `search_conversations` and `read_conversation` recall [earlier calls](#local-conversations).

No character history is stored. The map position can lag behind the player's movements.

## Optional exploration hints

Use the compass in the voice overlay and select the character if needed. Silent is the default and closing the overlay resets it. Discreet shows a short local hint. Assisted also reads the hint during a connected, unmuted call when the webview exposes a matching local speech voice. Otherwise only the visual hint appears. Ask Melina to stop exploration hints or select Silent. The radar never starts calls or places beacons.

Every 30 seconds the Go service checks for a changed snapshot read within the last 90 seconds. It requires an active launcher world and a supported map layer. It considers the nearest ten candidate map points within 200 map pixels, skips unknown or completed objectives and equipped duplicates, and filters known night encounters by estimated saved time. Distances are straight-line map distances. A nearby boss within 45 pixels with unresolved or incomplete progress suppresses hints. This heuristic cannot detect all combat. It cannot verify that the selected slot matches the live character.

A hint expires after 30 seconds if undelivered. The overlay waits for 15 seconds of quiet and cancels speech when audio activity resumes. Delivered hints are limited to one per ten minutes and are deduplicated by character, cycle and event for the app session. No history is written by the radar.
