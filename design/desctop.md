# Plan: native macOS version with Wails (keeping the terminal version)

## How it works

Wails v2 lets you plug an ordinary Go `http.Handler` into the app window
(`options.AssetServer{Handler: …}`). That means the window can serve the existing
`/api/*` routes and `index.html` as they are, and the five `fetch('/api/...')`
calls in `static/index.html` keep working without edits. Both versions share one
router, so the terminal and Mac builds can't drift apart.

The more usual Wails approach is to call Go functions from JavaScript
(`window.go.main.App.Weeks()`), but that would mean rewriting the frontend for no
real gain. It can be adopted later, one endpoint at a time.

## Target layout

```
cmd/
  cli/main.go          # terminal version: flags, ListenAndServe (unchanged behaviour)
  desktop/             # Mac version (Wails project)
    main.go            # wails.Run(... AssetServer{Assets: static.FS, Handler: server.New(st, gc)})
    wails.json
    build/darwin/      # Info.plist, appicon.png
internal/
  server/server.go     # NEW: New(st, gc) http.Handler, the mux moved out of cli/main.go
  garmin/ handlers/ model/ store/   # unchanged
static/
  index.html
  embed.go             # NEW: package static; //go:embed index.html; var FS embed.FS
```

## Phases

### Phase 0: Prep (small, do first)
- Add `garmin.key` to `.gitignore`. It's currently untracked and would be easy to
  commit by accident.
- Embed `static/` with `go:embed`. Right now the CLI uses `http.Dir("static")`,
  so it only works when started from the repo folder. Embedding fixes that and
  makes the terminal version a single binary too.

### Phase 1: Shared router
- Move the mux setup from `cmd/cli/main.go` into `internal/server.New(st, gc)`.
- `cmd/cli/main.go` keeps its `-addr` and `-db` flags and calls `server.New`.
- Check: `go run ./cmd/cli` behaves exactly as it does today.

### Phase 2: Wails app
- `go install github.com/wailsapp/wails/v2/cmd/wails@latest`, then `wails doctor`.
- Create `cmd/desktop/main.go` and set up `wails.json` to skip the npm build,
  since the frontend is plain HTML. First thing to check: that Wails builds
  cleanly from a subfolder with `go.mod` at the repo root. If it doesn't, put
  `wails.json` at the root and point it at `cmd/desktop`.
- Mac-specific settings:
  - **DB location:** `./db/garmin.db` breaks inside a `.app`, so use
    `~/Library/Application Support/VolumeRun/garmin.db` (via `os.UserConfigDir()`).
  - **API key:** apps opened from Finder don't see shell environment variables,
    so `GARMIN_PERSONAL_API_KEY` won't reach them. The key-entry screen already
    handles that. Optionally save the key in the macOS Keychain
    (`github.com/zalando/go-keyring`) so users don't paste it on every launch.
    The CLI keeps its current in-memory/env behaviour.
  - **Logs:** `log.Printf` output disappears in a `.app`, so write logs to
    `~/Library/Logs/VolumeRun.log`.
- Check: `wails dev` opens a window and Sync, Weeks and Activities all work.

### Phase 3: Build a single downloadable file
- `wails build -platform darwin/universal` produces `VolumeRun.app`, one app for
  both Apple Silicon and Intel. The `mattn/go-sqlite3` library uses cgo, which
  works here because Apple's compiler builds both chip types. If cgo becomes a
  problem, `modernc.org/sqlite` (pure Go) can replace it with no other changes.
- A `.app` is really a folder, so package it as a **`.dmg`** (with `create-dmg`)
  or a `.zip`.

### Phase 4: Signing (decides how easy it is for others to open)
- **Unsigned (free):** macOS blocks the app on first launch. Users have to
  right-click → Open, or run `xattr -dr com.apple.quarantine VolumeRun.app`.
  Fine for friends, rough for strangers.
- **Signed and notarized:** needs an Apple Developer account ($99/year). Sign
  with a Developer ID certificate, notarize with `xcrun notarytool submit --wait`,
  then `xcrun stapler staple`. After that the app opens normally on any Mac.

### Phase 5: Release automation (optional)
- Add a `Makefile` with `make cli` and `make mac`.
- Add a GitHub Actions job on a `macos` runner: on a pushed tag, build the
  universal app, sign and notarize it if the secrets are set, build the DMG, and
  attach it to a GitHub Release. The same job can also attach CLI binaries for
  `darwin/arm64` and `darwin/amd64`.

## Open decisions
1. **Wails v2 or v3:** v2 recommended because it's the stable release. v3 changes
   the API; choose it only if it has a final release by the time work starts.
2. **Signing:** pay for the Apple Developer account? This decides whether
   Phase 4 is real signing or just instructions for users.
3. **Keychain:** should the Mac app remember the Garmin key between launches?
