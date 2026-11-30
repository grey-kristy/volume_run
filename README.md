# Volume RUN

**Volume RUN** as a simple program that get all your workouts from [Garmin Connect](https://connect.garmin.com/app/settings/personalApiToken)
site and show your weekly volumes for running/cycling/swiming

To run:

1. git clone https://github.com/grey-kristy/volume_run.git
2. cd volume_run
3. go run ./cmd/cli/main.go
4. open http://localhost:8080/

## Compiled binaries

Mac OS: [vlrun](build/vlrun_macos)

Open Terminal and type:

```bash
cd ~/Downloads/
xattr -d com.apple.quarantine vlrun_macos
chmod +x ./vlrun_macos
./vlrun_macos
```

Linux: [vlrun](build/vlrun_linux)
