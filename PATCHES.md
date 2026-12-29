# Changes from upstream

This is the Asciiverse packaging of a nonogram game for the terminal by Lazy Ants,
[lazy-ants/picross-cli](https://github.com/lazy-ants/picross-cli), in Go (MIT,
`LICENSE`). Upstream is the `upstream` remote; this build is its v0.2.0 (December
26, 2026). The `asciiverse` branch carries the changes below. The fourteen
pictures, the solver, the hints and the way it plays are upstream's.

## Code

- **Name**: the game is called Nonograms, its program `nonograms`, and its
  variable for the progress file `NONOGRAMS_PROGRESS`. The Go module keeps
  upstream's path, so merges stay easy. `cmd/nonograms/names_test.go` (new) reads
  every text a player can see and fails on the old name.
- **Windows** (`internal/ui/term.go`, `term_windows.go`, `term_other.go`): the
  terminal is driven by golang.org/x/term instead of the `stty` command, so the
  game also runs on Windows.
- **State folder** (`internal/game/progress.go`): progress is kept in
  `$XDG_STATE_HOME/nonograms`, else `~/.local/state/nonograms` (Windows:
  `%LOCALAPPDATA%\nonograms`), not in the config folder. Progress of upstream's
  edition is copied once.
- **Window size** (`internal/ui/window.go`, new; `menu.go`, `render.go`,
  `session.go`): the line of keys is 102 columns long and broke anywhere in a
  smaller window, and the list with a solved picture below it needed 33 rows. Keys
  and messages now break between words, the picture stands beside the list, low
  windows get a board without blank lines, the screen is drawn again when the
  window changes, and a window that is too small says so. Everything fits 60x23.
- **Rules** (`internal/ui/rules.go`, new): `?` shows the rules and all keys; the
  clock stands still meanwhile.
- **Titles** (`internal/ui/label.go`, new): the list, the board and `-list` say
  "Puzzle 6" until it is solved, because the title gives the picture away.
- **Closed window** (`internal/ui/app.go`, `loop.go`): the board is saved when the
  window is closed or the program is told to end, not only on `q` and Ctrl+C.
- **Session log** (`internal/ui/log.go`, new): `LOG_LEVEL=info` writes the events
  of a session to stderr, `debug` also every key and the board's state after it.
- American spelling in texts on screen; the usage text is ours.

The game opens no connections, makes no sound and looks for no updates.

## Packaging

- Upstream's workflow, Dependabot and pictures (`docs/`, which show the old name)
  are removed on this branch.
- `.github/workflows/asciiverse-release.yml`, `asciiverse/build.sh` (new): av
  archives for Linux (static), macOS and Windows, on x86-64 and ARM64, plus
  SHA256SUMS, on a `*-av.*` tag.
- `.github/workflows/asciiverse-smoke.yml`, `asciiverse/smoke-local.py`,
  `asciiverse/play-check.py`, `asciiverse/nono.py` (new): hub's smoke test against
  this repo's own release, then all fourteen puzzles in the real program by script.
  It reads the numbers off the screen and proves with a solver of its own that they
  allow exactly one picture.
- `asciiverse/record-preview.py` (new): the catalog preview.
- `asciiverse/nonograms.toml`, `.md`, `.cast` (new): the catalog manifest, store
  page and preview.
- `README.md` is about this edition; `CLAUDE.md`, `PATCHES.md` and `UPSTREAM.md`
  are new.
