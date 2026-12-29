package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/lazy-ants/picross-cli/internal/game"
	"github.com/lazy-ants/picross-cli/internal/nonogram"
)

// Action tells the caller what the player wants after a key press.
type Action int

const (
	// ActionNone keeps playing.
	ActionNone Action = iota
	// ActionMenu returns to the puzzle list.
	ActionMenu
	// ActionQuit leaves the program.
	ActionQuit
)

const helpLine = "arrows/WASD move · space fill · x mark · c clear · v span · h hint · e errors · u/y undo/redo · ? rules · q menu"

// Session is one puzzle being played: the game, its clock and the UI state
// (cursor, pending span anchor, messages). Handle and Render are pure with
// respect to the terminal, so the whole session is unit-testable.
type Session struct {
	Slug       string
	Label      string // shown instead of the title until the puzzle is solved
	Game       *game.Game
	Timer      *game.Timer
	Cursor     game.Pos
	ShowErrors bool
	Message    string
	Solved     bool
	NewBest    bool
	Window     Window

	anchor       *game.Pos
	confirmReset bool
	persisted    bool
	rules        bool // the page of rules is shown and the clock stands still
}

// NewSession starts a puzzle; the clock starts immediately. A nil clock means time.Now.
func NewSession(p *nonogram.Puzzle, slug string, now func() time.Time) *Session {
	s := &Session{Slug: slug, Game: game.New(p), Timer: game.NewTimer(now)}
	s.Timer.Start()
	return s
}

// Resume restores a saved board and the time already spent on it.
func (s *Session) Resume(b nonogram.Board, elapsed time.Duration) error {
	if err := s.Game.Restore(b); err != nil {
		return err
	}
	s.Timer.Set(elapsed)
	s.checkSolved()
	return nil
}

// Handle applies one key press.
func (s *Session) Handle(k Key) Action {
	if s.rules && k != KeyQuit {
		s.rules = false
		s.Timer.Start()
		return ActionNone
	}
	if k != KeyReset {
		s.confirmReset = false
	}
	switch k {
	case KeyQuit:
		return ActionQuit
	case KeyMenu:
		return ActionMenu
	}
	if s.Solved {
		if k == KeyEnter || k == KeyEsc {
			return ActionMenu
		}
		return ActionNone
	}

	s.Message = ""
	switch k {
	case KeyHelp:
		s.rules = true
		s.Timer.Pause()
	case KeyEsc:
		if s.anchor == nil {
			return ActionMenu
		}
		s.anchor = nil
		s.Message = "span canceled"
	case KeyUp, KeyDown, KeyLeft, KeyRight:
		s.move(k)
	case KeyFill:
		s.paint(nonogram.Filled)
	case KeyMark:
		s.paint(nonogram.Empty)
	case KeyClear:
		s.paint(nonogram.Unknown)
	case KeyAnchor:
		if s.anchor != nil {
			s.anchor = nil
			s.Message = "span canceled"
		} else {
			a := s.Cursor
			s.anchor = &a
			s.Message = "span start set: move along a row or column, then fill (space), mark (x) or clear (c)"
		}
	case KeyUndo:
		if p, ok := s.Game.Undo(); ok {
			s.Cursor = p
			s.Message = "undone"
		}
	case KeyRedo:
		if p, ok := s.Game.Redo(); ok {
			s.Cursor = p
			s.Message = "redone"
		}
	case KeyHint:
		s.hint()
	case KeyErrors:
		s.ShowErrors = !s.ShowErrors
	case KeyReset:
		if !s.confirmReset {
			s.confirmReset = true
			s.Message = "press R again to clear the whole board"
		} else {
			s.confirmReset = false
			s.Game.Reset()
			s.anchor = nil
			s.Message = "board cleared"
		}
	}
	s.checkSolved()
	return ActionNone
}

