// Package ui implements the terminal interface: raw input, key decoding,
// rendering and the interactive screens.
package ui

import (
	"fmt"
	"os"

	"golang.org/x/term"
)

// Escape sequences to enter and leave the alternate screen with a hidden cursor.
const (
	EnterScreen = "\x1b[?1049h\x1b[?25l\x1b[2J"
	LeaveScreen = "\x1b[?25h\x1b[?1049l"
)

// IsTerminal reports whether f is a terminal.
func IsTerminal(f *os.File) bool { return term.IsTerminal(int(f.Fd())) }

// RawMode puts the terminal behind f into raw mode (no line buffering, no
// echo) and returns a function that restores the previous state.
func RawMode(f *os.File) (restore func() error, err error) {
	saved, err := term.MakeRaw(int(f.Fd()))
	if err != nil {
		return nil, fmt.Errorf("cannot enable raw mode (is stdin a terminal?): %w", err)
	}
	return func() error { return term.Restore(int(f.Fd()), saved) }, nil
}

// Size returns the terminal's width and height in characters.
func Size(f *os.File) (cols, rows int, err error) { return term.GetSize(int(f.Fd())) }
