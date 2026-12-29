package main

import (
	"os"
	"testing"
)

// The tests never see a player's own progress.
func TestMain(m *testing.M) {
	home, err := os.MkdirTemp("", "nonograms")
	if err != nil {
		panic(err)
	}
	for _, name := range []string{"HOME", "USERPROFILE", "XDG_STATE_HOME", "XDG_CONFIG_HOME", "LOCALAPPDATA", "AppData"} {
		os.Setenv(name, home)
	}
	os.Unsetenv("NONOGRAMS_PROGRESS")
	code := m.Run()
	os.RemoveAll(home)
	os.Exit(code)
}
