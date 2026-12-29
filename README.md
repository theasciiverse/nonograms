# Nonograms

Fourteen little pictures, each hidden in an empty grid. The numbers along the
edge say which squares to fill; fill the right ones and a cat looks back at you.
Every picture was drawn by hand, and every one has exactly one solution.

    Coffee  7x5  1:34

               1  1  1      1
            4  1  1  1  4   1  3
        5  ██ ██ ██ ██ ██   ×  ×
      1 3  ██  ×  ×  × ██  ██ ██
    1 1 1  ██  ×  ×  × ██   × ██
      1 3   ·  ·  ·  ·  ·   ·  ·
        3   ·  ·  ·  ·  ·   ·  ·

This is the Asciiverse edition: `PATCHES.md` lists what it changes. The game is
by Lazy Ants, from https://github.com/lazy-ants/picross-cli

## Play

    av install nonograms
    av play nonograms

It runs on Linux, macOS and Windows, in a window of **60x23 or larger**. It is
one small program: a release archive from this repository works on its own.

## The rules

- A number is a run of filled squares, side by side, in that row or column.
- Several numbers are several runs, in that order, with at least one empty square
  between them.
- `0` is a line without a filled square.

## Keys

| Key | |
| --- | --- |
| Arrows or `W` `A` `S` `D` | Move the cursor |
| `Space` or `Z` | Fill a square; again clears it |
| `X` | Mark a square that stays empty |
| `C` or `Backspace` | Clear a square |
| `V` | Start a span: move along the row or column, then fill, mark or clear all of it |
| `H` | A hint: puts a mistake right, or finds a square and says which line proves it |
| `E` | Show mistakes, or hide them |
| `U`, `Y` | Undo, redo |
| `R` twice | Clear the board |
| `?` | The rules and the keys |
| `Q` or `Esc` | Back to the list |
| `Ctrl+C` | Quit |

You can leave a board half done; it waits for you. Boards and best times are kept
in `$XDG_STATE_HOME/nonograms` or `~/.local/state/nonograms` (Windows:
`%LOCALAPPDATA%\nonograms`).

## Options

    nonograms -puzzle 9       start on a puzzle
    nonograms -list           the puzzles, and which ones you have solved
    nonograms -solve 9        the picture, if you give up
    nonograms -file my.txt    play a puzzle of your own
    nonograms -check my.txt   does it have exactly one solution?
    nonograms -no-color       no colors; NO_COLOR=1 does the same

`LOG_LEVEL=info nonograms 2>nonograms.log` logs what happens, `debug` every key
too.

## Your own pictures

A puzzle is a text file: a title, a color, `---`, and the picture.

    title: Heart
    color: red
    ---
    .#.#.
    #####
    #####
    .###.
    ..#..

`#` is a filled square, `.` an empty one; the game works out the numbers. Colors
are red, orange, yellow, green, cyan, blue, purple, magenta, pink, brown, gray and
white. A picture whose numbers allow a second one is refused, and `-check` says
where the two differ. More in `CONTRIBUTING.md`.

## Building

With [Go](https://go.dev/) 1.26 or newer: `go build -o out/nonograms ./cmd/nonograms`.
`go test ./...` runs the tests.

MIT, see `LICENSE`.
