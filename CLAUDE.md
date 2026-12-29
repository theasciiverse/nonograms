# Nonograms (Asciiverse packaging)

Lazy Ants' hand-drawn nonograms (Go, MIT), packaged for the Asciiverse catalog
(id `nonograms`, kind `game`, genre `puzzle`). Not our code: keep our changes
small and separate, and list every one in PATCHES.md.

- `upstream` is github.com/lazy-ants/picross-cli (branch `main`; its tags are not
  pushed); ours is branch `asciiverse`, `origin` github.com/theasciiverse/nonograms.
- The name in upstream's repository belongs to a company: it is in no text a player
  sees, only in links to upstream. `cmd/nonograms/names_test.go` checks that.
- Build: `go build -o out/nonograms ./cmd/nonograms`; test: `go vet ./... && go test
  ./...`; all six archives: `asciiverse/build.sh dist`.
- Play all puzzles by script: `python3 asciiverse/play-check.py out/nonograms` (ten
  seconds, its own scratch folder). It has a solver of its own, in `nono.py`.
- Progress is in `$XDG_STATE_HOME/nonograms`: run the game by hand with a throwaway
  `HOME` and `XDG_STATE_HOME`.
- After an upstream merge look at the new pictures and titles, and run the tests:
  one checks that every screen fits 60x23 (`min_terminal`). `PUZZLES` in
  `play-check.py` and "fourteen" in the texts count the puzzles.
- Release: tag `v<version>-av.<n>`, with `+<date of upstream's last commit>` when it
  is newer than its tag; push it, then run `asciiverse-smoke.yml` with that tag.
- Preview: `python3 asciiverse/record-preview.py out/nonograms`.
- Catalog drafts: `asciiverse/nonograms.toml` and `.md`, copied to hub.
