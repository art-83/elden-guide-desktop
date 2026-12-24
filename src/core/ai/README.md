# AI runtime

The lifecycle constructs providers, tools and services in [lifecycle.go](../lifecycle.go).

- [Melina](melina/README.md) embeds identity, prompts and skill instructions.
- [Voice](voice) implements the shared call lifecycle and provider adapters for [Codex and Antigravity](../../../docs/voice.md).
- [MCP](mcp) exposes game, beacon, character, wiki and conversation tools.
- [Assistant](assistant) and [Codex](codex) handle grounded answers and the Codex transport.
- [Embeddings](embeddings) runs the local semantic encoder and verifies its assets.

[Model installation](embeddings/setup.py) and [indexing](embeddings/build.py) run separately from the desktop through `make rag-install` and `make wiki-embed`.
