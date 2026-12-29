package ui

import (
	"os"

	"golang.org/x/sys/windows"
)

// EnableEscapes makes the Windows console obey escape sequences and returns a
// function that restores its earlier mode.
func EnableEscapes(f *os.File) (restore func()) {
	h := windows.Handle(f.Fd())
	var mode uint32
	if windows.GetConsoleMode(h, &mode) != nil {
		return func() {}
	}
	windows.SetConsoleMode(h, mode|windows.ENABLE_PROCESSED_OUTPUT|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING)
	return func() { windows.SetConsoleMode(h, mode) }
}
