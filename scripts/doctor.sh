set -u

mode=$1
errors=0
warnings=0

required() {
    printf 'ERROR: %s\n' "$1" >&2
    errors=$((errors + 1))
}

optional() {
    printf 'WARNING: %s\n' "$1" >&2
    warnings=$((warnings + 1))
}

has() {
    command -v "$1" >/dev/null 2>&1
}

has "${GO:-go}" || required "Install Go 1.27.5 or newer and add it to PATH."
has node || required "Install Node.js 20 or newer."
has npm || required "Install npm for the Vue frontend."
[ -s src/views/package.json ] || required "Missing src/views/package.json. Restore the frontend sources."
[ -s go.mod ] || required "Missing go.mod. Run Make from the repository root."

if [ "$mode" = dev ] || [ "$mode" = doctor ]; then
    if [ "${OS:-}" != Windows_NT ]; then
        has "${CC:-cc}" || required "Install a C compiler for Wails."
        if has pkg-config; then
            for package in gtk+-3.0 webkit2gtk-4.1; do
                pkg-config --exists "$package" || required "Install development files for $package."
            done
        else
            required "Install pkg-config and development files for GTK 3 and WebKitGTK 4.1."
        fi
        if ! has parec || ! has pacat; then
            optional "Voice audio needs parec and pacat. Install PulseAudio utilities."
        fi
    fi
    root=${ELDEN_GUIDE_ROOT:-.}
    if [ ! -s "$root/data/sqlite/wiki.sqlite" ]; then
        optional "Wiki unavailable. Import a package or folder in the app or run make wiki-install PACKAGE=path. The desktop can open without wiki search."
    fi
    if [ ! -x "$root/$RAG_PYTHON" ] || [ ! -s "$root/data/models/embeddings/model.onnx" ] || [ ! -s "$root/data/models/embeddings/tokenizer.json" ]; then
        optional "Semantic search unavailable. Restore the Python environment and model assets or run make rag-install. Keyword search needs only the wiki database."
    fi
    has codex || optional "Generated answers and voice require the Codex CLI. Install it, add it to PATH and authenticate."
fi

if [ "$mode" = full-setup ] || { [ "$mode" = doctor ] && [ -d scripts/wiki ]; }; then
    issue=required
    if [ "$mode" = doctor ]; then issue=optional; fi
    if ! has "$PYTHON" || ! "$PYTHON" -c 'import hashlib, venv; assert hasattr(hashlib, "file_digest")' 2>/dev/null; then
        "$issue" "Full setup needs Python 3.11+ with venv. Install Python or set PYTHON to its executable."
    fi
    missing=""
    for file in full_setup.py main.go; do
        [ -s "scripts/wiki/$file" ] || missing="$missing $file"
    done
    if [ -n "$missing" ]; then
        "$issue" "Restore the local scripts/wiki/ directory for full setup. Missing tools:$missing"
    fi
    for language in en pt; do
        if [ ! -s "static/wiki/$language/manifest.jsonl" ]; then
            "$issue" "Restore static/wiki/$language/ including manifest.jsonl and the matching edition files. Empty folders do not contain wiki data."
        fi
    done
    [ -s static/wiki/manifest.jsonl ] || optional "Missing static/wiki/manifest.jsonl. Restore the pinned catalog before import to avoid discovering a potentially incompatible edition."
fi

if [ "$errors" -gt 0 ]; then
    printf '%s blocked by %s missing prerequisites. See README.md and docs/wiki-edition.md.\n' "$mode" "$errors" >&2
    exit 1
fi
printf '%s prerequisite checks passed (%s warnings).\n' "$mode" "$warnings"
