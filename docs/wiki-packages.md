# Wiki packages and folders

The app can import a finished wiki package or build a wiki from any folder of pages. A package moves a finished wiki to another computer. It needs no dump, network access or edition inputs.

## Create

```sh
make wiki-pack PACKAGE=backups/wiki.zip
make wiki-pack PACKAGE=backups/wiki-full.zip IMAGES=all
```

The command reads `data/sqlite/wiki.sqlite` and refuses to overwrite an existing file. A package contains both languages, the search index, the stored vectors, the map data and images and the English revision snapshots. `IMAGES=all` adds every article image, which takes several gigabytes. Packages exclude the encoder, reviewed HTML, manifests, saves and conversations, so they cannot replace a backup of the edition inputs.

## Install

Open **Manage wikis** in the sidebar. **Import file** accepts a package, a `.sqlite` database or a zipped folder. **Import folder** accepts a folder of pages. From the terminal, run `make wiki-install PACKAGE=path` with any of them. The app reloads with the new wiki.

A database must use the current wiki schema. It holds the text in both languages, search index, stored vectors and map data. After `make wiki-standalone` it also holds every local image and the English snapshots, so the `.sqlite` file alone is a complete wiki. Close programs writing to the database first.

## Self-contained database

A database built from a folder already contains its images. For the Elden Ring edition, use the [edition tools](wiki-edition.md#local-tools), which are not in the repository. Close the app and run `make wiki-assets`, then `make wiki-standalone`. The second command converts images to WebP, keeps the original when WebP saves less than 10% and never changes the files in `static/wiki/`. It installs Pillow under `bin/images/`. Running it again adds only missing images.

The app looks for an image on disk, then in the database. If both lack it and the database knows its address, the app downloads it once to `static/wiki/assets/`. Downloads accept only the two Fextralife wiki hosts and only raster images. Set `WIKI_IMAGE_DOWNLOADS=off` in `.env` to stay offline.

Semantic search still needs the [encoder](hybrid-rag.md#embeddings) on each computer. Run `make rag-install` once. Text search works without it. After installing from the terminal, restart an open app.

## Any folder

To create a wiki for other people, follow the [database guide](../README.md#create-your-own-wiki-database). A folder needs no fixed layout. Every subfolder with pages becomes a category at the same depth, and every `.html`, `.htm`, `.md`, `.markdown` or `.txt` file becomes an article.

- **Titles.** Articles use the `title` in Markdown front matter, then their first heading, then the HTML title, then the file name. Categories use the folder name without a leading number. A one-line `index.txt` overrides it.
- **Icons.** A top-level section named like one of ours, in English or Portuguese, gets the same artwork. Examples are `Weapons`, `07-equipment` and `Itens`. Others show a folder. The names are in `src/views/utils/categoryArt.ts`.
- **Languages.** If every page is under `en/` or `pt/`, files with the same path are paired. Otherwise both languages show the same text.
- **Links and images.** Relative links open the matching article and heading. Local PNG, JPEG, WebP and GIF files are stored in the database. External links and images are not loaded.
- **Skipped.** Hidden files, symbolic links, scripts, styles, navigation and forms.

The app reads the folder once. Import it again after changing files. Folder wikis start with keyword search only. Add vectors with `make wiki-embed`. They have no interactive map or boss progress.

## Checks

Imports are untrusted. For packages, the installer accepts only known file names and sizes, compares the database with its SHA-256 digest, and checks SQLite, both catalogs and all stored HTML. Folder pages are sanitized and pass the same database checks. The digest detects damage. It does not prove who created the package.

The app shows the current step and its progress during an import. Files change only after every check passes. If a move fails, the originals return to their places. Replaced files stay in `data/sqlite/.wiki-previous/`, in one folder per edition. **Manage wikis** lists them and switches between them without copying. The trash button deletes a wiki for good after a confirmation. Deleting the wiki in use removes only its database, keeps `static/wiki/` and leaves the app without a wiki until you select or import another one.

Allow free space for the unpacked wiki in addition to the current one.
