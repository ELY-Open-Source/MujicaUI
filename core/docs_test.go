package core

import (
	"go/ast"
	"go/doc"
	"go/parser"
	"go/scanner"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	docsGoBlock = regexp.MustCompile("(?s)```go\n(.*?)```")
	docsPageID  = regexp.MustCompile(`ID: "(\d{3})"`)
)

// docsLines returns the tokens of each line of code that has any; comments and the semicolons Go puts in are none.
func docsLines(t *testing.T, code string) []string {
	t.Helper()
	file := token.NewFileSet().AddFile("", -1, len(code))
	var sc scanner.Scanner
	sc.Init(file, []byte(code), func(at token.Position, msg string) {
		t.Errorf("%s in %q", msg, strings.Split(code, "\n")[at.Line-1])
	}, 0)
	var out []string
	for last := 0; ; {
		pos, tok, text := sc.Scan()
		if tok == token.EOF {
			return out
		}
		if tok == token.SEMICOLON && text == "\n" {
			continue
		}
		if text == "" {
			text = tok.String()
		}
		if line := file.Line(pos); line != last {
			out, last = append(out, text), line
		} else {
			out[len(out)-1] += " " + text
		}
	}
}

// docsContains reports whether want appears in order inside have.
func docsContains(have, want []string) bool {
	i := 0
	for _, h := range have {
		if i < len(want) && h == want[i] {
			i++
		}
	}
	return i == len(want)
}

func readGlob(t *testing.T, pattern string) map[string]string {
	t.Helper()
	files, err := filepath.Glob(pattern)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		out[f] = string(b)
	}
	if len(out) == 0 {
		t.Fatalf("no file matches %s", pattern)
	}
	return out
}

// oldTag leaves a file out of the build until its package is ported to MyGo 1.0.
const oldTag = "//go:build mujica_old\n"

// docsExample is an Example's code, and whether its file is in the build.
type docsExample struct {
	lines    []string
	compiled bool
}

func docsExamples(t *testing.T, src string) []docsExample {
	t.Helper()
	var out []docsExample
	for _, body := range exampleBodies(t, src) {
		out = append(out, docsExample{docsLines(t, body), !strings.HasPrefix(src, oldTag)})
	}
	return out
}

// exampleBodies returns the code inside each Example of a file, by the name after Example.
func exampleBodies(t *testing.T, src string) map[string]string {
	t.Helper()
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	// Go takes neither Examplehelper nor one with parameters.
	examples := map[string]bool{}
	for _, ex := range doc.Examples(file) {
		examples["Example"+ex.Name] = true
	}
	out := map[string]string{}
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || !examples[fn.Name.Name] {
			continue
		}
		out[strings.TrimPrefix(fn.Name.Name, "Example")] = src[fs.Position(fn.Body.Lbrace).Offset+1 : fs.Position(fn.Body.Rbrace).Offset]
	}
	return out
}

type docsState int

const (
	docsWrong    docsState = iota // no Go block, one without code, or one that no Example holds
	docsWaiting                   // held by an Example that is not in the build yet
	docsCompiled                  // held by a compiled Example
)

func docsCheck(t *testing.T, page string, examples []docsExample) docsState {
	t.Helper()
	m := docsGoBlock.FindStringSubmatch(page)
	if m == nil {
		return docsWrong
	}
	want, state := docsLines(t, m[1]), docsWrong
	if len(want) == 0 {
		return docsWrong
	}
	for _, ex := range examples {
		if !docsContains(ex.lines, want) {
			continue
		}
		if ex.compiled {
			return docsCompiled
		}
		state = docsWaiting
	}
	return state
}

// TestDocSnippetsAreCompiledExamples keeps each doc's first Go block, in order, inside one Example.
func TestDocSnippetsAreCompiledExamples(t *testing.T) {
	var examples []docsExample
	for _, src := range readGlob(t, "../*/example_*_test.go") {
		examples = append(examples, docsExamples(t, src)...)
	}
	var count [docsCompiled + 1]int
	for d, src := range readGlob(t, "../docs/components/*.md") {
		state := docsCheck(t, src, examples)
		count[state]++
		if state == docsWrong {
			t.Errorf("%s: its Go block is missing, without code or not, in order, inside any Example", d)
		}
	}
	t.Logf("%d pages compiled, %d waiting for their package", count[docsCompiled], count[docsWaiting])
	if count[docsCompiled] == 0 {
		t.Error("no page is held by a compiled Example")
	}
}

