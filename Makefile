SHELL := /bin/bash
.SHELLFLAGS := -o pipefail -ec

GOLANGCI_LINT ?= go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
GOVULNCHECK   ?= go run golang.org/x/vuln/cmd/govulncheck@v1.11.0
ACTIONLINT    ?= go run github.com/rhysd/actionlint/cmd/actionlint@v1.7.12

RACE ?= 1

.PHONY: check fmt vet lint test vuln fma lint-ci site

check: fmt vet lint lint-ci test vuln fma

fmt:
	@files=$$(go list -f '{{$$d:=.Dir}}{{range .GoFiles}}{{$$d}}/{{.}}{{"\n"}}{{end}}{{range .TestGoFiles}}{{$$d}}/{{.}}{{"\n"}}{{end}}{{range .XTestGoFiles}}{{$$d}}/{{.}}{{"\n"}}{{end}}{{range .IgnoredGoFiles}}{{$$d}}/{{.}}{{"\n"}}{{end}}' ./...); \
	if [ -z "$$files" ]; then echo "gofmt: go list found no Go files"; exit 1; fi; \
	out=$$(gofmt -l $$files site); if [ -n "$$out" ]; then echo "gofmt:"; echo "$$out"; exit 1; fi

vet:
	go vet ./...
	GOOS=js GOARCH=wasm go vet ./site

lint:
	$(GOLANGCI_LINT) run ./...

test:
	go test ./...
	GOOS=js GOARCH=wasm go test -exec="$$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./site
ifneq ($(RACE),0)
	go test -race ./...
else
	@echo "test: -race skipped (RACE=0)"
endif

vuln:
	$(GOVULNCHECK) ./...

lint-ci:
	$(ACTIONLINT) .github/workflows/*.yml

fma:
	@dir=$$(mktemp -d); trap 'rm -rf "$$dir"' EXIT; \
	for target in "GOARCH=arm64" "GOARCH=amd64 GOAMD64=v3"; do \
		for pkg in $$(go list ./...); do \
			env $$target go build -o "$$dir/pkg.a" $$pkg; \
			asm=$$(go tool objdump -s '^(main|github\.com/superiority-dev/blurb/.*)\.' "$$dir/pkg.a"); \
			fused=$$(grep -E '\bV?FN?M(ADD|SUB)' <<< "$$asm" || true); \
			if [ -n "$$fused" ]; then echo "fused multiply-add in $$pkg with $$target:"; echo "$$fused"; exit 1; fi; \
			echo "fma: none in $$pkg with $$target"; \
		done; \
	done

site:
	mkdir -p _site
	cp -rf site/index.html site/style.css site/tryit.js site/images .github/blurb-dark.svg .github/blurb-light.svg "$$(go env GOROOT)/lib/wasm/wasm_exec.js" _site/
	GOOS=js GOARCH=wasm go build -trimpath -ldflags=-s -o _site/blurb.wasm ./site
	sed -i "s|\"blurb.wasm\"|\"blurb.wasm?v=$$(sha256sum _site/blurb.wasm | cut -c1-12)\"|" _site/tryit.js
	for f in style.css tryit.js wasm_exec.js blurb-dark.svg blurb-light.svg; do \
		sed -i "s|\"$$f\"|\"$$f?v=$$(sha256sum _site/$$f | cut -c1-12)\"|" _site/index.html; \
	done
