APP     := vlrun
BIN_DIR := bin
PKG     := ./cmd/cli

# SQLite driver is pure Go (modernc.org/sqlite), so no C toolchain is needed
# and every target cross-compiles with plain `go build`.
export CGO_ENABLED := 0

.PHONY: build mac linux clean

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

clean:
	rm -rf $(BIN_DIR)

FORCE:
