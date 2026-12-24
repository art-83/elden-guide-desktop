# Antigravity CLI voice feasibility

Evaluated on Linux with Antigravity CLI 1.6.1. This is a feasibility assessment. The experimental provider now implements the interactive path described below. See [voice setup](voice.md) for its current limits.

## Integration paths

| Path | Verified behavior | Implication for Melina |
| --- | --- | --- |
| [Interactive voice](https://antigravity.google/docs/voice-mode/) | Gemini Live in a local CLI conversation. Voice requires CLI 1.5.0 or later, account access and available usage. Only one live conversation can run at a time. | A local interactive process can host a call. F6 toggles mute during a call, F7 hangs up. Explicitly enable duplex for interruption. Voice, volume and speed are selectable. |
| [Local audio bridge](https://antigravity.google/docs/cli/commands/voice/) | The CLI connects to ANTIGRAVITY_MIC. The official mic-serve process records and plays audio on separate connections. | A potential way to isolate audio and measure activity. The documentation describes workstation forwarding. It does not specify a stable bidirectional client SDK. A bare TCP listener failed the playback handshake. |
| [Headless mode](https://antigravity.google/docs/cli/headless/) | NDJSON supports repeated turns, results and tool activity. The voice documentation explicitly excludes print mode. | A persistent stream-json process cannot be assumed to host a live call. |
| [ACP](https://antigravity.google/docs/cli/acp/) | The local initialize response advertised audio and image prompts, HTTP MCP and appended system instructions. It did not advertise a live call lifecycle. | Audio in a prompt is insufficient evidence for continuous capture, playback, interruption or structured speech events. |
| [MCP](https://antigravity.google/docs/mcp/) | Streamable HTTP and authentication headers are documented. The voice model delegates work to its conversation. | Validate tool routing, results and [permissions](https://antigravity.google/docs/permissions/) inside the live conversation separately from ACP. |

## Local probes

The interactive test used a temporary empty workspace, an isolated local CLI process, a loopback-only mic-serve endpoint and virtual audio devices. No physical microphone or game data was used. The CLI reached listening, confirmed mute and unmute, and stopped after F7. The client reported both recording and playback connections. These observations were made in the CLI. The application did not receive structured voice events.

A second test used synthetic Brazilian Portuguese speech asking for two plus three. With the virtual microphone routed through mic-serve, the input diagnostic returned silence. A test harness then supplied signed 16-bit little-endian mono PCM at 16 kHz directly through the local microphone path, in 20 ms chunks, and relayed the playback connection to the official helper. The microphone test used generated audio only. The CLI transcribed the question in Spanish, answered correctly in Portuguese and transitioned from listening to speaking and back. The playback relay counted roughly 121 kB of return traffic during the response. The virtual speaker meter still reported silence. This proves the spoken input and a return stream, but does not establish correct playback, exact audio format, voice quality or repeatable latency.

## Prototype results

The follow-up prototype uses the existing VoiceProvider contract with Codex as the default. The Linux CLI accepted synthetic speech, called a test wiki_search tool over MCP and returned PCM. A separate run through PulseAudio virtual input and output devices measured a nonzero playback signal. Neither test used a physical microphone. The integration tests exercise workspace confirmation, rejection of anonymous MCP access, tool filtering, muting, voice activity, an invalid speaker handshake and cleanup.

The interactive terminal and binary framing remain version-sensitive. Windows has only been cross-compiled. Real gameplay, voice quality, interruption and reliable selection of the correct tools still need manual evaluation.

## Validation checklist for CLI changes

1. Open an isolated local interactive CLI session on explicit request. Identify authentication, workspace trust, unavailable voice access and quota errors. Never automate permission acceptance.
2. Verify audible playback with a controlled test signal. Compare the official helper against direct handling of the playback stream. Do not assume undocumented socket framing stays stable. Keep the endpoint on loopback and stop it with the session.
3. Drive input and output meters from independent audio samples. Exercise mute, interruption, hangup, retries and panel close. Confirm that game audio cannot trigger the speaking portrait. Reject a design that relies solely on terminal repaint text for state.
4. Test Melina's Portuguese instructions with side conversations and direct requests. Verify a synthetic wiki MCP lookup and a denied action. Bind only intended tools. Do not expose general shell or filesystem access or let real game actions run during tests.
5. Repeat on Windows before claiming parity. If a supported, structured audio transport is mandatory, evaluate the [Gemini Live API](https://ai.google.dev/gemini-api/docs/live) separately. This would be a different integration with its own authentication and usage terms.
