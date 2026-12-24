# Local Elden Ring wiki

See the [HTML publishing guide](wiki-edition.md) for the ten-worker capture, edition inputs and SQLite publication.

## SQLite snapshot

The desktop opens `data/sqlite/wiki.sqlite` in read-only mode. Schema version 3 stores both languages, the text index and embeddings in one file. A new build invalidates citations from earlier builds.

- `pages` identifies articles across languages. `page_translations` stores each title and logical article path.
- `categories` and `page_categories` encode the folder tree and article membership. `page_tags` preserves wiki categories separately. `aliases` stores redirect names.
- `sections` stores headings and anchors. `section_html` stores sanitized HTML, plain text and origin. `page_references` records each local article link, including the source section and optional target anchor. External resources and review reports remain outside the graph.
- `chunks` holds ordered text fragments of up to 1,200 Unicode characters within a section. Heading-only sections use a title fallback. `chunks_fts` indexes titles, headings and text via the `search_content` view. Cite the page ID, language, source revision and section ID together. Chunk IDs are local to a build.
- `embeddings` stores token windows, input hashes and normalized vectors. `wiki_metadata` identifies the build, model, tokenizer and index status. An empty or incomplete vector index leaves [text search](hybrid-rag.md) available.
- `weapon_stats`, `weapon_requirements` and `weapon_upgrades` expose weapon attributes and upgrade values.

## Search

Find passages in Portuguese and retrieve their sources.

```sql
SELECT c.page_id, p.revision_id, c.section_id, t.title, s.title AS heading,
       p.source_url, c.content
FROM chunks_fts
JOIN chunks c ON c.chunk_id = chunks_fts.rowid
JOIN sections s USING (page_id, language, section_id)
JOIN page_translations t USING (page_id, language)
JOIN pages p USING (page_id)
WHERE chunks_fts MATCH 'reduvia AND nerijus' AND c.language = 'pt'
ORDER BY bm25(chunks_fts, 6, 3, 1)
LIMIT 5;
```

Follow local references from a section in the same language.

```sql
SELECT DISTINCT r.target_page_id, t.title, r.target_section_id
FROM page_references r
JOIN page_translations t ON t.page_id = r.target_page_id AND t.language = r.language
WHERE r.source_page_id = 28978 AND r.source_section_id = 'p28978-s2'
  AND r.language = 'pt';
```
