# Elden Guide Desktop

These guidelines apply to the entire repository.

## Development

- Make incremental changes. Keep each change focused on the requested behavior.
- Write code, error messages, tests and documentation in English. Prefer clear names over comments.
- Keep the backend compatible with Linux and Windows. Isolate platform-specific code in files with the appropriate Go suffix, such as `_linux.go` and `_windows.go`.
- Treat saves as read-only. Parse stable temporary copies, clean them up after use and retain the last valid snapshot if a read fails. Keep personal paths, saves and local configuration out of Git.

## Architecture

- Define shared interfaces in `src/contracts` and domain structs in `src/models`. Keep SaveForge-specific types inside the save reader adapter.
- Initialize shared dependencies in `src/core/lifecycle.go`. Inject them into services and stop background work on shutdown.
- Implement each independent operation in `src/services/<domain>` using `contracts.Service` with `Execute(args ...any) (any, error)`. Register frontend operations in the lifecycle through `FunctionInterface`.
- Keep business rules in services. The Wails gateway receives `Execute(name string, args []any)` and forwards the arguments to the registered service. The lifecycle starts save discovery in the background and watches automatically when it finds exactly one save directory.

## Testing

- Add or update unit tests with every implementation. Cover expected behavior, edge cases and failures. Include a regression test for each bug fix.
- Put backend unit tests in `tests/backend/<area>/unit/` and integration tests in `tests/backend/<area>/integration/`. Use synthetic data and temporary directories so tests run without a game installation or personal saves.
- Run `make fmt`, `make lint` and `make check` after changing code. Use `make race` for concurrent code and `make windows` for platform-specific changes.
- The Git hooks run `make fmt-check` and `make lint` before each commit, then `make check` and `make unit-view` before each push. They check the working tree. Fix failures instead of using `--no-verify`.
- Report what ran and any limitations. Cross-compilation checks the build. The CI workflow in `.github/workflows/ci.yml` runs the hooks on Linux and the Go tests on Windows. Put new formatting, lint or test commands in the hooks so both stay equal.

## Setup and workflow

- For a fresh checkout, use `make full-setup`, then `make dev`. `make full-setup` must never create, dump or replace a wiki. Users import one in the app. Hybrid search also requires the [encoder runtime and model files](docs/hybrid-rag.md).
- Git ignores `scripts/wiki/`, its tests and `scripts/wiki/tools.mk`, which adds the edition targets to Make. On a computer that has them, use `make wiki-rebuild` with [edition inputs](docs/wiki-edition.md) available. The command prepares dependencies and the wiki. It does not launch the desktop or authenticate Codex.
- Run `make wiki-dump`, or `make wiki-rebuild` when it would rebuild the database, only with explicit authorization from the project maintainer.
- The first successful run records hashes in `bin/full-setup.json`. Subsequent runs check dependencies, model checksums, HTML inputs, processing code and database contents. A staged database replaces the current file only after indexing and validation succeed. Close readers before rebuilding and restart the app after publication.
- `FORCE=1` reruns dependency installers, downloads model assets and all pinned article revisions again and regenerates every embedding. Reserve it for intentional reprocessing. A new source edition requires updated manifests and matching translations.
- Git also ignores `scripts/ai/` and `scripts/memory_telemetry/`. Do not make versioned code or tests depend on any ignored script. Only `scripts/doctor.sh` is versioned. `make rag-eval` exists only when `scripts/ai/benchmarks/` is present.
- Run `make rag-test` after changing the encoder or setup logic. The local tool tests under `_tools` run through Make when `scripts/wiki/tools.mk` exists. Plain `go test ./...` skips those directories.

## Makefile commands

Run these commands from the repository root.

