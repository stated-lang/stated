GO ?= go
BIN_DIR ?= bin
STATED := $(BIN_DIR)/stated

.PHONY: all build stated run test vet check clean

all: build

build:
	@mkdir -p "$(BIN_DIR)"
	@$(GO) build -o "$(STATED)" ./cmd/stated

stated: build
	@test -n "$(INPUT)" || { echo "usage: make stated INPUT='source code or path/to/program.st'" >&2; exit 2; }
	@source=$$(mktemp); output=$$(mktemp); trap 'rm -f "$$source" "$$output"' EXIT; \
		if test -f "$(INPUT)"; then input="$(INPUT)"; else printf '%s\n' "$(INPUT)" > "$$source"; input="$$source"; fi; \
		"$(STATED)" -source "$$input" -emit-go "$$output"; \
		printf '%s\n\n' 'Stated input:'; \
		cat "$$input"; \
		printf '\n\n%s\n%s\n%s\n\n' '====================' 'Generated Go' '===================='; \
		cat "$$output"

run: stated

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

check: build test vet

clean:
	rm -f "$(STATED)"
	rmdir "$(BIN_DIR)" 2>/dev/null || true
