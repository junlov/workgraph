GO ?= go
RENDERCV ?= rendercv
# LinkML JSON Schema generator (edge tool). Uses .venv if present.
GEN_JSON_SCHEMA ?= $(shell command -v gen-json-schema 2>/dev/null || echo .venv/bin/gen-json-schema)
BIN ?= bin/workgraph
RECORDS ?= examples/records
RESUME ?= RES-fde-ai
OUT ?= rendered/example/$(RESUME)
KB ?=

.PHONY: help build refs schema-json vendor check check-single resolve export render ats test all clean

help:
	@echo "make build          build the workgraph CLI into $(BIN)"
	@echo "make schema-json    regenerate schema/workgraph.schema.json from the LinkML schema (needs gen-json-schema)"
	@echo "make refs           regenerate the cross-reference table from the LinkML schema"
	@echo "make vendor         fetch referenced ontologies with ohi into schema/vendor (gitignored)"
	@echo "make check          workgraph check RECORDS (directory or single YAML file)"
	@echo "make export         export RECORDS + RESUME as rendercv, markdown and json-resume into OUT"
	@echo "make render         render OUT/cv.yaml to PDF with RenderCV"
	@echo "make ats            run ATS parseability checks on the rendered PDF"
	@echo "make test           go test ./... (add KB=../my-kb/records to also check your own KB)"
	@echo "make all            build, check, export, render, ats, test"

build:
	$(GO) build -o $(BIN) ./cmd/workgraph

schema-json:
	$(GEN_JSON_SCHEMA) -t WorkgraphKnowledgeBase --indent 2 schema/workgraph.yaml > schema/workgraph.schema.json
	cp schema/workgraph.schema.json pkg/workgraph/workgraph.schema.json

refs:
	$(GO) generate ./pkg/workgraph

vendor:
	ohi install

check: build
	$(BIN) check $(RECORDS)

check-single: build
	$(BIN) check examples/workgraph_kb.example.yaml

resolve: build
	$(BIN) resolve $(RECORDS) --resume $(RESUME) --out $(OUT)/resolved.json

export: build
	$(BIN) export $(RECORDS) --resume $(RESUME) --format rendercv --out $(OUT)/cv.yaml --manifest $(OUT)/manifest.json
	$(BIN) export $(RECORDS) --resume $(RESUME) --format markdown --out $(OUT)/resume.md
	$(BIN) export $(RECORDS) --resume $(RESUME) --format json-resume --out $(OUT)/resume.json

render: export
	cd $(OUT) && $(RENDERCV) render cv.yaml

ats: render
	$(BIN) ats $(OUT)/rendercv_output/*.pdf --kb $(RECORDS)

test: build
	$(GO) test ./... $(if $(KB),-kb $(KB),)

all: check check-single resolve ats test

clean:
	rm -rf rendered bin
