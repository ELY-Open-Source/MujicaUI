package display

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type tagCounts struct{ clicked, closed int }

// tagTester shows a clickable, closable tag that counts into n.
func tagTester(t *testing.T, icon string, off func() bool, n *tagCounts) *ui.Tester {
	t.Helper()
	return open(t, 300, 100, func() {
		ui.Row().Style(s.Align(s.Start)).Children(func() {
			Tag("Velvet", TagOptions{Icon: icon, OnClick: func() { n.clicked++ }, OnClose: func() { n.closed++ }}).Disabled(off)
		})
	})
}

func TestTagClickAndCloseAreSeparate(t *testing.T) {
	var n tagCounts
	tt := tagTester(t, "star", fixed(false), &n)
	must(t, tt.Click("Remove Velvet"))
	if n != (tagCounts{0, 1}) {
		t.Fatalf("after close click %+v", n)
	}
	must(t, tt.Click("Velvet"))
	if n != (tagCounts{1, 1}) {
		t.Fatalf("after label click %+v", n)
	}
}

func TestTagKeyboard(t *testing.T) {
	var n tagCounts
	tt := tagTester(t, "", fixed(false), &n)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyDelete)
	tt.Key(0, ui.KeyBackspace)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Remove Velvet") {
		t.Fatal("remove button not second focus stop")
	}
	tt.Key(0, ui.KeySpace)
	if n != (tagCounts{1, 3}) {
		t.Fatalf("counts %+v", n)
	}
}

func TestTagPlainTakesNoFocus(t *testing.T) {
	tt := open(t, 300, 100, func() { Tag("Velvet", TagOptions{}) })
	_ = tt.Click("Velvet")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if tt.Focused("Velvet") {
		t.Fatal("plain tag took the focus")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Velvet"); ok {
		t.Fatal("plain tag reads as a button")
	}
}

func TestTagDisabled(t *testing.T) {
	var n tagCounts
	tt := tagTester(t, "", fixed(true), &n)
	_ = tt.Click("Velvet")
	_ = tt.Click("Remove Velvet")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyDelete)
	if n != (tagCounts{}) {
		t.Fatalf("disabled tag reacted: %+v", n)
	}
}

func TestTagFollowsLabel(t *testing.T) {
	label := ui.NewSignal("Velvet")
	tt := open(t, 300, 100, func() { Tag(label, TagOptions{OnClick: func() {}, OnClose: func() {}}) })
	label.Set("Silk")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Remove Silk"); !ok || !tt.HasExactText("Silk") || tt.HasText("Velvet") {
		t.Fatalf("texts %v", tt.Texts())
	}
}

func TestTagNeedsLabel(t *testing.T) {
	panics(t, "mujica: Tag needs a label", func() { Tag("", TagOptions{}) })
	panics(t, "mujica: Tag needs a label", func() { Tag((*ui.Signal[string])(nil), TagOptions{}) })
}

func TestTagSnapshot(t *testing.T) {
	snapshot(t, "tag", 480, 80, func() {
		ui.Row().Style(s.Padding(24), s.Gap(8), s.Align(s.Center)).Children(func() {
			Tag("Baroque", TagOptions{})
			Tag("Favorite", TagOptions{Icon: "star", OnClick: func() {}})
			Tag("Archive", TagOptions{OnClose: func() {}})
			Tag("Locked", TagOptions{Icon: "lock", OnClose: func() {}}).Disabled(true)
		})
	})
}

func TestTagDisabledAncestorBlocksDelete(t *testing.T) {
	closed, off := 0, ui.NewSignal(false)
	tt := open(t, 300, 100, func() {
		ui.Row().Disabled(off).Children(func() { Tag("Velvet", TagOptions{OnClick: func() {}, OnClose: func() { closed++ }}) })
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDelete)
	if closed != 1 {
		t.Fatalf("closed %d times before, want 1", closed)
	}
	off.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyDelete)
	tt.Key(0, ui.KeyBackspace)
	if closed != 1 {
		t.Fatalf("closed %d times under a disabled ancestor", closed-1)
	}
}

func TestTagTextScale(t *testing.T) {
	var w [2]float32
	for i, scale := range []float32{1, 2} {
		var e ui.Element
		tt := open(t, 400, 200, func() {
			ui.Row().Style(s.Align(s.Start)).Children(func() { e = Tag("Velvet", TagOptions{}) })
		})
		tt.SetPreferences(ui.Preferences{TextScale: scale})
		tt.Frame()
		w[i] = e.LayoutBounds().W
	}
	if w[0] <= 0 || w[1] < w[0]*1.5 {
		t.Fatalf("width %v at 2x, %v at 1x", w[1], w[0])
	}
}
