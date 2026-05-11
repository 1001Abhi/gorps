# gorps

A small Rock-Paper-Scissors desktop app for macOS, Linux, and Windows.
Written in Go with [Fyne](https://fyne.io).

## Install

Two options: grab a prebuilt binary, or build it yourself.

### Download a prebuilt binary

Pick the file for your OS from the [latest release](https://github.com/1001Abhi/gorps/releases/latest):

- **macOS** — `gorps-darwin.zip`. Unzip, drag `gorps.app` to Applications, then right-click → Open the first time.
- **Linux** — `gorps-linux-amd64.tar.xz`. `tar -xf` it and run `./usr/local/bin/gorps`.
- **Windows** — `gorps-windows-amd64.exe`. Double-click. On SmartScreen → More info → Run anyway.

The binaries aren't code-signed, so macOS and Windows show a one-time warning. The steps above bypass it.

### Build it yourself

You'll need Go 1.24+ and a C toolchain (Fyne uses CGo):

- macOS: `xcode-select --install`
- Linux: `sudo apt install build-essential libgl1-mesa-dev xorg-dev`
- Windows: install [MSYS2](https://www.msys2.org/) and `pacman -S mingw-w64-x86_64-gcc`

Then:

```bash
git clone https://github.com/1001Abhi/gorps.git
cd gorps
go run .                                          # just play
go install fyne.io/tools/cmd/fyne@latest          # for packaging
./scripts/build.sh                                # builds dist/* for your OS
```

`./scripts/build.sh` detects your OS and produces one of:

- `dist/gorps-darwin.zip` (a `gorps.app` bundle)
- `dist/gorps-linux-amd64.tar.xz`
- `dist/gorps-windows-amd64.exe`

Stamp a version with `VERSION=v1.0.0 ./scripts/build.sh`.

## How to play

Pick a match mode (Best of 3 / 5 / 7 / Endless), click Rock, Paper, or Scissors.
The scoreboard and last-round caption update as you play. When someone clinches,
a dialog asks if you want to play another match. **Reset** restarts at any time.

## Releases

Push a `v*` tag and GitHub Actions builds all three OS bundles in parallel and
attaches them to a Release.

## License

MIT.