func (s *Session) move(k Key) {
	switch k {
	case KeyUp:
		s.Cursor.R--
	case KeyDown:
		s.Cursor.R++
	case KeyLeft:
		s.Cursor.C--
	case KeyRight:
		s.Cursor.C++
	}
	s.Cursor.R = min(max(s.Cursor.R, 0), s.Game.Height()-1)
	s.Cursor.C = min(max(s.Cursor.C, 0), s.Game.Width()-1)
}

func (s *Session) paint(v nonogram.Cell) {
	if s.anchor != nil {
		n, err := s.Game.SetSpan(*s.anchor, s.Cursor, v)
		if err != nil {
			s.Message = "a span must stay in one row or one column"
			return
		}
		s.anchor = nil
		s.Message = fmt.Sprintf("%d cell(s) changed", n)
		return
	}
	if v == nonogram.Unknown {
		s.Game.Set(s.Cursor.R, s.Cursor.C, v)
		return
	}
	s.Game.Toggle(s.Cursor.R, s.Cursor.C, v)
}

func (s *Session) hint() {
	h, ok := s.Game.ApplyHint()
	if !ok {
		s.Message = "nothing left to hint"
		return
	}
	s.Cursor = h.Pos
	what := map[nonogram.Cell]string{nonogram.Filled: "filled", nonogram.Empty: "empty"}[h.Value]
	switch h.Kind {
	case game.HintMistake:
		s.Message = fmt.Sprintf("hint: fixed a wrong mark, the square is %s", what)
	case game.HintDeduce:
		s.Message = fmt.Sprintf("hint: %s proves this square is %s", h.Why, what)
	default:
		s.Message = fmt.Sprintf("hint: revealed a square (%s)", what)
	}
}

func (s *Session) checkSolved() {
	if !s.Solved && s.Game.Solved() {
		s.Solved = true
		s.Timer.Pause()
		s.anchor = nil
		s.Message = ""
	}
}

// Persist records the outcome in prog: a solve (with its time) or the
// unfinished board. Solves are recorded once.
func (s *Session) Persist(prog *game.Progress) {
	if !s.Solved {
		prog.SaveBoard(s.Slug, s.Game.Board(), s.Timer.Elapsed())
		return
	}
	if s.persisted {
		return
	}
	prev, had := prog.Best(s.Slug)
	prog.MarkSolved(s.Slug, s.Timer.Elapsed())
	cur, _ := prog.Best(s.Slug)
	s.NewBest = had && cur < prev
	s.persisted = true
}

// Render returns the current screen. A window that is too low for the usual
// layout gets one without blank lines.
func (s *Session) Render(st Style) string {
	if s.rules {
		return rulesScreen(s.Window, st)
	}
	cols, rows := s.Window.room()
	if s.Solved {
		return s.Window.fitted(SolvedScreen(s.Game.Puzzle, s.Timer.Elapsed(), s.NewBest, st) +
			"\n" + st.Dim("press enter to go back to the menu") + "\n")
	}
	view := View{
		Game: s.Game, Label: s.Label, Elapsed: s.Timer.Elapsed(),
		Cursor: s.Cursor, ShowCursor: true, ShowErrors: s.ShowErrors,
	}
	board := Board(view, st)
	message := wrap(s.Message, " ", cols)
	keys := wrap(helpLine, " · ", cols)
	lines := strings.Split(keys, "\n")
	for i := range lines {
		lines[i] = st.Dim(lines[i])
	}
	keys = strings.Join(lines, "\n")
	span := ""
	if s.anchor != nil {
		span = fmt.Sprintf("span from row %d, column %d", s.anchor.R+1, s.anchor.C+1)
	}

	// Besides the board: a line about the span, a blank one, up to two lines of
	// message, the keys. Counted in full, so that the layout never jumps.
	if strings.Count(board, "\n")+4+len(lines) <= rows {
		if span != "" {
			board += span + "\n"
		}
		return s.Window.fitted(board + "\n" + message + "\n" + keys + "\n")
	}
	view.Compact = true
	if message == "" {
		message = span
	}
	return s.Window.fitted(Board(view, st) + message + "\n" + keys + "\n")
}
