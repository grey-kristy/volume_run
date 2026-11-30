APP     := vlrun
BIN_DIR := bin
PKG     := ./cmd/cli

# SQLite driver is pure Go (modernc.org/sqlite), so no C toolchain is needed
# and every target cross-compiles with plain `go build`.
export CGO_ENABLED := 0

.PHONY: build mac linux release check-version clean

build: mac linux

mac: $(BIN_DIR)/$(APP)_macos

linux: $(BIN_DIR)/$(APP)_linux

$(BIN_DIR)/$(APP)_macos: $(BIN_DIR)/$(APP)-arm64 $(BIN_DIR)/$(APP)-amd64
	lipo -create -output $@ $^
	lipo -info $@

$(BIN_DIR)/$(APP)-arm64: FORCE
	@mkdir -p $(BIN_DIR)
	GOOS=darwin GOARCH=arm64 go build -o $@ $(PKG)

$(BIN_DIR)/$(APP)-amd64: FORCE
	@mkdir -p $(BIN_DIR)
	GOOS=darwin GOARCH=amd64 go build -o $@ $(PKG)

$(BIN_DIR)/$(APP)_linux: FORCE
	@mkdir -p $(BIN_DIR)
	GOOS=linux GOARCH=amd64 go build -o $@ $(PKG)

# Usage: make release VERSION=v0.1.0
# Builds the binaries and publishes them as a GitHub Release (needs the gh CLI, logged in).
check-version:
	@echo "$(VERSION)" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+$$' || { echo "VERSION must look like v0.1.0 (got '$(VERSION)')"; exit 1; }

release: check-version build
	@git diff --quiet HEAD || { echo "commit your changes first"; exit 1; }
	@test -z "$$(git log @{u}..HEAD --oneline)" || { echo "push your commits first"; exit 1; }
	gh release create $(VERSION) $(BIN_DIR)/$(APP)_macos $(BIN_DIR)/$(APP)_linux \
		--target $$(git rev-parse HEAD) --title $(VERSION) --generate-notes

clean:
	rm -rf $(BIN_DIR)

FORCE:
