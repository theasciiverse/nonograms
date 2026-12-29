package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/lazy-ants/picross-cli/internal/game"
	"github.com/lazy-ants/picross-cli/internal/puzzles"
)

// No title is on screen, in the list or above the board, before its puzzle is
// solved, and every title is afterwards.
func TestTitlesStaySecretUntilSolved(t *testing.T) {
	prog := game.NewProgress()
	m := &Menu{Entries: puzzles.All(), Progress: prog}
	for _, e := range m.Entries {
		s := NewSession(e.Puzzle, e.Slug, time.Now)
		s.Label = Label(e, prog)
		for _, screen := range []string{m.Render(Style{}), s.Render(Style{})} {
			if strings.Contains(screen, e.Title) {
				t.Fatalf("%q is given away:\n%s", e.Title, screen)
			}
		}
		prog.MarkSolved(e.Slug, time.Minute)
		if !strings.Contains(m.Render(Style{}), e.Title) {
			t.Fatalf("%q is solved, but not in the list", e.Title)
		}
	}
	own := puzzles.Entry{ID: 1, Slug: "file:own", Puzzle: m.Entries[0].Puzzle}
	if Label(own, game.NewProgress()) != own.Title {
		t.Fatal("a puzzle of one's own goes by its title")
	}
}
