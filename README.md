# Glowterm

[![CI](https://github.com/lumiocraft/glowterm/actions/workflows/ci.yml/badge.svg)](https://github.com/lumiocraft/glowterm/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/lumiocraft/glowterm?color=555555)](https://github.com/lumiocraft/glowterm/releases/latest) [![License: MIT](https://img.shields.io/badge/license-MIT-2ea44f.svg)](LICENSE)

Dark screensaver scenes for your terminal. One small program, no install, no dependencies, no network. Windows, macOS and Linux. Free and open source (MIT).

<p align="center"><img src="assets/demo.gif" alt="Glowterm aurora scene" width="560"></p>

**1. Input.** Pick a scene and a palette.

![Input: glowterm --list](assets/1-input.png)

**2. Run.** Run it in your terminal, or export one frame to check a palette.

![Run: one exported frame](assets/2-run.png)

**3. Result.** All six scenes in the default palette.

![Six scenes](assets/scenes.png)

```
glowterm                              # aurora in your terminal, Ctrl+C to quit
glowterm --scene grid --palette rust  # synthwave in warm colors
glowterm --scene all --cycle 15       # cycle every scene
glowterm --list                       # scenes and palettes
```

## Start here

1. Download the ZIP for your system from [Releases](https://github.com/lumiocraft/glowterm/releases/latest): `glowterm-1.0.3-windows-amd64.zip` for most Windows PCs, `glowterm-1.0.3-linux-amd64.zip` for Linux, `glowterm-1.0.3-darwin-arm64.zip` for an Apple-silicon Mac, and the matching `arm64` or `amd64` file otherwise.
2. Unpack it. There is nothing to install: the ZIP holds one program.
3. Open a terminal in that folder and run it. On Windows that means PowerShell in the folder and `.\glowterm.exe`; on macOS and Linux it is `./glowterm`.

   ```
   glowterm             # aurora, Ctrl+C to quit
   glowterm --list      # every scene and palette
   glowterm --scene grid --palette rust
   ```

`Ctrl+C` stops it and your terminal is back as it was. Nothing is written to disk.

## Scenes and palettes

aurora, rain, embers, grid, plasma, rings. Palettes: amber (default), rust, toxic, ember, sand, mono. The 1.0.0 names `aura`, `neon` and `ice` still work and map to amber, rust and sand. Colors are flat: each palette has 8 solid levels, with no smooth blending between them.

Options: `--fps` (5 to 60), `--speed`, `--duration SECONDS`, `--cycle SECONDS` (with `--scene all`), `--width`, `--height`, `--export-png FILE`, `--export-gif FILE`, `--version`.

## Why it is light

Every scene is a pure function of position and time, with no particles to track and no state. It draws two pixels per character cell using half-block characters and 24-bit colour, and only redraws from the top, so CPU use stays low. Idle cost is one timer.

## Honest limits

- Needs a terminal with 24-bit colour: Windows Terminal, iTerm2, GNOME Terminal, kitty, most modern ones. The very old Windows console host may show wrong colours.
- The terminal size is re-read about once a second, so resizing the window works. A fixed `--width`/`--height` turns that off.
- Output must go to a terminal. If stdout is piped or redirected, glowterm exits with a message instead of writing escape codes (use `--export-png` or `--export-gif` to make files).
- It is a decoration, not a lock screen. It does not hide your session or lock anything.
- Tested by unit tests (every scene in every palette: deterministic, lit, moves over time, safe on tiny and huge canvases; frame layout) on Linux, Windows and macOS CI. Not tested on every terminal emulator. The preview images are rendered by the same scene code, not screen captures.

## Build it yourself

Go 1.22 or newer: `go test ./... && go build .` Pure Go, no cgo.

## Verify your download

Each release includes `SHA256SUMS.txt`. Check your ZIP before running it:

```
# Linux / macOS
sha256sum -c SHA256SUMS.txt --ignore-missing
# Windows PowerShell
Get-FileHash .\<zip-name>.zip -Algorithm SHA256
```

## License

MIT, see [LICENSE](LICENSE).

---

Made by Lumiocraft - https://github.com/lumiocraft
