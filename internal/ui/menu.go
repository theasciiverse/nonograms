package ui

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/lazy-ants/picross-cli/internal/game"
	"github.com/lazy-ants/picross-cli/internal/nonogram"
	"github.com/lazy-ants/picross-cli/internal/puzzles"
)

// Menu is the puzzle selection screen.
type Menu struct {
	Entries  []puzzles.Entry
	Progress *game.Progress
	Cursor   int
	Window   Window
	Redraw   <-chan time.Time // when to draw again without a key

	rules bool // the page of rules is shown
}

// Handle applies a key. choice is the index of the chosen puzzle, or -1.
func (m *Menu) Handle(k Key) (choice int, quit bool) {
	if m.rules && k != KeyQuit {
		m.rules = false
		return -1, false
	}
	switch k {
	case KeyHelp:
		m.rules = true
	case KeyUp:
		m.Cursor = max(m.Cursor-1, 0)
	case KeyDown:
		m.Cursor = min(m.Cursor+1, len(m.Entries)-1)
	case KeyEnter, KeyFill:
		return m.Cursor, false
	case KeyMenu, KeyEsc, KeyQuit:
		return -1, true
	}
	return -1, false
}

// status returns the marker shown next to a puzzle: solved, started or new.
func (m *Menu) status(e puzzles.Entry, st Style) string {
	switch {
	case m.Progress.Solved(e.Slug):
		mark := st.Paint("✓", Bold, FG(nonogram.Palette["green"]))
		if secs, ok := m.Progress.Best(e.Slug); ok {
			return fmt.Sprintf("%s %s", mark, game.FormatDuration(durationOf(secs)))
		}
		return mark
	case m.Progress.Puzzles[e.Slug].Board != nil:
		return st.Dim("… in progress")
	}
	return ""
}

// Render draws the list and, for a solved puzzle under the cursor, its picture:
// beside the list in a window that is wide enough, otherwise below it.
func (m *Menu) Render(st Style) string {
	if m.rules {
		return rulesScreen(m.Window, st)
	}
	var b strings.Builder
	solved := 0
	titleW := 0
	for _, e := range m.Entries {
		titleW = max(titleW, len(e.Title), len(Label(e, m.Progress)))
		if m.Progress.Solved(e.Slug) {
			solved++
		}
	}
	fmt.Fprintf(&b, "%s  %d/%d solved\n\n", st.Bold("Nonograms"), solved, len(m.Entries))
	for i, e := range m.Entries {
		line := fmt.Sprintf("%02d  %-*s  %2dx%-2d  %s", e.ID, titleW, Label(e, m.Progress), e.Width(), e.Height(), m.status(e, st))
		if i == m.Cursor {
			line = "> " + st.Paint(strings.TrimRight(StripANSI(line), " "), Bold, Reverse)
		} else {
			line = "  " + line
		}
		b.WriteString(line + "\n")
	}
	keys := "\n" + st.Dim("↑/↓ select · enter play · ? rules · q quit") + "\n"
	if sel := m.Entries[m.Cursor]; m.Progress.Solved(sel.Slug) {
		picture := Picture(sel.Puzzle, st)
		cols, rows := m.Window.room()
		if m.Window != nil && listWidth+2*sel.Width() <= cols {
			return m.Window.fitted(beside(b.String(), picture) + keys)
		}
		if below := b.String() + "\n" + picture + keys; strings.Count(below, "\n") <= rows {
			return below
		}
	}
	return m.Window.fitted(b.String() + keys)
}

// listWidth is the column where a picture beside the list starts.
const listWidth = 44

// beside puts the picture to the right of the list, below its heading.
func beside(list, picture string) string {
	lines := strings.Split(strings.TrimRight(list, "\n"), "\n")
	for i, row := range strings.Split(strings.TrimRight(picture, "\n"), "\n") {
		at := i + 2
		for at >= len(lines) {
			lines = append(lines, "")
		}
		width, _ := extent(lines[at])
		lines[at] += strings.Repeat(" ", max(listWidth-width, 0)) + row
	}
	return strings.Join(lines, "\n") + "\n"
}

// Loop shows the menu until a puzzle is chosen (its index) or the player
// quits (-1). Closed input counts as quitting.
func (m *Menu) Loop(keys <-chan Key, out io.Writer, st Style) (int, error) {
	for {
		if _, err := io.WriteString(out, Frame(m.Render(st))); err != nil {
			return -1, err
		}
		select {
		case k, ok := <-keys:
			if !ok {
				return -1, nil
			}
			choice, quit := m.Handle(k)
			session.Debug("key", "name", k, "list", m.Cursor)
			if quit {
				return -1, nil
			} else if choice >= 0 {
				return choice, nil
			}
		case <-m.Redraw:
		}
	}
}
