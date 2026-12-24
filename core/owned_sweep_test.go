package core

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// ownedBlocks parses a document's Go blocks, keeping line numbers.
func ownedBlocks(fset *token.FileSet, name, src string) (blocks []*ast.File, bad []string) {
	found := docsGoBlock.FindAllStringSubmatchIndex(src, -1)
	if n := strings.Count(src, "```go\n"); n != len(found) {
		bad = append(bad, fmt.Sprintf("%s: %d of %d Go blocks end", name, len(found), n))
	}
	for _, at := range found {
		above, code := strings.Repeat("\n", strings.Count(src[:at[2]], "\n")), src[at[2]:at[3]]
		var f *ast.File
		var err error
		if strings.HasPrefix(code, "package ") {
			f, err = parser.ParseFile(fset, name, above+code, parser.SkipObjectResolution)
		} else if f, err = parser.ParseFile(fset, name, above+"package docs; "+code, parser.SkipObjectResolution); err != nil {
			f, err = parser.ParseFile(fset, name, above+"package docs; func _() {"+code+"\n}", parser.SkipObjectResolution)
		}
		if err != nil {
			bad = append(bad, err.Error())
			continue
		}
		blocks = append(blocks, f)
	}
	return blocks, bad
}

// ownedSweep checks Go files and documents, counting the tagged ones.
func ownedSweep(dirs map[string]bool, files map[string]string) (bad []string, calls, waiting int) {
	fset, groups := token.NewFileSet(), map[string][]*ast.File{}
	for name, src := range files {
		if strings.HasPrefix(src, oldTag) {
			waiting++
			continue
		}
		if path.Ext(name) == ".md" {
			blocks, faults := ownedBlocks(fset, name, src)
			bad = append(bad, faults...)
			for i, f := range blocks {
				groups[fmt.Sprintf("%s#%d", name, i)] = []*ast.File{f}
			}
			continue
		}
		f, err := parser.ParseFile(fset, name, src, parser.SkipObjectResolution)
		if err != nil {
			bad = append(bad, err.Error())
			continue
		}
		dir := path.Dir(filepath.ToSlash(name)) + " " + f.Name.Name
		groups[dir] = append(groups[dir], f)
	}
	for _, group := range groups {
		faults, n := checkOwned(fset, dirs, group)
		bad, calls = append(bad, faults...), calls+n
	}
	if calls == 0 {
		bad = append(bad, "read no call of a component")
	}
	slices.Sort(bad)
	return bad, calls, waiting
}

// ownedTree reads the Go files below dir.
func ownedTree(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	if err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(p) != ".go" {
			return err
		}
		b, err := os.ReadFile(p)
		out[p] = string(b)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if len(out) == 0 {
		t.Fatalf("no Go file below %s", dir)
	}
	return out
}

// TestNobodyChainsOwnedFuncs reads examples, tools and docs.
func TestNobodyChainsOwnedFuncs(t *testing.T) {
	dirs := ownedDirs(readGlob(t, "../*/*.go"))
	code := readGlob(t, "../*/example_*_test.go")
	var examples []docsExample
	for _, src := range code {
		examples = append(examples, docsExamples(t, src)...)
	}
	maps.Copy(code, ownedTree(t, "../examples"))
	maps.Copy(code, ownedTree(t, "../tools"))
	docs := readGlob(t, "../docs/components/*.md")
	held := 0
	for name, src := range docs {
		if docsCheck(t, src, examples) == docsWaiting {
			held++
			delete(docs, name)
		}
	}
	maps.Copy(docs, readGlob(t, "../docs/*.md"))
	maps.Copy(docs, readGlob(t, "../README.md"))
	for name, files := range map[string]map[string]string{"Go files": code, "documents": docs} {
		bad, calls, waiting := ownedSweep(dirs, files)
		for _, b := range bad {
			t.Error(b)
		}
		t.Logf("%s: %d read with %d component calls, %d skipped behind the tag", name, len(files)-waiting, calls, waiting)
	}
	t.Logf("%d pages skipped, as their Example is behind the tag", held)
}
