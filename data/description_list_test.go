package data

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var descItems = []DescriptionItem{
	{ID: "archivist", Label: "Archivist", Value: "Sister Agnès", Copyable: true},
	{ID: "shelf", Label: "Shelf", Value: "North vault, row 7"},
	{ID: "seal", Label: "Seal", Value: "Wine-red wax, cracked", Span: -1},
}

func TestDescriptionListColumnsAndCopy(t *testing.T) {
	width := ui.NewSignal(s.Length(560))
	copied := ""
	tt := show(t, 700, 400, func() {
		ui.Column().Style(s.Width(width)).Children(func() {
			DescriptionList(descItems, DescriptionListOptions{OnCopy: func(id string) { copied += id }})
		})
	})
	a, _ := tt.Find("Archivist")
	b, _ := tt.Find("Shelf")
	seal, _ := tt.Find("Seal")
	if a.Y != b.Y || b.X <= a.X || seal.Y <= a.Y {
		t.Fatalf("two columns expected: %v %v %v", a, b, seal)
	}
	if err := tt.Click("Copy Archivist"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != "Sister Agnès" || copied != "archivist" {
		t.Fatalf("clipboard %q copied %q", tt.Clipboard(), copied)
	}
	if _, ok := tt.Find("Copied"); !ok {
		t.Fatal("copied mark missing")
	}
	width.Set(300)
	tt.Frame()
	tt.Frame() // the columns follow the width of the frame before
	a, _ = tt.Find("Archivist")
	b, _ = tt.Find("Shelf")
	if b.Y <= a.Y || b.X != a.X {
		t.Fatalf("narrow width kept columns: %v %v", a, b)
	}
}

func TestDescriptionListSpan(t *testing.T) {
	tt := show(t, 950, 300, func() {
		ui.Column().Style(s.Width(900)).Children(func() {
			DescriptionList([]DescriptionItem{{ID: "A", Label: "A", Value: "a", Span: 2}, {ID: "B", Label: "B", Value: "b"}, {ID: "C", Label: "C", Value: "c"}}, DescriptionListOptions{Columns: 3})
		})
	})
	a, _ := tt.Find("a")
	b, _ := tt.Find("b")
	cc, _ := tt.Find("c")
	if b.Y != a.Y || cc.Y <= a.Y {
		t.Fatalf("span 2 of 3: a %v b %v c %v", a, b, cc)
	}
}

func TestDescriptionListBadOptions(t *testing.T) {
	panics(t, "mujica: DescriptionList with negative Columns or MinColumnWidth", func() {
		show(t, 100, 100, func() { DescriptionList([]DescriptionItem(nil), DescriptionListOptions{Columns: -1}) })
	})
}

func TestDescriptionListFollows(t *testing.T) {
	items := ui.NewSignalFunc(descItems, nil)
	tt := show(t, 700, 400, func() { DescriptionList(items, DescriptionListOptions{}) })
	items.Set([]DescriptionItem{{ID: "shelf", Label: "Shelf", Value: "South vault"}})
	tt.Frame()
	if tt.HasText("Archivist") || !tt.HasText("South vault") {
		t.Fatalf("not followed: %q", tt.Texts())
	}
}

func TestDescriptionListSnapshot(t *testing.T) {
	snapshot(t, "description_list", 560, 200, func() {
		ui.Column().Style(s.Padding(20)).Children(func() { DescriptionList(descItems, DescriptionListOptions{}) })
	})
}
