package ui

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/lazy-ants/picross-cli/internal/game"
	"github.com/lazy-ants/picross-cli/internal/puzzles"
)

func durationOf(seconds int) time.Duration { return time.Duration(seconds) * time.Second }

// Options configure Run.
type Options struct {
	Entries      []puzzles.Entry
	Progress     *game.Progress
	ProgressPath string // where progress is written; empty disables saving
	// Start is the index of a puzzle to open straight away, or -1 for the menu.
	Start int
	Style Style
	Now   func() time.Time // nil means time.Now

	Window Window // the terminal's size; Run sets it
}

// Run takes over the terminal behind in/out: raw mode, alternate screen, the
// menu and the games. It restores the terminal on every exit path.
func Run(in *os.File, out io.Writer, opt Options) error {
	restore, err := RawMode(in)
	if err != nil {
		return err
	}
	defer restore()
	fmt.Fprint(out, EnterScreen)
	defer fmt.Fprint(out, LeaveScreen)

	opt.Window = windowOf(out)
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	return runScreens(orQuit(ReadKeys(in), signals), redraws(opt.Window), out, opt)
}

// orQuit passes the keys on and turns a signal, such as the one for a closed
// window, into a ctrl-c, so that the board is saved.
func orQuit(keys <-chan Key, signals <-chan os.Signal) <-chan Key {
	ch := make(chan Key)
	go func() {
		defer close(ch)
		for {
			select {
			case k, ok := <-keys:
				if !ok {
					return
				}
				ch <- k
			case s := <-signals:
				session.Info("signal", "name", s.String())
				ch <- KeyQuit
			}
		}
	}()
	return ch
}

// runScreens is Run without the terminal: it only talks to channels and a
// writer, which keeps the navigation logic testable.
func runScreens(keys <-chan Key, ticks <-chan time.Time, out io.Writer, opt Options) error {
	menu := &Menu{Entries: opt.Entries, Progress: opt.Progress, Window: opt.Window, Redraw: ticks}
	cols, rows := opt.Window.room()
	session.Info("start", "cols", cols+1, "rows", rows+1, "puzzles", len(opt.Entries), "progress", opt.ProgressPath)
	defer session.Info("end")
	var saveErr error
	save := func(s *Session) {
		s.Persist(opt.Progress)
		if opt.ProgressPath == "" {
			return
		}
		err := opt.Progress.Save(opt.ProgressPath)
		session.Info("saved", "puzzle", s.Slug, "solved", s.Solved, "seconds", int(s.Timer.Elapsed().Seconds()), "error", err)
		if err != nil && saveErr == nil {
			saveErr = fmt.Errorf("could not save progress: %w", err)
		}
	}

	idx := opt.Start
	for {
		if idx < 0 {
			choice, err := menu.Loop(keys, out, opt.Style)
			if err != nil {
				return err
			}
			if choice < 0 {
				return saveErr
			}
			idx = choice
		}

		e := opt.Entries[idx]
		s := NewSession(e.Puzzle, e.Slug, opt.Now)
		s.Window = opt.Window
		s.Label = Label(e, opt.Progress)
		if b, elapsed, ok := opt.Progress.SavedBoard(e.Slug, e.Height(), e.Width()); ok {
			session.Info("resume", "puzzle", e.Slug)
			s.Resume(b, elapsed) // a stale board of another shape was already filtered out
		}
		session.Info("play", "puzzle", e.Slug)
		action, err := PlayLoop(s, keys, ticks, out, opt.Style, save)
		if err != nil {
			return err
		}
		menu.Cursor = idx
		idx = -1
		if action == ActionQuit {
			return saveErr
		}
	}
}
