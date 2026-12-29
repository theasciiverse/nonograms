package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/lazy-ants/picross-cli/internal/game"
	"github.com/lazy-ants/picross-cli/internal/puzzles"
)

// The window asked for in the catalog, asciiverse/nonograms.toml.
const minCols, minRows = 60, 23

func sized(cols, rows int) Window { return func() (int, int) { return cols, rows } }

// Every screen of every puzzle fits the smallest window, at every message.
func TestEverythingFitsTheSmallestWindow(t *testing.T) {
	const tooSmall = "This needs a window"
	needCols, needRows := 0, 0
	check := func(name, screen string) {
		t.Helper()
		cols, rows := extent(screen)
		needCols, needRows = max(needCols, cols+1), max(needRows, rows+1)
		if cols+1 > minCols || rows+1 > minRows || strings.Contains(strings.Join(strings.Fields(screen), " "), tooSmall) {
			t.Errorf("%s does not fit:\n%s", name, screen)
		}
	}
	prog := game.NewProgress()
	entries := puzzles.All()
	for _, e := range entries {
		s := NewSession(e.Puzzle, e.Slug, nil)
		s.Window = sized(minCols, minRows)
		s.Timer.Set(100 * time.Hour)
		check(e.Title, s.Render(Style{}))
		for _, keys := range [][]Key{{KeyAnchor}, {KeyRight}, {KeyDown, KeyFill}, {KeyAnchor}, {KeyReset}, {KeyReset}, {KeyFill}, {KeyErrors}, {KeyUndo}, {KeyRedo}} {
			press(s, keys...)
			check(e.Title, s.Render(Style{}))
		}
		for !s.Solved {
			press(s, KeyHint)
			check(e.Title, s.Render(Style{On: true}))
		}
		s.NewBest = true
		check(e.Title+", solved", s.Render(Style{}))
		prog.MarkSolved(e.Slug, 100*time.Hour)
	}
	m := &Menu{Entries: entries, Progress: prog, Window: sized(minCols, minRows)}
	for m.Cursor = range entries {
		check("the list", m.Render(Style{}))
	}
	t.Logf("smallest window %dx%d", needCols, needRows)
	m.Handle(KeyHelp)
	check("the rules", m.Render(Style{}))
	m.Handle(KeyHelp)
	m.Window = sized(80, 24)
	for m.Cursor = range entries {
		if screen := m.Render(Style{}); strings.Count(screen, "██") != entries[m.Cursor].Grid.Filled() {
			t.Errorf("no picture beside the list:\n%s", screen)
		}
	}
}

func TestALargeWindowKeepsTheUsualLayout(t *testing.T) {
	s, _ := newSession(t)
	usual := s.Render(Style{})
	s.Window = sized(120, 40)
	if got := s.Render(Style{}); got != usual {
		t.Fatalf("got\n%s\nwant\n%s", got, usual)
	}
}

func TestASmallWindowSaysSo(t *testing.T) {
	s, _ := newSession(t)
	m := &Menu{Entries: puzzles.All(), Progress: game.NewProgress(), Window: sized(30, 9)}
	s.Window = m.Window
	for _, screen := range []string{s.Render(Style{}), m.Render(Style{})} {
		cols, rows := extent(screen)
		if !strings.Contains(screen, "This needs a window") || cols > 29 || rows > 8 {
			t.Errorf("%dx%d:\n%s", cols, rows, screen)
		}
	}
}

func TestWrap(t *testing.T) {
	if got := wrap("one two three", " ", 7); got != "one two\nthree" {
		t.Fatalf("%q", got)
	}
}

func TestTheRulesStopTheClock(t *testing.T) {
	s, clk := newSession(t)
	press(s, KeyHelp)
	clk.advance(time.Minute)
	if !strings.Contains(s.Render(Style{}), "How to play") {
		t.Fatal("no rules")
	}
	press(s, KeyFill) // only closes the page
	if s.Game.Count(1) != 0 || s.Timer.Elapsed() != 0 || !s.Timer.Running() {
		t.Fatalf("board or clock changed: %v", s.Timer.Elapsed())
	}
	press(s, KeyHelp)
	if s.Handle(KeyQuit) != ActionQuit {
		t.Fatal("ctrl-c does not quit from the rules")
	}
}
