# Changelog

## 1.0.2 - 2026-12-03

- Resizing the terminal window now redraws at the new size (it used to need a restart).
- `SIGTERM` restores the terminal like Ctrl+C does.
- Piping or redirecting stdout gives a clear message and exit 1 instead of writing escape codes into the pipe.

## 1.0.1

Colors and rendering look only.

- New warm palettes on a warm dark base: `amber` (default), `rust`, `sand`, with `toxic`, `ember` and `mono` unchanged. The old blue, purple and cyan palettes `aura`, `neon` and `ice` still work as names and map to amber, rust and sand.
- Colors are flat now: each palette has 8 solid levels and does not blend smoothly between them, so scenes show hard-edged bands instead of soft glows.
- Preview images (demo.gif, scenes.png, each scene PNG) re-rendered by the same scene code.

## 1.0.0

- Six scenes: aurora, rain, embers, grid, plasma, rings. Six palettes: aura, neon, toxic, ember, ice, mono.
- True-colour half-block rendering (double vertical resolution), alt screen, cursor restored on exit.
- `--scene all` cycles scenes; `--duration`, `--fps`, `--speed`; `--export-png` and `--export-gif` for previews.
