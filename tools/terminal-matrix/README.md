# Real-terminal matrix

This drives `examples/demo` and the other examples inside tmux, GNU screen, xterm, kitty, alacritty, wezterm, and foot, then records pass or fail. It is a manual live check. It is not a CI job: the emulators and an X server are not assumed on the GitHub runners. See CONTRIBUTING.md.

Build the probe and the examples from the repository root:

```bash
go build -o tools/terminal-matrix/probe ./tools/terminal-matrix
mkdir -p /tmp/df-bin
for e in hello keys unicode showcase paint split demo; do
  go build -o /tmp/df-bin/$e ./examples/$e
done
```

Then, on a machine with those terminals and a display:

```bash
python3 tools/terminal-matrix/run_matrix.py
python3 tools/terminal-matrix/run_matrix.py tmux,screen,xterm
```

`MATRIX_HOME` is where logs and the JSON report go (default `/tmp/daifuku-matrix`). `MATRIX_BINS` is the example directory (default `/tmp/df-bin`). The report is `$MATRIX_HOME/out/report.json`.

Graphics is a separate pass. It opens daifuku inside the terminal, records the detected protocol and cell size, and places a small red image when a protocol is available:

```bash
go build -o tools/terminal-matrix/probe ./tools/terminal-matrix
python3 tools/terminal-matrix/run_matrix.py graphics
```

The pass looks for kitty, wezterm, foot, and `xterm -ti vt340`. A missing binary is recorded as not installed. The JSON is `$MATRIX_HOME/out/graphics.json`. Kitty is expected to report `kitty`, foot and a Sixel xterm `sixel`, and WezTerm `kitty` (it also implements Sixel and OSC 1337; daifuku prefers Kitty when the query or the profile says so).

The width probe asks the terminal where the cursor landed and compares that to `Columns` for the detected profile, including a mode-2027 reply. GNU screen's paste check is `paste-unsupported`: the profile does not enable bracketed paste, and a screen paste must not show up as a paste event.

Apple Terminal, iTerm2, Windows Terminal, and conhost are listed in the report as not covered. This harness does not guess their results.
