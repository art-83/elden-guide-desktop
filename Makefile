.DEFAULT_GOAL := help
GO ?= go
export PATH := $(CURDIR)/bin/node_modules/.bin:$(PATH)
# Local maintenance tools stay out of Git and add their own targets.
-include scripts/wiki/tools.mk
GO_SOURCES := $(wildcard scripts/wiki scripts/memory_telemetry scripts/ai/benchmarks) src/main.go src/cmd src/core src/contracts src/models src/services tests/backend
WAILS := bin/wails$(if $(filter Windows_NT,$(OS)),.exe)
STATICCHECK := bin/staticcheck$(if $(filter Windows_NT,$(OS)),.exe)
NPM_INSTALL := npm --prefix src/views install --no-audit --no-fund
UNIT := $(patsubst %/,%,$(sort $(dir $(wildcard tests/backend/*/unit/*_test.go))))
INTEGRATION := $(wildcard tests/backend/*/integration)
GO_PACKAGES := ./... $(WIKI_UNIT) $(WIKI_INTEGRATION)
PROFILE := coverage/backend.out

.PHONY: lint lint-go lint-view fmt-check tools install view-build dev help deps build windows test unit integration race coverage vet fmt check

help::
	@printf '%-18s %s\n' 'make doctor' 'Check desktop prerequisites and optional wiki and AI files'
	@printf '%-18s %s\n' 'make full-setup' 'Prepare every dependency and the encoder. Import a wiki in the app'
	@printf '%-18s %s\n' 'make rag-install' 'Install the optional embedding encoder' 'make wiki-embed' 'Build or resume embeddings in wiki.sqlite' 'make rag-test' 'Test the local encoder'
	@printf '%-18s %s\n' 'make dev' 'Build and launch the Wails window' \
		'make watch' 'Launch the window, refresh the interface and rebuild Go on every change' \
		'make beacon-mod' 'Build the beacon library embedded in the desktop executable' \
		'make wiki-map-embed' 'Refresh multilingual map vectors in the wiki database' \
		'make wiki-build' 'Write a folder of pages to a new database (SOURCE=folder DATABASE=file.sqlite)' \
		'make wiki-check' 'Compare a database with the README contract (DATABASE=file.sqlite)' \
		'make wiki-pack' 'Write the prepared wiki to a package (PACKAGE=file.zip, IMAGES=all for every image)' \
		'make wiki-install' 'Install a wiki package or a folder of pages (PACKAGE=path)' \
		'make view-build' 'Type-check and build the Vue interface' \
		'make install' 'Install tools, Go and frontend dependencies' \
		'make hooks' 'Enable the Git hooks in .githooks/' \
		'make install-go' 'Populate vendor from the Go module' \
		'make install-view' 'Install frontend dependencies' \
		'make deps' 'Rebuild vendor from go.mod' \
		'make build' 'Compile all Go packages' \
		'make windows' 'Cross-compile backend tests for Windows (amd64)' \
		'make test' 'Run all Go tests' \
		'make unit-view' 'Run frontend unit tests' \
		'make unit' 'Run backend and interface asset unit tests' \
		'make integration' 'Run backend integration tests' \
		'make race' 'Run all tests with the race detector' \
		'make coverage' 'Generate backend coverage reports in coverage/' \
		'make vet' 'Run Go static analysis' \
		'make tools' 'Prepare Staticcheck and Deno' \
		'make lint' 'Run Go and frontend linters' \
		'make lint-go' 'Run go vet and Staticcheck' \
		'make lint-view' 'Lint TypeScript and type-check Vue' \
		'make fmt-check' 'Check Go and frontend formatting' \
		'make fmt' 'Format Go, Vue, TypeScript, HTML and CSS' \
		'make check' 'Run static analysis and tests'

GUARD = GO="$(GO)" PYTHON="$(PYTHON)" RAG_PYTHON="$(RAG_PYTHON)" sh scripts/doctor.sh $@
.PHONY: doctor

doctor:
	@$(GUARD)

# Never creates or replaces a wiki. It only adds missing vectors to an imported one.
.PHONY: full-setup
full-setup:
	@$(GUARD)
	$(MAKE) install
	$(MAKE) rag-install
	@if [ -s data/sqlite/wiki.sqlite ]; then $(MAKE) wiki-embed; \
	else echo 'Ready. Run make dev and import a wiki in Manage wikis.'; fi

.PHONY: wiki-build wiki-check
wiki-build wiki-check: export WIKI_SOURCE = $(SOURCE)
wiki-build wiki-check: export WIKI_DATABASE = $(DATABASE)
wiki-build:
	@$(GO) run ./src/cmd/wiki build -source "$$WIKI_SOURCE" -out "$$WIKI_DATABASE"

wiki-check:
	@$(GO) run ./src/cmd/wiki check -file "$$WIKI_DATABASE"

.PHONY: wiki-pack wiki-install
IMAGES ?= maps
wiki-pack wiki-install: export WIKI_PACKAGE = $(PACKAGE)
wiki-pack:
	@$(GO) run ./src/cmd/wiki pack -images "$(IMAGES)" -out "$$WIKI_PACKAGE"

wiki-install:
	@$(GO) run ./src/cmd/wiki install -file "$$WIKI_PACKAGE"

.PHONY: install-go install-view
install:
	@$(GUARD)
	$(MAKE) tools install-go install-view hooks

.PHONY: hooks
hooks:
	@if git rev-parse --git-dir >/dev/null 2>&1; then git config core.hooksPath .githooks; fi

install-go:
	$(GO) mod vendor

install-view:
	$(NPM_INSTALL)

view-build:
	$(NPM_INSTALL)
	npm --prefix src/views run build

.PHONY: beacon-mod
beacon-mod:
	sh src/native/beacon_mod/build.sh

dev:
	@$(GUARD)
	@if command -v clang >/dev/null && command -v lld-link >/dev/null && [ -d /usr/include/wine/windows ]; then $(MAKE) beacon-mod; fi
	$(MAKE) view-build
	@$(GO) list -mod=vendor -deps -tags desktop,production,webkit2_41 ./src/core/desktop >/dev/null 2>&1 || $(MAKE) deps
	mkdir -p bin
	$(GO) build -tags desktop,production,webkit2_41 -o bin/elden-guide$(if $(filter Windows_NT,$(OS)),.exe) ./src
	./bin/elden-guide$(if $(filter Windows_NT,$(OS)),.exe)

# The version follows go.mod, so the tool always matches the library.
$(WAILS): go.mod
	GOBIN="$(CURDIR)/bin" $(GO) install github.com/wailsapp/wails/v2/cmd/wails@$$($(GO) list -mod=mod -m -f '{{.Version}}' github.com/wailsapp/wails/v2)
	@touch $@

# Wails builds from projectdir but launches from the working directory, so it runs inside src.
# Naming src in reloaddirs instead would reload the whole page on each interface change.
define WATCH_CONFIG
const { readFileSync, writeFileSync } = require('fs')
const { projectdir, assetdir, ...config } = JSON.parse(readFileSync('wails.json', 'utf8'))
Object.assign(config, { 'build:dir': '../bin/watch', wailsjsdir: '../bin/watch' })
writeFileSync('src/wails.json', JSON.stringify(config, null, 2))
endef
export WATCH_CONFIG

.PHONY: watch
watch:
	@$(GUARD)
	@$(MAKE) $(WAILS)
	@[ -f src/views/dist/index.html ] || $(MAKE) view-build
	@node -e "$$WATCH_CONFIG"
	cd src && ELDEN_GUIDE_ROOT="$${ELDEN_GUIDE_ROOT:-$(CURDIR)}" ../bin/wails dev -m -nosyncgomod -s -skipbindings -tags webkit2_41

deps:
	$(GO) mod tidy
	$(GO) mod vendor

build:
	$(GO) build ./...

windows:
	mkdir -p build/windows
	GOOS=windows GOARCH=amd64 $(GO) build ./...
	@for dir in $(UNIT) $(INTEGRATION) $(patsubst ./%,%,$(WIKI_UNIT) $(WIKI_INTEGRATION)); do \
		GOOS=windows GOARCH=amd64 $(GO) test -c -o "build/windows/$$(echo "$$dir" | tr / -).exe" "./$$dir" || exit 1; \
	done

test:
	$(GO) test $(GO_PACKAGES)

.PHONY: unit-view
unit-view:
	deno test --allow-env=NODE_ENV --config src/views/deno.json tests/frontend

unit:
	$(GO) test $(addprefix ./,$(addsuffix /...,$(UNIT))) $(WIKI_UNIT)

integration:
	$(GO) test $(addprefix ./,$(addsuffix /...,$(INTEGRATION))) $(WIKI_INTEGRATION)

race:
	$(GO) test -race $(GO_PACKAGES)

coverage:
	mkdir -p coverage
	$(GO) test -coverpkg=./src/... -coverprofile=$(PROFILE) $(GO_PACKAGES)
	$(GO) tool cover -func=$(PROFILE)
	$(GO) tool cover -html=$(PROFILE) -o coverage/backend.html

vet:
	$(GO) vet $(GO_PACKAGES)

$(STATICCHECK):
	mkdir -p bin
	GOBIN="$(CURDIR)/bin" $(GO) install honnef.co/go/tools/cmd/staticcheck@v0.8.2

tools: $(STATICCHECK)
	@command -v deno >/dev/null || npm --prefix bin install --no-save --no-package-lock --no-audit --no-fund deno@2.9.9
	deno --version

lint-go: vet $(STATICCHECK)
	$(STATICCHECK) $(GO_PACKAGES)
	$(STATICCHECK) -tags desktop,production,webkit2_41 ./src/core/desktop

lint-view:
	npm --prefix src/views run lint

lint: lint-go lint-view

fmt-check:
	@files=$$(gofmt -l $(GO_SOURCES)) && { test -z "$$files" || { echo "$$files"; exit 1; }; }
	npm --prefix src/views run format:check

fmt:
	gofmt -w $(GO_SOURCES)
	npm --prefix src/views run format

check: vet test

PYTHON ?= python3
RAG_PYTHON := bin/rag/env/$(if $(filter Windows_NT,$(OS)),Scripts/python.exe,bin/python)
.PHONY: rag-install wiki-embed rag-test

$(RAG_PYTHON):
	$(PYTHON) -m venv bin/rag/env

rag-install: $(RAG_PYTHON)
	$(RAG_PYTHON) -B -m src.core.ai.embeddings.setup $(if $(filter 1,$(FORCE)),--force)

wiki-embed:
	$(RAG_PYTHON) -B -m src.core.ai.embeddings.build $(EMBED_ARGS)

ifneq ($(wildcard scripts/ai/benchmarks),)
.PHONY: rag-eval
rag-eval:
	$(GO) run ./scripts/ai/benchmarks/rag $(EVAL_ARGS)
endif

rag-test:
	$(RAG_PYTHON) -B -m unittest discover -s tests/backend/wiki/unit -p 'test_*.py'


.PHONY: wiki-map-embed
wiki-map-embed:
	$(RAG_PYTHON) -B -m src.core.ai.embeddings.map_index
