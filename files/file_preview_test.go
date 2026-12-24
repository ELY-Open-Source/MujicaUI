package files

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
)

type previewProbe struct {
	f                       PreviewFile
	opts                    FilePreviewOptions
	closed, opened, retried int
}

func (p *previewProbe) view() {
	opts := p.opts
	opts.OnClose, opts.OnOpen, opts.OnRetry = func() { p.closed++ }, func() { p.opened++ }, func() { p.retried++ }
	FilePreview(func() PreviewFile { return p.f }, opts).Style(s.Size(480, 300))
}

func TestFilePreviewKinds(t *testing.T) {
	cases := []struct {
		f    PreviewFile
		want string
	}{
		{PreviewFile{Name: "seal.go", Text: "package court\nfunc Seal() {}"}, "func Seal() {}"},
		{PreviewFile{Name: "notes.md", Text: "# The court"}, "# The court"},
		{PreviewFile{Name: "deed.pdf", Size: 4096}, "No preview for PDF files"},
		{PreviewFile{Name: "crest.svg", Image: ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 4 4"><rect width="4" height="4"/></svg>`))}, "crest.svg"},
	}
	for _, tc := range cases {
		tt := show(t, 500, 320, (&previewProbe{f: tc.f}).view)
		if !tt.HasText(tc.want) {
			t.Fatalf("%s: texts %q", tc.f.Name, tt.Texts())
		}
	}
	tt := show(t, 500, 320, (&previewProbe{f: PreviewFile{Name: "deed.pdf", Size: 4096}}).view)
	if !tt.HasText("4 KB") {
		t.Fatal("size missing")
	}
}

func TestFilePreviewActions(t *testing.T) {
	p := &previewProbe{f: PreviewFile{Name: "notes.md", Text: "text"}}
	tt := show(t, 500, 320, p.view)
	_ = tt.Click("Open")
	_ = tt.Click("Close preview")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEscape)
	if p.opened != 1 || p.closed != 2 {
		t.Fatalf("opened %d closed %d", p.opened, p.closed)
	}
}

func TestFilePreviewStatusAndNoName(t *testing.T) {
	p := &previewProbe{f: PreviewFile{Name: "big.log"}, opts: FilePreviewOptions{
		Status: func() data.DataStatus { return data.DataFailed }, Error: func() string { return "read denied" }}}
	tt := show(t, 500, 320, p.view)
	if !tt.HasText("read denied") {
		t.Fatalf("texts %q", tt.Texts())
	}
	_ = tt.Click("Retry")
	if p.retried != 1 {
		t.Fatal("retry not reported")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("missing name did not panic")
		}
	}()
	ui.NewTester(func() { core.Use(nil, (&previewProbe{}).view) }, 500, 320)
}

func TestFilePreviewSnapshot(t *testing.T) {
	snapshot(t, "file_preview", 500, 340, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			FilePreview(func() PreviewFile {
				return PreviewFile{Name: "seal.go", Size: 912, Text: "package court\n\n// Seal stamps a decree.\nfunc Seal(d string) int {\n\treturn len(d)\n}"}
			}, FilePreviewOptions{}).Style(s.Height(316))
		})
	})
}

func TestFilePreviewEmptyCode(t *testing.T) {
	for _, f := range []PreviewFile{{Name: "empty.go"}, {Name: "empty.html"}, {Name: "empty.custom", Language: "go"}} {
		tt := show(t, 500, 320, (&previewProbe{f: f}).view)
		if tt.HasText("No preview for GO files") || tt.HasText("No preview for HTML files") || tt.HasText("No preview for CUSTOM files") {
			t.Fatalf("empty code shows unsupported type: %s", f.Name)
		}
	}
}

func TestFilePreviewLargeCode(t *testing.T) {
	file := ui.NewSignal(PreviewFile{Name: "large.go", Text: strings.Repeat("var seal = 1\n", 100000)})
	tt := show(t, 500, 320, func() { FilePreview(file.Get, FilePreviewOptions{}).Style(s.Size(480, 300)) })
	n := 0
	for _, text := range tt.Texts() {
		if strings.Contains(text, "var seal = 1") {
			n++
		}
	}
	if n == 0 || n > 60 {
		t.Fatalf("built %d code lines", n)
	}
	file.Set(PreviewFile{Name: "large.go", Text: "package court"})
	tt.Frame()
	if !tt.HasText("package court") {
		t.Fatalf("changed preview kept its lines: %q", tt.Texts())
	}
}
