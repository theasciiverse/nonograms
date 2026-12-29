package ui

import (
	"io"
	"log/slog"
	"os"
	"strings"
)

// session is the log: with LOG_LEVEL set (debug, info, warn, error) the
// events of a session go to stderr, for example
//
//	LOG_LEVEL=info nonograms 2>nonograms.log
var session = openLog(os.Getenv("LOG_LEVEL"), os.Stderr)

func openLog(name string, w io.Writer) *slog.Logger {
	var level slog.Level
	if name == "" || level.UnmarshalText([]byte(strings.ToUpper(name))) != nil {
		return slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelError + 1}))
	}
	return slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: level}))
}

var keyNames = [...]string{"none", "up", "down", "left", "right", "fill", "mark", "clear", "undo",
	"redo", "hint", "errors", "span", "reset", "enter", "esc", "menu", "quit", "help"}

func (k Key) String() string {
	if k < 0 || int(k) >= len(keyNames) {
		return "?"
	}
	return keyNames[k]
}
