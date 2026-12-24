package input

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func TestCopyButtonCopiesAndAnnounces(t *testing.T) {
	n, text := 0, ui.NewSignal("sk-live-123")
	tt := open(t, 400, 200, func() {
		ui.Row().Children(func() { CopyButton(text, CopyButtonOptions{Label: "Copy key", OnCopy: func() { n++ }}) })
	})
	before := onlyButton(t, tt).Bounds.W
	must(t, tt.Click("Copy key"))
	if tt.Clipboard() != "sk-live-123" || n != 1 {
		t.Fatalf("clipboard %q, copies %d", tt.Clipboard(), n)
	}
	if !tt.HasText("Copied") || !slices.Contains(tt.Announcements(), "Copied") {
		t.Fatalf("texts %q", tt.Texts())
	}
	if w := onlyButton(t, tt).Bounds.W; w != before {
		t.Fatalf("width %v changed from %v", w, before)
	}
	text.Set("sk-live-456")
	tt.Frame()
	must(t, tt.Click("Copied"))
	if tt.Clipboard() != "sk-live-456" || n != 2 {
		t.Fatalf("after a change: clipboard %q, copies %d", tt.Clipboard(), n)
	}
}

func TestCopyButtonKeyboardRevertAndDisabled(t *testing.T) {
	off, n := ui.NewSignal(false), 0
	tt := snaptest.Open(t, 300, 200, core.Settings{Locale: core.ZhCN}, ui.TesterOptions{}, func() {
		CopyButton("abc", CopyButtonOptions{OnCopy: func() { n++ }}).Disabled(off)
	})
	keys(tt, ui.KeyTab, ui.KeySpace)
	if tt.Clipboard() != "abc" {
		t.Fatalf("Space copied %q", tt.Clipboard())
	}
	if _, ok := tt.Find("已复制"); !ok {
		t.Fatal("icon button lacks the copied name")
	}
	tt.Advance(copyButtonShown + 50*time.Millisecond)
	if _, ok := tt.Find("复制"); !ok {
		t.Fatal("did not revert to Copy")
	}
	tt.SetClipboard("")
	off.Set(true)
	tt.Frame()
	_ = tt.Click("复制")
	if tt.Clipboard() != "" || n != 1 {
		t.Fatalf("disabled button copied %q, copies %d", tt.Clipboard(), n)
	}
}

func TestCopyButtonCopyingAgainStartsTheTimeOver(t *testing.T) {
	shown := ui.NewSignal(true)
	tt := open(t, 300, 200, func() {
		ui.Show(shown, func() { CopyButton("abc", CopyButtonOptions{Label: "Copy"}) })
	})
	must(t, tt.Click("Copy"))
	tt.Advance(copyButtonShown * 3 / 4)
	must(t, tt.Click("Copied"))
	tt.Advance(copyButtonShown * 3 / 4)
	if !tt.HasExactText("Copied") || tt.Timers() != 1 {
		t.Fatalf("texts %q, %d timers", tt.Texts(), tt.Timers())
	}
	shown.Set(false)
	tt.Frame()
	if tt.Timers() != 0 {
		t.Fatalf("%d timers outlast the button", tt.Timers())
	}
}

func TestCopyButtonNeedsText(t *testing.T) {
	panics(t, "mujica: CopyButton requires non-nil text", func() { CopyButton((*ui.Signal[string])(nil), CopyButtonOptions{}) })
}

func TestCopyButtonSnapshot(t *testing.T) {
	snapshot(t, "copy_button", 360, 80, func() {
		ui.Row().Style(s.Padding(16), s.Gap(12)).Children(func() {
			CopyButton("x", CopyButtonOptions{})
			CopyButton("x", CopyButtonOptions{Label: "Copy link"})
			CopyButton("x", CopyButtonOptions{Label: "Copy"}).Disabled(true)
		})
	})
}