| Command | Purpose |
| --- | --- |
| `make full-setup` | Prepare every dependency and the encoder. Adds missing vectors to an imported wiki and never creates one. |
| `make doctor` | Check desktop prerequisites and optional wiki, encoder and Codex files without installing anything. |
| `make wiki-build SOURCE=folder DATABASE=file.sqlite` | Write a folder of pages to a new self-contained database. |
| `make wiki-check DATABASE=file.sqlite` | Compare a database with the [contract](README.md#database-contract). |
| `make wiki-pack PACKAGE=file.zip` | Write the prepared wiki to a [package](docs/wiki-packages.md). `IMAGES=all` adds the article images. |
| `make wiki-install PACKAGE=path` | Validate a package or a folder of pages and replace the local wiki. |
| `make wiki-embed` | Rebuild or resume the vector index. |
| `make view-build` | Install npm dependencies, check TypeScript and build the Vue interface. |
| `make beacon-mod` | Build the C beacon library embedded in the desktop executable. |
| `make dev` | Build the Wails window and launch it from the repository root. |
| `make watch` | Open the desktop app and apply source changes without restarting it by hand. |
| `make help` | List available commands. |
| `make rag-install` | Install the optional multilingual embedding encoder and Python dependencies. |
| `make rag-test` | Check the encoder, its installer, the index builder and available local tools. |
| `make install` | Prepare lint tools, Go dependencies in `vendor/` and npm packages in `src/views/node_modules/`. |
| `make hooks` | Enable the Git hooks in `.githooks/`. Included in `make install`. |
| `make install-go` | Regenerate vendored Go dependencies. |
| `make install-view` | Install frontend packages in `src/views/`. |
| `make deps` | Sync the Go module and regenerate `vendor/`. |
| `make tools` | Install Staticcheck locally and use system Deno or install it under `bin/`. |
| `make fmt` | Format Go and frontend sources using gofmt and Deno. |
| `make fmt-check` | Check formatting without changing files. |
| `make lint-go` | Run go vet and Staticcheck, including the desktop package. |
| `make lint-view` | Lint TypeScript and check Vue types with vue-tsc. |
| `make lint` | Run both lint targets. |
| `make vet` | Run Go static analysis. |
| `make unit-view` | Test wiki navigation and title search with Deno. |
| `make unit` | Run backend and interface asset unit tests. |
| `make integration` | Run backend integration tests. |
| `make test` | Run all Go tests. |
| `make check` | Run static analysis and all Go tests. |
| `make race` | Run all Go tests with the race detector. |
| `make coverage` | Generate `coverage/backend.out` and `coverage/backend.html` for the current OS. |
| `make build` | Compile Go packages. |
| `make windows` | Cross-compile for Windows amd64 and write test binaries to `build/windows/`. |

These targets exist only with the local `scripts/wiki/` tools.

| Command | Purpose |
| --- | --- |
| `make wiki-rebuild` | Rebuild the edition incrementally and replace the wiki. |
| `make wiki-rebuild FORCE=1` | Reprocess all stages against the pinned edition. |
| `make wiki-assets` | Download or resume local images and rebuild revision-specific page indexes after publishing the wiki. |
| `make wiki-standalone` | Store local images as WebP and English snapshots in the wiki database, so the file works alone. |
| `make wiki-maps` | Import cached or remote base game maps and markers into the prepared SQLite wiki. |
| `make wiki-import` | Import or resume [wiki HTML](docs/wiki-discovery.md) with ten workers by default. |
| `make wiki-dump` | Rebuild SQLite from the [HTML edition](docs/wiki-edition.md) and clear vectors. |

## Desktop

Use one Go module at the repository root. Keep `wails.json` there, the desktop entry point in `src/main.go` and desktop window setup in `src/core/desktop/`. Keep Go code out of `src/views/`. The Vite root is `src/views/app`, with `index.html` and `main.ts`. Under `src/views`, keep pages in `pages/`, reusable Vue components in `components/` and shared Tailwind CSS in `styles/tailwind.css`. Keep bundled icons and character art in `static/icons/` and page backgrounds in `static/theme/background/` and frames, dividers and title ornaments in `static/theme/ui/`. Vite embeds them in the build. Keep the application bootstrap in `app/`, screen composition in `pages/`, reactive state and lifecycle hooks in `composables/`, with those used by more than one component in `composables/shared/`. Shared composables must not duplicate state or downloads between callers. Keep Wails and asset requests in `services/`, data types in `types/` and transformation helpers in `utils/`. Group frontend tests by responsibility under `tests/frontend/` and run `make unit-view` after frontend changes. Vite writes the embedded assets to `src/views/dist`. Run `make dev` to rebuild and open the desktop app, or `make watch` to apply changes as you edit. `make watch` generates the ignored `src/wails.json` from the root file. For browser-only development, run `npm run dev` in `src/views` after installing dependencies. The first build needs access to npm and the Go module proxy. On Linux, install GTK 3 and WebKitGTK 4.1 development packages. Run `make install` and `make view-build` before compiling with the desktop tag. Backend tests do not require a frontend build.

## Local dependencies

After cloning the repository, run `make install` from the project root. Go copies the external packages used by the application and its tests into `vendor/`. If the project has no external dependencies, Go may skip creating this directory.

To add or update a dependency, run `go get module@version`. After updating your imports, sync the dependencies and run the tests.

```sh
go mod tidy
go mod vendor
make test
```

Go automatically uses `vendor/` for builds and tests when the directory exists. Module downloads still use the shared Go cache.

Commit `go.mod` and, when present, `go.sum`. Git ignores `vendor/` because Go can regenerate it from the project's dependencies.

## Wiki and Codex

Keep the desktop runtime in `src/`, the public wiki commands in `src/cmd/wiki/` and the index builder in `src/core/ai/embeddings/`. The Elden Ring edition tools stay in the ignored `scripts/wiki/`. The installed application must work without the scripts and tests directories.

Treat [wiki packages](docs/wiki-packages.md) as untrusted. Validate the whole import, including stored HTML, before replacing local files. Do not assume fixed category paths. Folder imports keep the layout they come with. Update the README contract, `bundle.Check` and their tests together with any change to the database format.

Keep `wiki.article`, `wiki.catalog`, `wiki.search` and `wiki.section` offline. Only the image handler may download, limited to missing wiki images from the approved hosts. Outside the wiki, the setup page may download only the pinned me3 release, after a click and with its size and digest checked. It must never install Codex or Antigravity. Portuguese text defaults to adaptive retrieval and voice defaults to hybrid. For text chat, only `wiki.ask` sends the question and selected passages to Codex. Use the persistent app-server by default or `WIKI_CODEX_TRANSPORT=exec` for a separate process. Keep prompts out of command arguments. Never attach save snapshots or local paths. Test with synthetic data and fake processes. See [wiki search and answers](docs/hybrid-rag.md) and [prompt flow](docs/prompt-flow.md).

## Game integration

Write the application, launcher, MCP tools and tests in Go. Use C only for the library in `src/native/beacon_mod/`, which runs inside the game process and is embedded in the Go executable.

Never write to the game directory or edit save files. Act on the game only while it is open through the launcher with the beacon library loaded and a character active. Refuse other requests without queueing them. See [game launcher](docs/launcher.md).

## Voice chat

Start microphone capture only after an explicit call request. Calls default to Brazilian Portuguese and send audio, messages and relevant passages to Codex. Poll `voice.state` while connected and call `voice.stop` on panel close. Muting sends silence while keeping the device open. Release audio on disconnect and application shutdown. Use synthetic audio and a local peer for routine tests. See [voice session behavior](docs/voice.md).
