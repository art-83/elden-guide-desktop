# Wiki search and Codex answers

The desktop exposes wiki operations through the Go function gateway. Search and article reading work offline. Only `wiki.ask` sends a text question and selected passages to Codex. [Voice calls](voice.md) use a separate session. The [flow diagrams](prompt-flow.md) show both paths.

## Local search

`wiki.search` accepts a query, language (`pt` or `en`), optional category path, mode and result limit. The default limit is five, with a range of one to twenty. Results include the database build ID, actual retrieval mode and source passages.

| Mode | Behavior |
| --- | --- |
| `strict` | Searches the FTS5 index with all selected terms. |
| `lexical` | Matches titles and aliases and relaxes text filters when results are sparse. |
| `vector` | Ranks passages by similarity to the query embedding. |
| `hybrid` | Combines lexical and vector rankings by section. |
| `adaptive` | Starts with lexical search. A single matching entity and relevant heading can resolve the query directly. Otherwise the search uses both rankings. |

Portuguese text defaults to adaptive search. English defaults to hybrid. Setting `WIKI_SEARCH_MODE=hybrid` in `.env` switches the Portuguese default after restart. An explicit request mode takes precedence. Adaptive retrieval can split a compound question into up to three parts and flags ambiguous names for clarification.

`wiki.section` resolves a build ID, language, page ID and section ID against the [local wiki](wiki-discovery.md). It returns sanitized HTML, headings, links and source metadata. After a database replacement, restart the app and repeat the search to obtain current references.

## Embeddings

Go starts a local Python worker on the first semantic query. Multilingual E5 Small runs through ONNX Runtime and produces normalized 384-dimensional vectors. The worker validates the index against the model, tokenizer and passage contents, then caches vectors by language. NumPy ranks them by dot product. If the worker or index is unavailable, search returns lexical results with a warning.

Hybrid search requires the following files under the application root.

- `data/sqlite/wiki.sqlite` with a ready vector index
- `data/models/embeddings/model.onnx` and `data/models/embeddings/tokenizer.json`
- `src/core/ai/embeddings/assets.py`, `encoder.py` and `server.py`
- A platform-specific Python environment in `bin/rag/env/` with NumPy, ONNX Runtime and tokenizers

The desktop runs without the maintenance scripts or original HTML. See [wiki publishing](wiki-edition.md) for rebuilding the index.

## Answer generation

`wiki.ask` retrieves evidence locally, checks passage identity and revision, filters suspicious instructions and removes duplicate excerpts. Personal save questions and requests without eligible passages return `insufficient` before generation. The service sends at most five passages with the question. It never attaches a save snapshot. Text entered in the question is included.

The encoder process starts with the first search or voice call and stays loaded. A search that ends early does not restart it.

Codex must be on PATH and authenticated. Go reuses a Codex app-server process and opens a separate ephemeral thread for each answer. The requested model is `gpt-6.3-astra` with medium reasoning effort. Setting `WIKI_CODEX_TRANSPORT=exec` starts a separate CLI process per answer. Both turn off the Codex `apps` feature, because loading ChatGPT connectors delays every model step. Evidence selection and generation share a 90-second timeout after the initial search.

| Status | Meaning |
| --- | --- |
| `supported` | One to three statements passed the source, quotation and numeric checks. |
| `insufficient` | Evidence was missing or the response failed validation. |
| `unavailable` | The Codex responder returned an error. |

Timeouts and cancellation propagate as errors. For Portuguese evidence, Go also compares numbers against the corresponding English section. These checks establish traceability. A matching quotation alone cannot guarantee that the interpretation is correct.

## Weapon requirements

`wiki.requirements` checks the verified Reduvia mapping for section `p28978-s1`, revision 758440. It compares base Strength, Dexterity and Arcane against 5, 13 and 13 respectively. Incomplete or unreliable character data produces an unknown result. This local check does not establish ownership, equipped bonuses or progression.

### Map retrieval

[Nearby search](maps.md#nearby-search) uses a separate map document index in the same SQLite file. Text and voice proximity questions use the latest save snapshot locally. Ordinary wiki retrieval continues to use article chunks.
