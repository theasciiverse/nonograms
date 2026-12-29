package ui

import (
	"fmt"
	"strings"

	"github.com/lazy-ants/picross-cli/internal/game"
	"github.com/lazy-ants/picross-cli/internal/puzzles"
)

// Label is what a puzzle is called on screen: "Puzzle 6" until it is solved,
// because its title says what the picture shows. A puzzle from a file of the
// player's own always goes by its title.
func Label(e puzzles.Entry, p *game.Progress) string {
	if strings.HasPrefix(e.Slug, "file:") || p.Solved(e.Slug) {
		return e.Title
	}
	return fmt.Sprintf("Puzzle %d", e.ID)
}
