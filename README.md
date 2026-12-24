# Elden Guide Desktop

[![CI](https://github.com/art-83/elden-guide-desktop/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/art-83/elden-guide-desktop/actions/workflows/ci.yml)

Elden Guide is a desktop companion for Elden Ring on Linux and Windows. Its goal is to let players look up game information in English or Portuguese, compare equipment requirements with a character's attributes and ask questions backed by wiki passages. The app reads local saves without modifying them.

> [!NOTE]
> This is an unofficial fan project. It is not affiliated with or endorsed by FromSoftware, Bandai Namco or Fextralife. Elden Ring and its artwork belong to their respective owners. The repository does not include wiki articles or databases.

## Browse the local wiki

The desktop opens a read-only encyclopedia backed by `data/sqlite/wiki.sqlite`. Choose a category on the home screen or expand the sidebar tree. Use **Ctrl+K** to search article titles without matching accents or capitalization. Articles scroll continuously. Use the section list to jump to a heading or reveal its tab. Equipment comparisons keep wide tables inside their own scroll area. The optional revision snapshots in `static/wiki/html/` preserve the original English table layout. A [self-contained database](docs/wiki-packages.md#self-contained-database) carries them too. Without either, the reader uses the section HTML in SQLite. The arrows in the toolbar move through your session history.

Use the star to keep favorites on this device. The language button switches between Portuguese and English while preserving the current article ID. Favorites and language persist locally. The browser uses the Wails bridge and requires no model, Codex session or game installation. Save, chat and voice controls are still backend-only.

### Visual theme

[tailwind.css](src/views/styles/tailwind.css) defines the desktop palette, typography, navigation, article tables and image viewer. The theme uses local Spectral and Roboto fonts. The background, emblem, frame, divider and category illustrations in [static/theme](static/theme) and [static/icons](static/icons) come from the [Elden Ring Wiki](https://eldenring.wiki.fextralife.com/Elden_Ring_Wiki). The app bundles this small selection with the interface, independently of the optional article image cache. Standard navigation controls use Lucide.

## Quick start

Use a shell with GNU Make and POSIX utilities. The Makefile uses shell commands such as `mkdir -p`. On Windows, use a compatible shell such as Git Bash with Make on PATH.

| Component | Requirements |
| --- | --- |
| Desktop | Go 1.27.5 as declared in [go.mod](go.mod), Node.js 20 or later, npm and Git |
| Linux desktop | C compiler, pkg-config, GTK 3 and WebKitGTK 4.1 development files |
| Windows desktop | WebView2 Runtime |
| Semantic search and publishing | Linux or Windows x64, Python with venv and pip. The local setup uses Python 3.14. |
| Generated answers and calls | Authenticated Codex CLI on PATH and network access. Calls also support the experimental Antigravity CLI provider. |
| Voice | Microphone and audio output. Linux uses `parec` and `pacat` through PulseAudio or PipeWire's PulseAudio compatibility layer. |

Run the following commands in a new working directory. If you already have the repository, start with `make full-setup` at its root.

```sh
git clone https://github.com/art-83/elden-guide-desktop.git elden-guide
cd elden-guide
make doctor
make full-setup
make dev
```

`make full-setup` installs the tools, the Go and frontend dependencies, the Git hooks and the encoder for semantic search, which downloads a model of about 470 MB. It never creates or replaces a wiki. Import one in **Manage wikis**. If the wiki you use has no vectors, run `make full-setup` again, or `make wiki-embed`, to add them. For the desktop alone, without Python, run `make install` instead.

On a first run without a wiki, the app opens **Initial setup**. It imports a wiki, installs me3 to launch the game, asks for the game folder when Steam does not list it and checks the voice providers. Every step can be skipped, nothing is downloaded without a click, and the page stays in the sidebar.

Run `make doctor` at any time for a read-only prerequisite check. It lists missing commands, desktop libraries, wiki files and model assets. Errors block the selected operation. Warnings describe optional features. The check does not authenticate Codex, inspect database contents or run model inference.

The same guard runs automatically before `make install`, `make full-setup`, `make dev` and `make watch`. A missing wiki database only causes a warning.

The first installation needs network access. It prepares Staticcheck and Deno, copies Go dependencies into `vendor/` and installs frontend packages in `src/views/node_modules/`. The desktop target builds Vue, embeds its assets in the Go executable and launches `bin/elden-guide` or `bin/elden-guide.exe`. Run it from the project root so local files resolve correctly.

Use `make watch` while editing. It opens the same window, refreshes the interface in place when a Vue, TypeScript or CSS file changes, and rebuilds and reopens the app when a Go file changes. A Go rebuild closes the Melina window and ends an active call. The first run installs the Wails tool in `bin/`. Use `make dev` to check the production build.

For browser-only development, run `npm --prefix src/views run dev` after installation. Vite serves the frontend without the native Wails bridge.

## Choose a wiki setup

| Goal | Required files and steps |
| --- | --- |
| Work on the desktop shell or run backend tests | Use the quick start. No wiki assets are required. |
| Read articles and search by keyword | Import a [wiki package, database or any folder of pages](docs/wiki-packages.md) in the app or with `make wiki-install PACKAGE=path`. |
| Enable hybrid search | Use a database with a ready vector index and the matching [Python environment and model assets](docs/hybrid-rag.md#embeddings). Run `make rag-install` to prepare the encoder. |
| Publish your own content | [Create a wiki database](#create-your-own-wiki-database) from a folder or with your own generator. |

### Offline images

A complete `.sqlite` wiki carries its own images. The desktop looks for an image on disk, then in the database, and downloads it only when both lack it. Set `WIKI_IMAGE_DOWNLOADS=off` in `.env` to disable downloads. Click a gallery image to enlarge it and press Escape to close it.

### Wiki commands

| Command | Effect |
| --- | --- |
| `make wiki-build SOURCE=folder DATABASE=file.sqlite` | Write a folder of pages to a new database. |
| `make wiki-check DATABASE=file.sqlite` | Compare a database with the [contract](#database-contract). |
| `make wiki-install PACKAGE=path` | Validate and install a package, a `.sqlite` database, a folder of pages or a zip of that folder. **Manage wikis** in the app can switch back. |
| `make wiki-pack PACKAGE=file.zip` | Write the prepared wiki to a package for another computer. |
| `make rag-install` | Prepare `bin/rag/env/` and verify the ONNX model and tokenizer in `data/models/embeddings/`. Requires Python 3.11 or newer. |
| `make wiki-embed` | Build or resume the embedding index in the same SQLite file. |

Embedding generation uses the CPU by default. With a working CUDA-enabled ONNX Runtime, use `make wiki-embed EMBED_ARGS=--gpu`. The desktop query encoder still runs on the CPU.

### Rebuild the Elden Ring edition

A checkout cannot rebuild the curated bilingual edition. Its import, translation, map and publishing tools and its inputs stay on the maintainer's computer. Import a finished database instead.

> [!WARNING]
> With those tools available, run the wiki dump only with explicit authorization from the project maintainer. `make wiki-dump` replaces the local database and discards its embeddings. `make wiki-rebuild` also runs the dump when its inputs change, so the same rule applies. See [HTML publishing](docs/wiki-edition.md).

## Create your own wiki database

Anyone can publish a wiki for this app. The result is one `.sqlite` file with the text, categories, links, images and search index. Open **Manage wikis** and click **Import file** to use it.

| You have | Do this |
| --- | --- |
| A folder of HTML, Markdown or text files | [Build from a folder](#build-from-a-folder). The tool writes a database that follows the contract. |
| Another source, such as an API, a dump or a scraper | [Generate the database yourself](#database-contract) with any language that has a SQLite driver. |

Publish only content that you are allowed to redistribute.

### Build from a folder

1. Arrange the pages in folders. Each folder becomes a menu section, at any depth.

   ```text
   my-wiki/
   ├── Welcome.md
   ├── Weapons/
   │   ├── index.txt            One line with the section title (optional)
   │   ├── images/moonveil.png
   │   └── Katanas/
   │       └── Moonveil.md
   └── Items/
       └── Smithing Stone.html
   ```

2. Build, check and index it. Only the first command is required.

   ```sh
   make wiki-build SOURCE=my-wiki DATABASE=my-wiki.sqlite
   make wiki-check DATABASE=my-wiki.sqlite
   make rag-install
   make wiki-embed EMBED_ARGS="--database my-wiki.sqlite"
   ```

   `make wiki-embed` adds the vectors for semantic search. Without it, text search works and the app does not start the encoder.

3. Import `my-wiki.sqlite` in the app, or share the file. It needs nothing else.

You can also import the folder directly with **Import folder**. The app then builds the same database in place.

#### Folder rules

| Topic | Rule |
| --- | --- |
| Pages | `.html`, `.htm`, `.md`, `.markdown` and `.txt`, up to 16 MiB each. UTF-8 is preferred and other encodings are detected. |
| Ignored | Names that start with a dot, `node_modules`, `__MACOSX`, symbolic links and every other file type. |
| Limits | 100,000 files and 8 GiB read in total. |
| Section title | The line in `index.txt`, or the folder name without a leading number: `07-key_items` becomes "Key items". |
| Page title | `title` in Markdown front matter, then the opening heading, then the first level 1 heading, then the HTML `<title>`, then the file name. |
| Page sections | Every heading outside a table starts a section. |
| Aliases | Other names that search accepts. Use front matter in Markdown or `<meta name="aliases" content="one, two">` in HTML. |
| HTML content | The `<main>` element if there is one, otherwise `<body>`. Scripts, styles, forms and embedded content are removed. |
| Page ID | Derived from the relative path, so moving or renaming a file creates a new page. |

```markdown
---
title: Moonveil
aliases: [Moonveil Katana, MV]
---
# Moonveil

![Moonveil](../images/moonveil.png)

Upgrade it with a [smithing stone](../../Items/Smithing%20Stone.html#where-to-find).
```

**Links.** Write ordinary relative links. A path that starts with `/` starts at the wiki folder. The extension is optional, and a link to a folder opens its `index` or `README` page. A `#fragment` matches a heading by `id` or by text, ignoring case and accents. A fragment without a match opens the top of the page. Links to other sites and to missing pages stay as plain text.

**Images.** Use relative paths to `.png`, `.jpg`, `.jpeg`, `.webp` or `.gif` files up to 64 MiB. The builder checks their content and stores them in the database. Remote images are not downloaded.

**Two languages.** Put everything under `en/` and `pt/`, with nothing beside them. Files with the same relative path are versions of one page. A page that exists in one language only appears in both. Without these folders, the same text serves both languages.

### Database contract

This is version 3 of the contract, declared by `PRAGMA user_version = 3`. The app refuses other versions. The authoritative definition is [schema.sql](src/core/wiki/edition/schema.sql). Start every database from that file instead of copying table definitions:

```sh
sqlite3 my-wiki.sqlite < src/core/wiki/edition/schema.sql
sqlite3 my-wiki.sqlite < content.sql
make wiki-check DATABASE=my-wiki.sqlite
```

#### Complete example

This `content.sql` creates two linked pages with an image. The test suite runs it against the current app.

<!-- contract-example -->
```sql
PRAGMA foreign_keys = ON;
BEGIN;

-- Menu. The root is always '.', and its title names the wiki in the manager.
INSERT INTO categories(path, parent_path, title_en, title_pt) VALUES
  ('.', NULL, 'My wiki', 'Minha wiki'),
  ('weapons', '.', 'Weapons', 'Armas'),
  ('weapons/katanas', 'weapons', 'Katanas', 'Katanas'),
  ('items', '.', 'Items', 'Itens');

-- Pages. Keep IDs stable between versions because favorites use them.
INSERT INTO pages(page_id, revision_id, source_url) VALUES
  (1, 1, 'https://example.org/moonveil'),
  (2, 1, 'https://example.org/smithing-stone');
INSERT INTO page_categories(page_id, category_path) VALUES
  (1, 'weapons/katanas'),
  (2, 'items');
INSERT INTO page_translations(page_id, language, title, path) VALUES
  (1, 'en', 'Moonveil', 'weapons/katanas/1.html'),
  (1, 'pt', 'Véu da Lua', 'weapons/katanas/1.html'),
  (2, 'en', 'Smithing Stone', 'items/2.html'),
  (2, 'pt', 'Pedra de Forja', 'items/2.html');
INSERT INTO aliases(page_id, language, alias) VALUES
  (1, 'en', 'Moonveil Katana'),
  (1, 'pt', 'Katana do Véu da Lua');

-- Sections. The first one opens the page. Both languages use the same IDs.
INSERT INTO sections(page_id, language, section_id, position, level, title) VALUES
  (1, 'en', 'p1-s1', 1, 1, 'Moonveil'),
  (1, 'pt', 'p1-s1', 1, 1, 'Véu da Lua'),
  (1, 'en', 'p1-s2', 2, 2, 'Upgrades'),
  (1, 'pt', 'p1-s2', 2, 2, 'Aprimoramento'),
  (2, 'en', 'p2-s1', 1, 1, 'Smithing Stone'),
  (2, 'pt', 'p2-s1', 1, 1, 'Pedra de Forja');

-- An image. The name is the SHA-256 of the file plus its extension.
INSERT INTO wiki_image_data(name, data) VALUES
  ('ec402c5e166fd43b1f99214e330faab92aa6993291887f2c8f7c02862091dcc9.png',
   x'89504e470d0a1a0a0000000d4948445200000001000000010802000000907753de0000000c4944415478da6338b12a0f00041e01e1fd38843f0000000049454e44ae426082');

-- Content. Links and images use the forms described below.
INSERT INTO section_html(page_id, language, section_id, origin, html, plain_text) VALUES
  (1, 'en', 'p1-s1', 'source',
   '<section id="p1-s1"><h1>Moonveil</h1><p><img data-image="ec402c5e166fd43b1f99214e330faab92aa6993291887f2c8f7c02862091dcc9.png" alt="Moonveil"/>A katana that scales with intelligence.</p></section>',
   'A katana that scales with intelligence.'),
  (1, 'pt', 'p1-s1', 'translation',
   '<section id="p1-s1"><h1>Véu da Lua</h1><p><img data-image="ec402c5e166fd43b1f99214e330faab92aa6993291887f2c8f7c02862091dcc9.png" alt="Véu da Lua"/>Uma katana que escala com inteligência.</p></section>',
   'Uma katana que escala com inteligência.'),
  (1, 'en', 'p1-s2', 'source',
   '<section id="p1-s2"><h2>Upgrades</h2><p>Use a <a href="#p2-s1">Smithing Stone</a>.</p></section>',
   'Use a Smithing Stone.'),
  (1, 'pt', 'p1-s2', 'translation',
   '<section id="p1-s2"><h2>Aprimoramento</h2><p>Use uma <a href="#p2-s1">Pedra de Forja</a>.</p></section>',
   'Use uma Pedra de Forja.'),
  (2, 'en', 'p2-s1', 'source',
   '<section id="p2-s1"><h1>Smithing Stone</h1><p>Material found in tunnels.</p></section>',
   'Material found in tunnels.'),
  (2, 'pt', 'p2-s1', 'translation',
   '<section id="p2-s1"><h1>Pedra de Forja</h1><p>Material encontrado em túneis.</p></section>',
   'Material encontrado em túneis.');

-- The same links as data, so search can follow them.
INSERT INTO page_references(source_page_id, language, source_section_id, target_page_id, target_section_id) VALUES
  (1, 'en', 'p1-s2', 2, 'p2-s1'),
  (1, 'pt', 'p1-s2', 2, 'p2-s1');

-- Search index. Short sections need one passage. Split longer text as described below.
INSERT INTO chunks(page_id, language, section_id, position, content)
  SELECT page_id, language, section_id, 1, plain_text FROM section_html;
INSERT INTO chunks_fts(chunks_fts) VALUES ('rebuild');

-- A new identity for each published version.
UPDATE wiki_metadata SET build_id = lower(hex(randomblob(32))) WHERE id = 1;
COMMIT;
```

#### Tables

| Table | Contents | Required |
| --- | --- | --- |
| `categories` | Menu tree | Yes, with the root `.` |
| `pages` | One row per article: ID, integer revision and unique source address | Yes |
| `page_categories` | Categories that list a page | Yes. A page without a category is unreachable from the menu. |
| `page_translations` | Title and path per language | Yes, one `en` and one `pt` row per page |
| `sections` | Headings in reading order | Yes, at least one per page and language |
| `section_html` | HTML shown in the article | Yes, one row per section |
| `chunks` | Search passages | Yes, at least one per section |
| `chunks_fts` | Text index over `chunks` | Yes. Fill it with the `rebuild` command shown above. |
| `wiki_metadata` | One row with the build ID and vector status | Yes, created by the schema |
| `aliases` | Other names for a page | No |
| `page_references` | Internal links as data | No, but it improves search |
| `wiki_image_data` | Image files | No |
| `wiki_images`, `wiki_image_indexes` | Download addresses, galleries and larger variants | No |
| `embeddings` | Vectors for semantic search | No |
| `page_tags`, `weapon_stats`, `weapon_upgrades` | Extra structured data | No. The article reader does not need them. |
| `wiki_snapshots` | Raw pages of the Fextralife edition | No. Leave it empty. |

**Identifiers**

| Field | Format |
| --- | --- |
| `page_id` | Integer from 1 to 2147483647. Never reuse one for another article. `20769` is reserved for the interactive map. |
| `section_id` | `p<page_id>-s<number>`, such as `p1-s2`. The number has no leading zeros and is unique in the page. |
| `categories.path` | Lowercase `a-z`, digits and hyphens, with `/` between levels. The parent of `weapons/katanas` is `weapons`. The parent of `weapons` is `.`. |
| `page_translations.path` | `<category path>/<anything>`, unique per language. Category filters use this prefix. Paths that contain `wiki-drafts/` are hidden. |
| `build_id` | 64 hexadecimal digits. Generate a new one whenever the content changes. |

**Languages.** The app always offers English and Portuguese. If you have one language, insert the same titles, sections and HTML for both. In `section_html.origin`, use `source` for original text, `translation` for translated text and `fallback` for text that is repeated because no translation exists.

**Section artwork.** A section whose title or folder name matches a known name, such as `Weapons`, `Armas`, `Bosses` or `Itens`, gets its icon from [categoryArt.ts](src/views/utils/categoryArt.ts). Other sections get a folder icon.

#### HTML

Each `section_html.html` value holds one section, wrapped in an element whose `id` is the section ID. The app joins the sections of a page in `position` order. It shows the HTML as stored, so an import fails if any section contains something outside these lists.

| Allowed | Values |
| --- | --- |
| Structure | `div` `article` `section` `aside` `p` `h1` to `h6` `br` `hr` `blockquote` `pre` `figure` `figcaption` `details` `summary` |
| Text | `span` `a` `strong` `em` `b` `i` `u` `s` `del` `sup` `sub` `small` `code` `kbd` |
| Lists and tables | `ul` `ol` `li` `dl` `dt` `dd` `table` `caption` `thead` `tbody` `tfoot` `tr` `th` `td` `colgroup` `col` |
| Images | `img` |
| Attributes | `id` (a section ID), `href` (an internal link), `data-image`, `alt`, `scope`, `rowspan` and `colspan` (1 to 4 digits), `class` (only `er-weapon-*`, `er-stat-*`, `er-attribute-*`, `er-general-*` and `er-passive-*`) |

Everything else is refused, including `src`, `style`, `title`, `data-*`, event handlers, comments, scripts and forms. Escape `<`, `>` and `&` in text.

`plain_text` is the same content without markup or the section heading. Write each table row as `| cell | cell |` on its own line.

#### Internal links

A link is `<a href="#p<page_id>-s<number>">`. This form is the only accepted `href`.

- Point to the first section, such as `#p2-s1`, to open a page at the top.
- The target must exist in the same language. Otherwise the link opens nothing.
- For an address outside the wiki, omit `href` and keep the text.
- Add the link to `page_references` too. `target_section_id` may be `NULL` for the whole page.

Resolve names, redirects and old addresses to IDs while you generate the database. The app does not resolve links by title.

#### Images

An image needs a file name in the HTML and a row with that name in `wiki_image_data`:

```html
<img data-image="<64 lowercase hexadecimal digits>.png" alt="Moonveil"/>
```

| Item | Rule |
| --- | --- |
| Name | SHA-256 of the file in lowercase, then `.png`, `.jpg`, `.jpeg`, `.webp` or `.gif` |
| Data | The complete file. PNG, JPEG, GIF and WebP are accepted. The app detects the format, so a WebP file may keep a `.png` name. |
| Reuse | One row serves every page that uses the image. |
| Size | WebP at quality 80 to 85 took about a quarter of the original size in the bundled edition. |

```python
import hashlib, pathlib, sqlite3

file = pathlib.Path("moonveil.png")
data = file.read_bytes()
name = hashlib.sha256(data).hexdigest() + file.suffix.lower()
with sqlite3.connect("my-wiki.sqlite") as db:
    db.execute("INSERT OR IGNORE INTO wiki_image_data VALUES (?, ?)", (name, data))
```

An image that is missing from the database is looked up in `static/wiki/assets/` and then online, if it has an address. If all fail, the reader leaves it out.

**Galleries and larger variants (optional).** A row in `wiki_image_indexes` holds JSON for one page, plain or compressed with gzip. `revision` must equal `pages.revision_id`. Images listed in a section but absent from its HTML appear in a gallery there. `large` opens on click.

```json
{
  "revision": 1,
  "images": {"moonveil": {"src": "<name>.png", "large": "<other name>.png", "alt": "Moonveil"}},
  "sections": {"p1-s1": ["moonveil"]}
}
```

**Download on first use (optional).** This works only for the two Fextralife wiki hosts. Insert the address in `wiki_images` and use the SHA-256 of the address, instead of the file, as the name.

#### Search passages

A row in `chunks` is a passage that search can return and that the assistant can cite.

- Use the plain text of one section, without its heading. The index adds the page title and heading.
- Split at paragraph or line breaks to keep passages up to about 1,200 characters. Number them from 1 in `position`.
- When you split a table, repeat its header rows in each passage.
- A section without text still needs a passage. Use its title.
- After any change to titles, sections or passages, run `INSERT INTO chunks_fts(chunks_fts) VALUES ('rebuild')`.

#### Vectors

The simplest way to add semantic search is `make wiki-embed EMBED_ARGS="--database my-wiki.sqlite"`. It takes minutes to hours depending on the size and can resume after an interruption. Leave `embedding_status` as `empty` if you skip it.

To generate vectors yourself, reproduce [encoder.py](src/core/ai/embeddings/encoder.py) exactly. A different model gives meaningless results.

| Item | Rule |
| --- | --- |
| Model | Multilingual E5 Small in ONNX, with the checksums in [assets.py](src/core/ai/embeddings/assets.py) |
| Input | `passage:` tokens followed by title, heading and content joined with line breaks |
| Windows | Up to 512 tokens including the special tokens, with an overlap of 64 |
| Vector | Mean pooling, L2 normalized, 384 little-endian `float32` values (1,536 bytes) |
| `embeddings` | `input_hash` is the SHA-256 of title, heading and content joined with line breaks. `start_token` and `end_token` delimit the window. |
| `wiki_metadata` | Set `embedding_status` to `ready`, `vector_count` to the number of rows, `protocol` to `e5-v1:query/passage:mean-l2:512:64:float32-le` and both hashes to the asset checksums. |

#### Interactive map

The map is optional and uses additional tables that `schema.sql` does not create. A database without them hides the map. See [offline maps](docs/maps.md) for its data.

### Check a database

`make wiki-check DATABASE=file.sqlite` changes nothing. It ends in one of three ways:

- **Follows the contract.** The database is ready to share.
- **Can be imported but breaks the contract.** Something is missing or unreachable, such as a link to a missing section, an image that is not stored, a page without a category or an outdated text index. Each problem comes with a count and an example.
- **The application would refuse this database.** The version, metadata or file is invalid, or a section has HTML outside the contract.

Before sharing, close every program that has the database open and make sure that no `-wal` or `-journal` file remains beside it. The app refuses a database with pending changes, triggers, a damaged page or no pages in one of the languages.

## How the backend works

- **Save data.** The lifecycle scans common Steam locations in the background. With exactly one save directory, the watcher reads stable temporary copies through SaveForge. It keeps the last valid character snapshot in memory if a read fails. Changes appear after the game writes to disk. The backend exposes the last saved position per character through `save.snapshot`. When available, `location` includes the map ID, local X/Y/Z coordinates and rotation. Known maps include English and Portuguese place names. Open-world tiles identify only the world.
- **Wiki.** SQLite stores sanitized HTML for display, searchable text, structured equipment data and passage vectors. Page and section IDs connect results to their source. Repeat searches after replacing the database because references include a build ID.
- **Retrieval.** Text search uses SQLite FTS5. Semantic search uses Multilingual E5 Small through ONNX Runtime to encode the question locally and compare it with stored vectors. Adaptive search tries lexical matching first. Hybrid search combines both rankings. If the encoder is unavailable, search falls back to lexical results with a warning.
- **Answers.** An explicit `wiki.ask` request sends the question and selected passages to Codex. The backend checks citations and can return insufficient evidence. It never attaches a save snapshot. Avoid typing private information into questions.
- **Voice.** An explicit `voice.start` request starts a separate realtime session in Brazilian Portuguese by default. Audio and relevant context go to the selected provider (Codex or Antigravity). The app saves [text transcripts](docs/voice.md#local-conversations) locally after calls and sends recent context from the selected conversation to the provider on your next call. Muting keeps the microphone device open. Stop the call to release it.

### Check a saved character

My Profile calls `character.profile` once on opening, on character selection and on each `save.updated` refresh. The response contains character summaries and the selected profile from one snapshot. A single occupied slot is selected automatically. With multiple characters, the selected slot must still be present. The map and profile share a single Wails subscription while mounted.

Call `character.check_self_state` with `[{"slot": 2}]` for save slot 2 (zero-based). An empty argument list selects the only occupied slot. With multiple characters, choose a slot from `save.snapshot`. The service reads one in-memory snapshot and returns `profile`, `attributes`, `location`, `equipment`, `updatedAt`, `stale` and any warnings. A failed refresh keeps the previous character with `stale` set to true. No selection is inferred from save order.

Equipment preserves slot order for both hands, arrows, bolts, talismans, spells, quick items, pouch and Physick tears. Armor uses named slots. Empty slots are empty objects. Unknown items retain their normalized item ID. Known items include English catalog names and base IDs. The active flag identifies the selected quick item and spell, and indicates whether the equipped Great Rune buff is active. If `equipment.available` is false, the equipment block could not be read. The Great Rune may still be available independently.

Open **My Profile** to see the equipped weapons, ammunition, armor, talismans, quick items and pouch as slots. Icons come from the local wiki images. Without a matching image the slot shows the item name.

The **Bosses** tab lists defeated and pending encounters from the last save, split between the base game and the expansion. It calls `bosses.progress` and needs a wiki with map data.

The **Inventory** tab shows icons and quantities for carried items, key items and the storage chest from the last save, with a name search and a category filter. It calls `inventory.items`. Items used after the last save still appear until the game saves again. Portuguese names come from wiki page titles.

The SaveForge adapter decodes the save and resolves item metadata locally. The character service accepts a `contracts.SnapshotProvider` and exposes a typed `Check` method for Go callers. This operation does not open files or send character data to Codex.

### Configuration

The root `.env` file is optional and ignored by Git. Restart the desktop after editing it. These settings control the default behavior.

```dotenv
WIKI_SEARCH_MODE=adaptive
WIKI_VOICE_SEARCH_MODE=hybrid
WIKI_CODEX_TRANSPORT=server
WIKI_IMAGE_DOWNLOADS=on
```

Portuguese text queries can switch to `hybrid`. English defaults to hybrid. Portuguese voice can switch to `adaptive`. The `server` transport reuses a Codex process for text answers. Use `exec` for a separate process per question. The wiki store reads `data/sqlite/wiki.sqlite` under the application root.

## Repository guide

| Path | Responsibility |
| --- | --- |
| [src/main.go](src/main.go) | Embed frontend assets and start the desktop. |
| [src/core](src/core) | Manage the lifecycle, Wails gateway, save reader, retrieval, encoder and [AI sessions](src/core/ai). |
| [src/contracts](src/contracts) and [src/models](src/models) | Define shared interfaces and domain data. |
| [src/services](src/services) | Implement operations registered in the [lifecycle](src/core/lifecycle.go). |
| [src/views](src/views) | Vue, TypeScript, Tailwind CSS and Vite. |
| [static/icons](static/icons) and [static/theme](static/theme) | Hold the artwork bundled with the interface. |
| `static/wiki/` | Hold downloaded images and local edition inputs. Created when needed and ignored by Git. |
| [src/cmd/wiki](src/cmd/wiki) | Build, check, pack and install wiki databases from the terminal. |
| [scripts/doctor.sh](scripts/doctor.sh) | Check prerequisites. |
| `data/sqlite/` and `data/models/embeddings/` | Hold the local database and encoder assets. |
| [tests/backend](tests/backend) | Exercise backend behavior. |

## Development and verification

Run `make help` for all targets. Use [AGENTS.md](AGENTS.md) for project conventions and contribution checks.

| Command | Purpose |
| --- | --- |
| `make unit-view` | Test the navigation tree and title search with Deno. |
| `make unit` / `make integration` / `make test` | Run focused suites or all Go tests. |
| `make fmt` / `make fmt-check` | Format sources or check formatting without edits. |
| `make hooks` | Enable the format, lint and test hooks in `.githooks/`. Included in `make install`. |
| `make lint` / `make check` | Run Go and frontend linters, then Go analysis and tests. |
| `make race` / `make coverage` | Check concurrency and generate a report in `coverage/backend.html`. |
| `make rag-test` | Test the Python encoder, its installer and the index builder after preparing the Python environment. |
| `make view-build` | Type-check and compile Vue assets without opening the desktop. |
| `make windows` | Cross-compile for Windows amd64. CI runs the tests on Windows. |

The [CI workflow](.github/workflows/ci.yml) runs on every push to `main` and on pull requests. It executes the same `pre-commit` and `pre-push` hooks, the race detector, the encoder tests, the Go tests on Windows and the desktop builds for Linux and Windows.

## Troubleshooting

| Symptom | What to check |
| --- | --- |
| The wiki is unavailable | Run `make doctor`, restore the prepared SQLite database and restart with `make dev`. Browser-only Vite sessions lack the native bridge. |
| Setup reports a missing manifest or script | Restore the local edition inputs and tools. Empty folders only preserve the layout. |
| Search returns lexical results only | Check the vector index, Python environment, tokenizer and ONNX model. Restart after publishing. |
| No character snapshot appears | Check whether discovery found exactly one save directory and whether the game has written a stable save. |
| Codex or audio is unavailable | Check CLI authentication, PATH, microphone access and the platform audio requirements above. |

For more detail, see the [prompt flow](docs/prompt-flow.md), [retrieval and answers](docs/hybrid-rag.md) and [voice lifecycle](docs/voice.md).

## Local MCP server

Run the desktop executable with `--mcp` as a native MCP client's stdio command. For example, use `bin/elden-guide` with arguments `["--mcp"]` from the repository root. The client controls the subprocess lifetime through stdin. The process opens the local wiki database separately and exits on EOF. It starts no window, save watcher or network listener and requires no token. The built-in chat and voice sessions do not launch this mode automatically.

The tools act on the running game. They require Elden Ring to be open through the [launcher](docs/launcher.md) with a character active, and refuse other requests without queueing them.

| Tool | Behavior |
| --- | --- |
| `list_beacons` | Reads the active beacons with their internal ID, slot, creation order and approximate map pixel. |
| `write_beacon` | Places a beacon at an overland wiki marker, such as `{"marker_id":762}`, or at a map image pixel. Never replaces an existing one. |
| `remove_beacon` | Removes a beacon by internal ID. The in-game map must be closed. |

## License

The source code is licensed under the [GNU General Public License v3.0](LICENSE). You may use, study, fork, modify and redistribute it. Anyone who distributes a modified version must also provide its source under the same license.

The app reads saves with [EldenRing SaveForge](https://github.com/oisis/EldenRing-SaveForge), also under GPL-3.0. Other dependencies keep their own licenses.

The license does not cover material that belongs to others:

- The game artwork in [static/icons](static/icons) and [static/theme](static/theme), which comes from the [Elden Ring Wiki](https://eldenring.wiki.fextralife.com/Elden_Ring_Wiki). Replace it if you need a fully free fork.
- Names and texts taken from the game or community wikis, including those in [data/wiki-review](data/wiki-review). Imported wiki content also keeps its own terms.
- The provider icons in [static/icons/melina](static/icons/melina), under the [MIT license](static/icons/melina/LICENSE-icons.txt).
