PRAGMA foreign_keys = ON;
PRAGMA user_version = 3;
PRAGMA cache_size = -65536;

CREATE TABLE pages (
    page_id INTEGER PRIMARY KEY,
    revision_id INTEGER NOT NULL,
    source_url TEXT NOT NULL UNIQUE
);

CREATE TABLE page_translations (
    page_id INTEGER NOT NULL REFERENCES pages,
    language TEXT NOT NULL CHECK(language IN ('en', 'pt')),
    title TEXT NOT NULL,
    path TEXT NOT NULL,
    PRIMARY KEY (page_id, language),
    UNIQUE (language, path)
);

CREATE INDEX titles ON page_translations(language, title COLLATE NOCASE);

CREATE TABLE sections (
    page_id INTEGER NOT NULL,
    language TEXT NOT NULL,
    section_id TEXT NOT NULL,
    position INTEGER NOT NULL,
    level INTEGER NOT NULL CHECK(level BETWEEN 1 AND 6),
    title TEXT NOT NULL,
    PRIMARY KEY (page_id, language, section_id),
    UNIQUE (page_id, language, position),
    FOREIGN KEY (page_id, language) REFERENCES page_translations
) WITHOUT ROWID;

CREATE TABLE aliases (
    page_id INTEGER NOT NULL,
    language TEXT NOT NULL,
    alias TEXT NOT NULL,
    PRIMARY KEY (language, alias, page_id),
    FOREIGN KEY (page_id, language) REFERENCES page_translations
) WITHOUT ROWID;

CREATE TABLE categories (
    path TEXT PRIMARY KEY,
    parent_path TEXT REFERENCES categories,
    title_en TEXT NOT NULL,
    title_pt TEXT NOT NULL
) WITHOUT ROWID;

CREATE TABLE page_categories (
    page_id INTEGER NOT NULL REFERENCES pages,
    category_path TEXT NOT NULL REFERENCES categories,
    PRIMARY KEY (category_path, page_id)
) WITHOUT ROWID;

CREATE TABLE page_tags (
    page_id INTEGER NOT NULL,
    language TEXT NOT NULL,
    tag TEXT NOT NULL,
    PRIMARY KEY (language, tag, page_id),
    FOREIGN KEY (page_id, language) REFERENCES page_translations
) WITHOUT ROWID;

CREATE TABLE page_references (
    source_page_id INTEGER NOT NULL,
    language TEXT NOT NULL,
    source_section_id TEXT NOT NULL,
    target_page_id INTEGER NOT NULL,
    target_section_id TEXT,
    FOREIGN KEY (source_page_id, language, source_section_id) REFERENCES sections,
    FOREIGN KEY (target_page_id, language) REFERENCES page_translations DEFERRABLE INITIALLY DEFERRED,
    FOREIGN KEY (target_page_id, language, target_section_id) REFERENCES sections DEFERRABLE INITIALLY DEFERRED
);

CREATE TABLE chunks (
    chunk_id INTEGER PRIMARY KEY,
    page_id INTEGER NOT NULL,
    language TEXT NOT NULL,
    section_id TEXT NOT NULL,
    position INTEGER NOT NULL,
    content TEXT NOT NULL CHECK(length(content) > 0),
    UNIQUE (page_id, language, section_id, position),
    FOREIGN KEY (page_id, language, section_id) REFERENCES sections
);

CREATE VIEW search_content AS
SELECT c.chunk_id, p.title, s.title AS heading, c.content
FROM chunks c
JOIN page_translations p USING (page_id, language)
JOIN sections s USING (page_id, language, section_id);

CREATE VIRTUAL TABLE chunks_fts USING fts5(
    title, heading, content,
    content='search_content', content_rowid='chunk_id',
    tokenize='unicode61 remove_diacritics 2'
);

CREATE INDEX target_links ON page_references(target_page_id,language,target_section_id);

