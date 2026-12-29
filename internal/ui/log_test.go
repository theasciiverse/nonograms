package ui

import (
	"bytes"
	"os"
	"strings"
	"syscall"
	"testing"
)

func TestTheLogIsSilentUnlessAskedFor(t *testing.T) {
	for level, want := range map[string]int{"": 0, "nonsense": 0, "info": 1, "debug": 2} {
		var out bytes.Buffer
		log := openLog(level, &out)
		log.Info("play")
		log.Debug("key", "name", KeyHelp)
		if got := strings.Count(out.String(), "\n"); got != want {
			t.Errorf("%q: %d lines, want %d", level, got, want)
		}
	}
	if KeyNone.String() != "none" || KeyHelp.String() != "help" || int(KeyHelp)+1 != len(keyNames) {
		t.Error("the names of the keys are out of step")
	}
}

func TestASignalQuitsAndAGoneTerminalSaves(t *testing.T) {
	signals := make(chan os.Signal, 1)
	signals <- syscall.SIGTERM
	if k := <-orQuit(make(chan Key), signals); k != KeyQuit {
		t.Fatalf("got %v", k)
	}
	s, _ := newSession(t)
	saves := 0
	if _, err := PlayLoop(s, feed(KeyFill), nil, failingWriter{}, Style{}, func(*Session) { saves++ }); err == nil || saves != 1 {
		t.Fatalf("err=%v saves=%d", err, saves)
	}
}
