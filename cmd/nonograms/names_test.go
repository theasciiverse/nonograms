package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	otherName = regexp.MustCompile(`(?i)picross|nintendo`)
	credit    = regexp.MustCompile(`lazy-ants/picross-cli`)
)

// "Picross" is a company's name for its own games. It is in no text that a
// player gets to see, except in a link to upstream's repository.
func TestTheOtherNameIsNowhere(t *testing.T) {
	root := filepath.Join("..", "..")
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" || d.Name() == "out" || d.Name() == "dist" {
				return filepath.SkipDir
			}
			return nil
		}
		if otherName.MatchString(d.Name()) {
			t.Errorf("%s: the file's name", path)
		}
		switch {
		case strings.HasSuffix(path, "_test.go"):
		case strings.HasSuffix(path, ".go"):
			checkStrings(t, path)
		case d.Name() == "README.md", d.Name() == "CONTRIBUTING.md", d.Name() == "CHANGELOG.md",
			filepath.Base(filepath.Dir(path)) == "data",
			strings.HasPrefix(d.Name(), "nonograms."): // store page, manifest, preview
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if text := credit.ReplaceAll(data, nil); otherName.Match(text) {
				t.Errorf("%s: %q", path, otherName.Find(text))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"-h"}, {"-list"}, {"-solve", "99"}, {"-check", "none"}, {"extra"}, {}} {
		_, out, errOut := runCLI(t, args...)
		if out+errOut == "" || otherName.MatchString(out+errOut) {
			t.Errorf("%v prints\n%s%s", args, out, errOut)
		}
	}
}

func checkStrings(t *testing.T, path string) {
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.ImportSpec:
			return false
		case *ast.ValueSpec: // where upstream's edition kept its progress
			if n.Names[0].Name == "upstreamDir" {
				return false
			}
		case *ast.BasicLit:
			if n.Kind == token.STRING && otherName.MatchString(n.Value) {
				t.Errorf("%s: %s", path, n.Value)
			}
		}
		return true
	})
}
