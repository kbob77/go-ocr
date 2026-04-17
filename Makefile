VERSION_FILE := VERSION
VERSION := $(shell cat $(VERSION_FILE) 2>/dev/null || echo "0.1.0")
MAJOR := $(word 1,$(subst ., ,$(VERSION)))
MINOR := $(word 2,$(subst ., ,$(VERSION)))
PATCH := $(word 3,$(subst ., ,$(VERSION)))

.PHONY: build test test-verbose test-race lint clean version bump-patch bump-minor bump-major

build:
	go build ./cmd/ocr/

test:
	go test ./...

test-verbose:
	go test -v ./...

test-race:
	go test -race ./...

lint:
	golangci-lint run

clean:
	rm -f ocr

version:
	@cat $(VERSION_FILE) 2>/dev/null || echo "0.1.0"

bump-patch:
	@echo "$(MAJOR).$(MINOR).$(shell expr $(PATCH) + 1)" > $(VERSION_FILE)
	@echo "Bumped to $$(cat $(VERSION_FILE))"

bump-minor:
	@echo "$(MAJOR).$(shell expr $(MINOR) + 1).0" > $(VERSION_FILE)
	@echo "Bumped to $$(cat $(VERSION_FILE))"

bump-major:
	@echo "$(shell expr $(MAJOR) + 1).0.0" > $(VERSION_FILE)
	@echo "Bumped to $$(cat $(VERSION_FILE))"
