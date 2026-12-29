package game

import (
	"os"
	"path/filepath"
	"testing"
)

func TestProgressIsInTheStateFolderAndTheOldOneIsCopiedOnce(t *testing.T) {
	home := t.TempDir()
	for _, name := range []string{"HOME", "USERPROFILE"} {
		t.Setenv(name, home)
	}
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	t.Setenv("AppData", filepath.Join(home, "config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	t.Setenv(EnvProgressFile, "")
	path, err := DefaultPath()
	if err != nil || path != filepath.Join(home, "state", "nonograms", "progress.json") {
		t.Fatalf("DefaultPath = %q, %v", path, err)
	}
	TakeOver(path)
	if _, err := os.Stat(filepath.Dir(path)); err == nil {
		t.Fatal("a folder without anything to copy")
	}

	config, _ := os.UserConfigDir()
	old := filepath.Join(config, upstreamDir, "progress.json")
	write := func(name, text string) {
		os.MkdirAll(filepath.Dir(name), 0o755)
		if err := os.WriteFile(name, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(old, `{"version":1,"puzzles":{"heart":{"solved":true,"best_seconds":9}}}`)
	TakeOver(path)
	if p, err := Load(path); err != nil || !p.Solved("heart") {
		t.Fatalf("the old progress was not copied: %v", err)
	}
	write(old, `{"version":1,"puzzles":{}}`)
	TakeOver(path)
	if p, _ := Load(path); !p.Solved("heart") {
		t.Fatal("the old progress was copied over the new one")
	}
}
