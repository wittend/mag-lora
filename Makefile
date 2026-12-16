# mag-lora umbrella — build targets for host-side software in src/.
#
# The field client (REQ-012) is a Go program under src/ (module "maglora",
# go.mod there). Build output goes to dist/ (gitignored; REQ-015 artifacts).

GO      ?= go
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
DIST    := dist

.PHONY: client client-test dist clean

client: ## Build the static maglora binary (dist/maglora)
	cd src && CGO_ENABLED=0 $(GO) build -trimpath -ldflags "-s -w -X main.version=$(VERSION)" \
		-o ../$(DIST)/maglora ./cmd/maglora

client-test: ## Vet + unit tests for src/
	cd src && $(GO) vet ./... && $(GO) test ./...

dist: client ## Versioned artifact copy (REQ-015)
	cp -f $(DIST)/maglora $(DIST)/maglora-$(VERSION)

clean:
	rm -f $(DIST)/maglora*
