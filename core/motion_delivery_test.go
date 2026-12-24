package core

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// motionDocHeld reports whether doc's first Go block holds code and is, comments aside, body, an Example's; a missing Example has none.
func motionDocHeld(t *testing.T, doc, body string) bool {
	t.Helper()
	block := docsGoBlock.FindStringSubmatch(doc)
	if block == nil {
		return false
	}
	code := docsLines(t, block[1])
	return len(code) > 0 && slices.Equal(code, docsLines(t, body))
}

func TestMotionDocHeld(t *testing.T) {
	for name, c := range map[string]struct {
		doc, body string
		want      bool
	}{
		"same":                          {"```go\nSeal()\n```", "Seal()", true},
		"other":                         {"```go\nSeal()\n```", "Wax()", false},
		"no block":                      {"# 281", "", false},
		"empty, no Example":             {"```go\n```", "", false},
		"comment, as the Example":       {"```go\n// wax\n```", "// wax", false},
		"block comment, as the Example": {"```go\n/* wax */\n```", "/* wax */", false},
		"other comments":                {"```go\nSeal() // wax\n```", "Seal() /* wax */", true},
		"other spaces":                  {"```go\nSeal(\"a b\")\n```", "\n\tSeal( \"a b\" )\n", true},
		"other string":                  {"```go\nSeal(\"a b\")\n```", "Seal(\"ab\")", false},
	} {
		if got := motionDocHeld(t, c.doc, c.body); got != c.want {
			t.Errorf("%s: held %v, want %v", name, got, c.want)
		}
	}
}

func TestMotionDocsMatchExampleBodies(t *testing.T) {
	examples, compiled := map[string]string{}, map[string]bool{}
	for _, src := range readGlob(t, "../feedback/example_*_test.go") {
		for name, body := range exampleBodies(t, src) {
			examples[name], compiled[name] = body, !strings.HasPrefix(src, oldTag)
		}
	}
	count, waiting := 0, 0
	for path, doc := range readGlob(t, "../docs/components/*.md") {
		id := filepath.Base(path)[:3]
		if id < "281" || id > "300" {
			continue
		}
		name := strings.Fields(strings.SplitN(doc, "\n", 2)[0])[2]
		if !motionDocHeld(t, doc, examples[name]) {
			t.Errorf("%s differs from Example%s body", path, name)
		}
		for _, section := range []string{"用途", "最小示例", "参数", "状态", "事件", "键盘操作", "限制"} {
			if !strings.Contains(doc, "## "+section) {
				t.Errorf("%s missing %s", path, section)
			}
		}
		count++
		if !compiled[name] {
			waiting++
		}
	}
	t.Logf("%d pages compared, %d of them with an Example that is not compiled yet", count, waiting)
	if count != 20 {
		t.Fatalf("docs %d", count)
	}
}
