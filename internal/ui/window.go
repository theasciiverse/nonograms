package ui

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"
	"unicode/utf8"
)

// Window tells the size of the terminal. Nil means there is room for anything.
type Window func() (cols, rows int)

// windowOf is the window behind out, or nil when out is no terminal.
func windowOf(out io.Writer) Window {
	f, ok := out.(*os.File)
	if !ok || !IsTerminal(f) {
		return nil
	}
	return func() (int, int) {
		cols, rows, err := Size(f)
		if err != nil {
			return 0, 0
		}
		return cols, rows
	}
}

const anySize = 1 << 20

// room is what a screen can use: Frame ends each line with a line break, so
// the last row and the last column stay free.
func (w Window) room() (cols, rows int) {
	if w == nil {
		return anySize, anySize
	}
	cols, rows = w()
	if cols <= 0 || rows <= 0 {
		return anySize, anySize
	}
	return cols - 1, rows - 1
}

// extent is the width and height of a screen in characters.
func extent(screen string) (cols, rows int) {
	lines := strings.Split(strings.TrimRight(StripANSI(screen), "\n"), "\n")
	for _, line := range lines {
		cols = max(cols, utf8.RuneCountInString(line))
	}
	return cols, len(lines)
}

// wrap breaks text into lines of at most cols characters, only at sep.
func wrap(text, sep string, cols int) string {
	var b strings.Builder
	width := 0
	for i, part := range strings.Split(text, sep) {
		n := utf8.RuneCountInString(part)
		switch {
		case i == 0:
		case width+utf8.RuneCountInString(sep)+n > cols:
			b.WriteByte('\n')
			width = 0
		default:
			b.WriteString(sep)
			width += utf8.RuneCountInString(sep)
		}
		b.WriteString(part)
		width += n
	}
	return b.String()
}

// fitted returns the screen, or when it does not fit the window a request for
// a larger one.
func (w Window) fitted(screen string) string {
	cols, rows := w.room()
	needCols, needRows := extent(screen)
	if needCols <= cols && needRows <= rows {
		return screen
	}
	text := fmt.Sprintf("This needs a window of %dx%d or larger; yours is %dx%d. Make it larger, or press q.",
		needCols+1, needRows+1, cols+1, rows+1)
	return wrap(text, " ", cols) + "\n"
}

// redraws ticks once a second for the clock, and at once when the window has
// a new size.
func redraws(w Window) <-chan time.Time {
	ch := make(chan time.Time, 1)
	go func() {
		cols, rows := w.room()
		last := time.Now()
		for now := range time.Tick(100 * time.Millisecond) {
			c, r := w.room()
			if c == cols && r == rows && now.Sub(last) < time.Second {
				continue
			}
			cols, rows, last = c, r, now
			select {
			case ch <- now:
			default: // the screen is about to be drawn anyway
			}
		}
	}()
	return ch
}
