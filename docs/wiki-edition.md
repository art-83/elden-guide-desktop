# HTML wiki publishing

The desktop reads a single schema v3 database at `data/sqlite/wiki.sqlite`. A working installation needs the database and the encoder assets for hybrid retrieval.

## Local tools

The edition tools live in `scripts/wiki/`. Git ignores that folder and the edition inputs, so a checkout has neither. This page is for the maintainer. To use or publish a wiki without them, see the [README](../README.md#choose-a-wiki-setup). The Go command supports `go run ./scripts/wiki import -help` and `go run ./scripts/wiki dump -help`. Both Make targets accept `WIKI_ARGS`.

## Full rebuild

Run `make wiki-rebuild` from the project root with Go, Node.js, npm, Python and Make installed. The `scripts/wiki/` tools and the bilingual edition inputs below are required. Git excludes the inputs. Close the app and database viewers before publication.

The first run establishes a local baseline in `bin/full-setup.json`. It checks Go and npm dependencies separately, verifies Python package versions and model hashes, imports the pinned HTML and publishes a validated database. The desktop stays closed. Use `make dev` to launch it.

On later runs, unchanged stages are skipped. Missing or invalid articles are fetched again. If restored files match their previous contents, the current database stays in place. A change to the edition, publisher or database triggers a staged rebuild. Compatible unchanged chunks can reuse previous vectors. Changes to the encoder or embedding builder invalidate vector reuse. Temporary files are kept under `data/sqlite/` during the build. If indexing fails, the previous database stays available.

Use `make wiki-rebuild FORCE=1` to rerun installers, fetch model files and all pinned revisions again, rebuild SQLite and recompute all vectors. Package managers may reuse their caches. This does not discover newer revisions or generate translations.

## Individual commands

1. Keep the edition inputs together under `static/wiki`. The root manifest pins MediaWiki IDs and revisions. Each language manifest holds titles, section IDs, heading levels, references, taxonomy, weapon stats and upgrade rows. Each directory has an `index.txt` label. The language trees are local data and must accompany a new checkout for a rebuild.
2. Run `make wiki-import` to fetch missing or invalid revision snapshots with ten workers under `static/wiki/html`. Without a root manifest, this captures a fresh catalog. A fresh catalog alone cannot recreate a curated bilingual edition. To limit the capture, use `make wiki-import WIKI_ARGS="-limit 20 -workers 2"`. The limit applies to article downloads and preserves the full catalog for later runs. Never display the raw API files.
3. Run `make wiki-dump` with readers stopped or stage a candidate with `go run ./scripts/wiki dump -out coverage/staging`. Publication validates section identities, language alignment, references, SQLite and FTS5 before replacement. A new build has a new ID and no vectors.
4. Run `make rag-install` once to prepare the encoder, then `make wiki-embed` for hybrid retrieval. Restart the application after replacing the database.

## Content

English pages marked `source` use the revision snapshot. English pages marked `fallback` keep reviewed HTML when the source has a different section layout. Portuguese pages use reviewed HTML marked `translation`. Local documents contain ordered section elements with IDs such as `p21906-s8` and a heading as the first child. Update the manifest for heading and reference changes. Recheck weapon data when changing a source revision.

The publisher filters elements and attributes, keeps table spans and resolves article links to local IDs. Approved image addresses are inert metadata. The desktop calls `wiki.article` once per article. It reads the sections in document order and emits navigation events for local links. For English, a matching snapshot in `static/wiki/html/` is sanitized as a single document so headings nested inside tables stay inside their original cells. A missing snapshot, mismatched revision, title or heading count falls back to SQLite. `wiki.section` still serves individual citations for retrieval.

The Portuguese reader groups translated armor and weapon values into panels and presents upgrade paths in tabs. When a translated upgrade table has become a series of paragraphs, the reader can recover the table from the matching English section and keeps the translated text under a disclosure. Missing armor values display a dash. These changes do not modify stored passages or vectors. Pass the current build and language when resolving the next section.

Use `section_html.html` for presentation and `section_html.plain_text` for evidence checks. Search chunks repeat headers across long tables. Structured values remain available from `weapon_stats`, `weapon_requirements` and `weapon_upgrades`.

## Offline images

Run `make wiki-assets` separately after publishing the database. The local tool reads English section metadata and matching raw revisions, downloads raster images from the wiki image host with ten workers and stores them in `static/wiki/assets/`. Each filename uses the SHA-256 digest of the URL plus its original extension. A numeric JSON file for each page maps the revision, sections and resolution variants. Keep the JSON files with the images when transferring the cache. Without raw snapshots, the tool can only reconstruct references retained in SQLite.

Wails serves the cache at `/wiki-assets/`. The reader uses local files for inline references. Where translations lack image tags, the gallery uses the matching section ID. Images without a section match appear on the first section of the article. Small icons under 48 pixels on both axes stay out of the gallery. A mismatched revision, missing index or missing image leaves the text readable. This step does not change the database or embeddings.
