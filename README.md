# Volume RUN

**Volume RUN** as a simple program that get all your workouts from [Garmin Connect](https://connect.garmin.com/app/settings/personalApiToken)
site and show your weekly volumes for running/cycling/swiming

![Volume RUN screenshot](static/screen1.png)

## Download

- macOS (Intel and Apple Silicon): [vlrun_macos](https://github.com/grey-kristy/volume_run/releases/latest/download/vlrun_macos)
- Linux (x86_64): [vlrun_linux](https://github.com/grey-kristy/volume_run/releases/latest/download/vlrun_linux)

All versions are on the [Releases](https://github.com/grey-kristy/volume_run/releases) page.

Before the first run, make the file executable:

```
chmod +x vlrun_macos
```

On macOS the binary is not signed, so macOS blocks it the first time. Either right-click it and choose
Open, or remove the quarantine flag:

```
xattr -d com.apple.quarantine vlrun_macos
```

Then run `./vlrun_macos` (or `./vlrun_linux`) and open http://localhost:8080/

Your data is stored in `~/.vlrun/garmin.db`.

## Run from source

Requires [Go](https://go.dev/dl/).

1. `git clone https://github.com/grey-kristy/volume_run.git`
2. `cd volume_run`
3. `go run ./cmd/cli`
4. open http://localhost:8080/

## Build

- `make build` builds `bin/vlrun_macos` and `bin/vlrun_linux`
- `make release VERSION=v0.1.0` builds and publishes a GitHub Release (needs the [gh](https://cli.github.com/) CLI)
