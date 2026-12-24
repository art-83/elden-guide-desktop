# Melina voice configuration

Start with [AGENTS.md](AGENTS.md) for identity, answer style and evidence rules. The executable embeds these files. Rebuild and restart the desktop after edits. Running the installed app requires no prompt files on disk.

| Resource | Runtime use |
| --- | --- |
| [Portuguese](prompts/pt.md) and [English](prompts/en.md) | One language per call, Brazilian Portuguese by default |
| [Antigravity Portuguese](prompts/antigravity-pt.md) | Reinforce Brazilian Portuguese for spoken replies and delegated results after interruptions or foreign-language context |
| [Portuguese startup](prompts/start-pt.md) and [English startup](prompts/start-en.md) | Written Antigravity session and language instruction before Live |
| [Moderate](prompts/moderate.md) and [descriptive](prompts/descriptive.md) | Answer length chosen before the call, moderate by default. [Style](prompts/style.md) applies to both |
| [Toolkit](prompts/toolkit.md) and [catalog](prompts/tools.md) | One line per tool available in the call. The app does not start if a skill and the catalog differ |
| [Developer](prompts/developer.md) | Tool and action limits for the backing thread |
| [Realtime](prompts/realtime.md) | Instructions added to the spoken session |
| [Evidence](prompts/evidence.md) and [ambiguity](prompts/ambiguous.md) | Label each lookup result before sending it to the model |
| [Wiki](skills/wiki/SKILL.md) | `wiki_search` for filtered local evidence |
| [Characters](skills/characters/SKILL.md) | `list_characters`, `character_state`, `world_state`, `boss_progress`, `inventory_items`, `world_points` for read-only save and map queries |
| [Game](skills/game/SKILL.md) | `is_game_active`, a single requested `game_screenshot`, and explicit `open_game` or `close_game` requests |
| [Beacons](skills/beacons/SKILL.md) | `list_beacons`, `write_beacon`, `remove_beacon` in an active launcher session |
| [Conversations](skills/conversations/SKILL.md) | `search_conversations`, `read_conversation` for earlier calls. No dialogue is sent when a call starts |

## How permissions work

Each level-two heading in a skill names one allowed tool. The [voice adapter](../voice/tools.go) intersects those names with available implementations before advertising or accepting a call. [Compose](prompts.go) includes only matching sections in the base and realtime prompts. Skill files are compiled instructions. They cannot execute code, install tools or enable unregistered operations.

The app initializes the [MCP server](../mcp/mcp_server.go) and registers the [wiki adapter](../mcp/tools/wiki/search.go) in the [lifecycle](../../lifecycle.go). External clients can use the executable with `--mcp`. They receive tool schemas and results, without Melina's voice prompts. The desktop buttons and MCP game controls share the launcher. Closing can force termination after two seconds and lose unsaved progress. The Melina MCP server exposes no arbitrary SQL, shell, web or file access. Antigravity may also discover the user's global CLI integrations.

## How information reaches the model

Antigravity receives the compiled instructions in the temporary workspace. Gemini Live can request a lookup through the CLI conversation using the filtered Melina MCP server. Its wiki adapter binds the edition to the call language and preserves the original search terms, including foreign proper names. This controls retrieval, but the live model still chooses the spoken output. The desktop receives audio, without a structured stream of Gemini transcripts. The automatic transcript lookup below applies to Codex.

### Codex

1. A completed transcript or typed follow-up runs a local lookup. A focused tool call can request more evidence. Voice binds `wiki_search` directly to the same [passage service](../../../services/wiki/passages.go) as MCP so it can use the call language and retain local source metadata.
2. The backend selects map evidence for proximity questions or ranks wiki passages. Hybrid search combines lexical and vector rankings. A missing encoder falls back to lexical search. `WIKI_VOICE_SEARCH_MODE=adaptive` allows a Portuguese lexical shortcut. The model never opens SQLite or receives embeddings.
3. The app starts the search encoder when a call opens. The lookup has a four-second budget, uses at most half of the remaining time for vectors and returns up to four passages. If vectors are late, it returns text matches while the encoder keeps loading. Only title, section, heading and text leave the retrieval layer for the model. Ambiguity prompts clarification. Local paths, raw saves and internal index details stay out of the prompt.
4. The instructions ask for independent reads in one parallel batch. The voice bridge runs those reads at the same time and runs each action alone. It sends requested MCP text or an inline JPEG as evidence. The backing thread and realtime session share the same skills. The separate [text answer client](../codex/client.go) retains its citation rules.

See [voice behavior](../../../../docs/voice.md) and [retrieval settings](../../../../docs/hybrid-rag.md).

## Common voice questions

The local lookup decides which passages to supply. Skills guide the model's next tool call. A match never authorizes a game action.

| Question | First source | Next step |
| --- | --- | --- |
| Character level or equipment | Recognized personal queries skip wiki retrieval | Resolve the slot and request character_state with equipment when needed |
| Owned items and quantities | inventory_items | Search by name, then retry in English before reporting a missing item |
| Build recommendation | Saved attributes and equipment | Compare with wiki requirements and scaling |
| Revealed maps and unlocked areas | world_state | Check stale and unknown fields before reporting totals |
| Defeated or remaining bosses | boss_progress | Request one status for names and keep unknown progress separate |
| Nearest unbeaten boss | Saved position and nearby world_points | Check completion and layer, keeping unknown progress separate |
| Boss bleed, parry or weakness | Adaptive wiki lookup for resistances, combat information or damage negation | Use hybrid retrieval if the match is uncertain. Ask for the boss name if context is unclear |
| Second copy of a weapon | Wiki acquisition section | Check whether the source is repeatable or tied to starting gear or a new journey |
| Mark an indoor item | Wiki location, then verified world_points entrance | Only write a beacon on explicit request |

Set `WIKI_VOICE_SEARCH_MODE=adaptive` for Portuguese voice retrieval. The index uses the same passages and vectors as hybrid search. Short boss names are derived from single-word title prefixes before a comma, excluding conflicting names and existing aliases.