func TestDocsCheckTellsStatesApart(t *testing.T) {
	const page = "# 001 Seal\n```go\nSeal(\"a\") // wax\nWax()\n```\n"
	const code = "package x\n\nfunc ExampleSeal() {\n\tSeal(\"a\") // wax\n\tpress()\n\tWax()\n}\n"
	for name, c := range map[string]struct {
		page, src string
		want      docsState
	}{
		"compiled":                           {page, code, docsCompiled},
		"tagged":                             {page, oldTag + "\n" + code, docsWaiting},
		"other call":                         {strings.Replace(page, "Wax()", "Wax(1)", 1), code, docsWrong},
		"other order":                        {page, "package x\n\nfunc ExampleSeal() {\n\tWax()\n\tSeal(\"a\") // wax\n}\n", docsWrong},
		"no block":                           {"# 001 Seal\n", code, docsWrong},
		"empty block":                        {"# 001 Seal\n```go\n```\n", code, docsWrong},
		"no code":                            {"# 001 Seal\n```go\n// wax\n\n\t// seal\n```\n", code, docsWrong},
		"block comment, as the Example":      {"# 001 Seal\n```go\n/* wax */\n```\n", "package x\n\nfunc ExampleSeal() {\n\t/* wax */\n}\n", docsWrong},
		"comment over lines, as the Example": {"# 001 Seal\n```go\n/* wax\nseal */\n```\n", "package x\n\nfunc ExampleSeal() {\n\t/* wax\n\tseal */\n}\n", docsWrong},
		"other comments":                     {strings.Replace(page, "// wax", "/* seal */", 1), code, docsCompiled},
		"helper after the Example":           {page, "package x\n\nfunc ExampleSeal() {}\n\nfunc seal() {\n\tSeal(\"a\")\n\tWax()\n}\n", docsWrong},
		"no example":                         {page, "package x\n", docsWrong},
		"lower-case letter after Example":    {page, strings.Replace(code, "ExampleSeal", "Examplehelper", 1), docsWrong},
		"lower-case letter outside ASCII":    {page, strings.Replace(code, "ExampleSeal", "Exampleébauche", 1), docsWrong},
		"with parameters":                    {page, strings.Replace(code, "ExampleSeal()", "ExampleSeal(t T)", 1), docsWrong},
		"method":                             {page, strings.Replace(code, "ExampleSeal()", "(T) ExampleSeal()", 1), docsWrong},
		"method beside the Example":          {page, "package x\n\nfunc ExampleSeal() {}\n\nfunc (T) ExampleSeal() {\n\tSeal(\"a\")\n\tWax()\n}\n", docsWrong},
		"of the package":                     {page, strings.Replace(code, "ExampleSeal", "Example", 1), docsCompiled},
		"with a suffix":                      {page, strings.Replace(code, "ExampleSeal", "Example_seal", 1), docsCompiled},
	} {
		if got := docsCheck(t, c.page, docsExamples(t, c.src)); got != c.want {
			t.Errorf("%s: state %d, want %d", name, got, c.want)
		}
	}
}

// TestDocsMatchGalleryPages wants exactly one doc and one gallery page per component ID.
func TestDocsMatchGalleryPages(t *testing.T) {
	pages := map[string]int{}
	for _, src := range readGlob(t, "../examples/gallery/pages_*.go") {
		for _, m := range docsPageID.FindAllStringSubmatch(src, -1) {
			pages[m[1]]++
		}
	}
	docs := map[string]int{}
	for d := range readGlob(t, "../docs/components/*.md") {
		docs[filepath.Base(d)[:3]]++
	}
	for id, n := range pages {
		if n != 1 || docs[id] != 1 {
			t.Errorf("component %s: %d gallery pages, %d docs; want 1 and 1", id, n, docs[id])
		}
	}
	for id, n := range docs {
		if pages[id] == 0 {
			t.Errorf("doc %s (%d files) has no gallery page", id, n)
		}
	}
}