CREATE TABLE wiki_metadata (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    build_id TEXT NOT NULL DEFAULT (lower(hex(randomblob(32)))),
    embedding_status TEXT NOT NULL DEFAULT 'empty' CHECK (embedding_status IN ('empty','building','ready')),
    protocol TEXT,
    model_hash TEXT,
    tokenizer_hash TEXT,
    vector_count INTEGER NOT NULL DEFAULT 0 CHECK (vector_count >= 0),
    CHECK (embedding_status != 'ready' OR
        (vector_count > 0 AND protocol IS NOT NULL AND model_hash IS NOT NULL AND tokenizer_hash IS NOT NULL))
);

INSERT INTO wiki_metadata(id) VALUES (1);

CREATE TABLE embeddings (
    chunk_id INTEGER NOT NULL REFERENCES chunks(chunk_id) ON DELETE CASCADE,
    start_token INTEGER NOT NULL CHECK (start_token >= 0),
    end_token INTEGER NOT NULL CHECK (end_token > start_token),
    input_hash BLOB NOT NULL CHECK (length(input_hash) = 32),
    vector BLOB NOT NULL CHECK (length(vector) = 1536),
    PRIMARY KEY (chunk_id, start_token)
) STRICT;

CREATE TABLE weapon_stats (
    page_id INTEGER NOT NULL,
    language TEXT NOT NULL,
    section_id TEXT NOT NULL,
    stat_group TEXT NOT NULL CHECK(stat_group IN ('attack','guard','scaling','requirements')),
    attribute TEXT NOT NULL,
    value TEXT NOT NULL,
    PRIMARY KEY(page_id, language, stat_group, attribute),
    FOREIGN KEY(page_id, language, section_id) REFERENCES sections
) WITHOUT ROWID;

CREATE VIEW weapon_requirements AS
SELECT page_id,language,section_id,attribute,CAST(NULLIF(value,'-') AS INTEGER) AS minimum
FROM weapon_stats WHERE stat_group='requirements';

CREATE TABLE weapon_upgrades (
    page_id INTEGER NOT NULL,
    language TEXT NOT NULL,
    section_id TEXT NOT NULL,
    position INTEGER NOT NULL,
    tier TEXT NOT NULL,
    physical TEXT, magic TEXT, fire TEXT, lightning TEXT, holy TEXT, stamina TEXT,
    strength TEXT, dexterity TEXT, intelligence TEXT, faith TEXT, arcane TEXT, passive TEXT,
    guard_physical TEXT, guard_magic TEXT, guard_fire TEXT, guard_lightning TEXT,
    guard_holy TEXT, boost TEXT, rst TEXT,
    PRIMARY KEY(page_id,language,position),
    FOREIGN KEY(page_id,language,section_id) REFERENCES sections
) WITHOUT ROWID;

CREATE TABLE section_html (
    page_id INTEGER NOT NULL,
    language TEXT NOT NULL,
    section_id TEXT NOT NULL,
    origin TEXT NOT NULL CHECK(origin IN ('source','translation','fallback')),
    html TEXT NOT NULL CHECK(length(html)>0),
    plain_text TEXT NOT NULL,
    PRIMARY KEY(page_id,language,section_id),
    FOREIGN KEY(page_id,language,section_id) REFERENCES sections
) WITHOUT ROWID;

-- Images by file name: 64 hexadecimal digits and an extension.
CREATE TABLE wiki_image_data (
    name TEXT PRIMARY KEY,
    data BLOB NOT NULL
);

-- Source addresses of images that may be downloaded when wiki_image_data lacks them.
CREATE TABLE wiki_images (
    name TEXT PRIMARY KEY,
    url TEXT NOT NULL
) WITHOUT ROWID;

-- Optional JSON per page, plain or gzip: alternative text, larger variants and galleries.
CREATE TABLE wiki_image_indexes (
    page_id INTEGER PRIMARY KEY,
    data BLOB NOT NULL
);

-- Raw English pages of the Fextralife edition. Other editions leave this empty.
CREATE TABLE wiki_snapshots (
    page_id INTEGER PRIMARY KEY,
    data BLOB NOT NULL
);
