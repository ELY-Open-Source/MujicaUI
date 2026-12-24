package files

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
)

type renameProbe struct {
	name              *ui.Signal[string]
	editing           *ui.Signal[bool]
	disabled          *ui.Signal[bool]
	folder            bool
	renamed, canceled int
}

func newRenameProbe(name string, editing bool) *renameProbe {
	return &renameProbe{name: ui.NewSignal(name), editing: ui.NewSignal(editing), disabled: ui.NewSignal(false)}
}

func (p *renameProbe) view() {
	ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
		RenameInline(p.name, p.editing, RenameInlineOptions{Folder: p.folder, OnCancel: func() { p.canceled++ },
			Validate: func(n string) string {
				if strings.ContainsRune(n, '/') {
					return "No slashes"
				}
				return ""
			}}).Disabled(p.disabled.Get).OnChange(func() { p.renamed++ })
		input.Button("Elsewhere", func() {}, input.ButtonOptions{})
	})
}

func TestRenameStem(t *testing.T) {
	for in, want := range map[string]string{"seal.txt": "seal", "a.tar.gz": "a.tar", ".env": ".env", "README": "README"} {
		if got := renameStem(in, false); got != want {
			t.Errorf("%s: stem %q, want %q", in, got, want)
		}
	}
	if renameStem("v1.2", true) != "v1.2" {
		t.Fatal("folder stem dropped its dot part")
	}
}

func TestRenameInlineTypingReplacesStem(t *testing.T) {
	p := newRenameProbe("seal.txt", true)
	tt := show(t, 400, 200, p.view)
	if !tt.Focused("Name") {
		t.Fatal("editor did not take the focus")
	}
	tt.Type("wax")
	tt.Type("y")
	tt.Key(0, ui.KeyEnter)
	if p.name.Peek() != "waxy.txt" || p.renamed != 1 || p.editing.Peek() {
		t.Fatalf("name %q renamed %d editing %v", p.name.Peek(), p.renamed, p.editing.Peek())
	}
}

func TestRenameInlineKeysAroundSelection(t *testing.T) {
	p := newRenameProbe("seal.txt", true)
	tt := show(t, 400, 200, p.view)
	tt.Key(0, ui.KeyLeft)
	tt.Type("royal ")
	tt.Key(0, ui.KeyEnter)
	if p.name.Peek() != "royal seal.txt" {
		t.Fatalf("Left then typing gave %q", p.name.Peek())
	}
	p.editing.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyBackspace)
	tt.Type("crest")
	tt.Key(0, ui.KeyEnter)
	if p.name.Peek() != "crest.txt" {
		t.Fatalf("Backspace then typing gave %q", p.name.Peek())
	}
	p.editing.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	tt.Type("s")
	tt.Key(0, ui.KeyEnter)
	if p.name.Peek() != "crests.txt" {
		t.Fatalf("Right then typing gave %q", p.name.Peek())
	}
}

func TestRenameInlineValidationAndCancel(t *testing.T) {
	p := newRenameProbe("seal.txt", true)
	tt := show(t, 400, 200, p.view)
	tt.Type("a/b")
	tt.Key(0, ui.KeyEnter)
	if !p.editing.Peek() || p.name.Peek() != "seal.txt" || !tt.HasText("No slashes") {
		t.Fatalf("invalid name accepted: %q %q", p.name.Peek(), tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	if p.editing.Peek() || p.name.Peek() != "seal.txt" || p.canceled != 1 {
		t.Fatalf("Escape: name %q editing %v canceled %d", p.name.Peek(), p.editing.Peek(), p.canceled)
	}
}

func TestRenameInlineBlurCommitsAndFolder(t *testing.T) {
	p := newRenameProbe("v1.2", true)
	p.folder = true
	tt := show(t, 400, 200, p.view)
	tt.Type("archive")
	if err := tt.Click("Elsewhere"); err != nil {
		t.Fatal(err)
	}
	if p.name.Peek() != "archive" || p.editing.Peek() {
		t.Fatalf("blur gave %q editing %v", p.name.Peek(), p.editing.Peek())
	}
}

func TestRenameInlineDoubleClickAndDisabled(t *testing.T) {
	p := newRenameProbe("seal.txt", false)
	tt := show(t, 400, 200, p.view)
	r, _ := tt.Find("seal.txt")
	doubleClick(tt, ui.Point{X: r.X + 4, Y: r.Y + 4})
	if !p.editing.Peek() {
		t.Fatal("double click did not start editing")
	}
	p.disabled.Set(true)
	tt.Frame()
	if p.editing.Peek() || p.canceled != 1 {
		t.Fatal("disabling did not end the edit")
	}
}

func TestRenameInlineSnapshot(t *testing.T) {
	snapshot(t, "rename_inline", 360, 110, func() {
		ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
			RenameInline(ui.NewSignal("royal seal.txt"), ui.NewSignal(true), RenameInlineOptions{})
			RenameInline(ui.NewSignal("ledger.md"), ui.NewSignal(false), RenameInlineOptions{})
		})
	})
}

func TestRenameInlineCompositionCommit(t *testing.T) {
	p := newRenameProbe("seal.txt", true)
	tt := show(t, 400, 200, p.view)
	tt.Compose("印", 1)
	tt.Type("印章")
	tt.Key(0, ui.KeyEnter)
	if p.name.Peek() != "印章.txt" || p.renamed != 1 {
		t.Fatalf("committed name %q", p.name.Peek())
	}
}

func TestRenameInlineNativeTypingAndPaste(t *testing.T) {
	p := newRenameProbe("seal.txt", true)
	tt := show(t, 400, 200, p.view)
	tt.KeyPress(0, ui.KeyW)
	tt.Type("w")
	tt.Key(0, ui.KeyEnter)
	if p.name.Peek() != "w.txt" {
		t.Fatalf("native typing renamed %q", p.name.Peek())
	}
	p.editing.Set(true)
	tt.Frame()
	tt.SetClipboard("wax")
	tt.Key(ui.Cmd, ui.KeyV)
	tt.Key(0, ui.KeyEnter)
	if p.name.Peek() != "wax.txt" {
		t.Fatalf("paste renamed %q", p.name.Peek())
	}
}
