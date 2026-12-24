package chat

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSourcesPanelOrderOpenAndScroll(t *testing.T) {
	var many []Source
	for i := range 20 {
		many = append(many, Source{Title: fmt.Sprintf("Source title %d", i+1), URL: fmt.Sprintf("https://example.com/%d", i+1)})
	}
	var st CitationState
	opened := 0
	tt := open(t, 400, 300, func() {
		ui.Column().Style(s.Width(360), s.Height(300)).Children(func() {
			SourcesPanel(many, &st, func(n int) { opened = n })
		})
	})
	first, _ := tt.Find("Source title 1")
	second, _ := tt.Find("Source title 2")
	if !tt.HasText("Sources (20)") || second.Y <= first.Y {
		t.Fatalf("order or header: %q", tt.Texts())
	}
	_ = tt.Click("Open Source title 2")
	if opened != 2 {
		t.Fatalf("opened %d", opened)
	}
	st.Active.Set(18)
	tt.Frame()
	tt.Frame()
	r, ok := tt.Find("Source title 18")
	if !ok || r.Y < 0 || r.Y+r.H > 300 {
		t.Fatalf("active source not scrolled into view: %v %v", r, ok)
	}
}

func TestSourcesPanelEmptyAndBadActive(t *testing.T) {
	var st CitationState
	tt := open(t, 300, 200, func() { SourcesPanel([]Source(nil), &st, func(int) {}) })
	if !tt.HasText("No sources") {
		t.Fatalf("texts %q", tt.Texts())
	}
	defer func() {
		if recover() == nil {
			t.Fatal("no panic for an Active past the list")
		}
	}()
	st.Active.Set(4)
	tt.Frame()
}

func TestSourcesPanelSnapshot(t *testing.T) {
	var st CitationState
	st.Active.Set(2)
	snapshot(t, "sources_panel", 380, 420, func() {
		ui.Column().Style(s.Padding(16), s.Height(420)).Children(func() { SourcesPanel(sourcesSample, &st, func(int) {}) })
	})
}

func TestSourcesPanelLargeData(t *testing.T) {
	sources := make([]Source, 100000)
	for i := range sources {
		sources[i] = Source{Title: fmt.Sprintf("Archive %d", i), URL: "https://example.com"}
	}
	var st CitationState
	tt := open(t, 400, 300, func() {
		ui.Column().Style(s.Width(360), s.Height(300)).Children(func() { SourcesPanel(sources, &st, func(int) {}) })
	})
	if n := len(tt.Texts()); n > 250 {
		t.Fatalf("built %d labels for 100000 sources, want <= 250", n)
	}
	st.Active.Set(99999)
	tt.Frame()
	r, ok := tt.Find("Archive 99998")
	if !ok || r.Y < 0 || r.Y+r.H > 300 {
		t.Fatalf("active source bounds %v found %v", r, ok)
	}
}

func TestSourcesPanelRepeatsCitationLocate(t *testing.T) {
	sources := make([]Source, 100)
	for i := range sources {
		sources[i] = Source{Title: fmt.Sprintf("Archive %d", i+1), URL: "https://example.com"}
	}
	var st CitationState
	actions := 0
	tt := open(t, 400, 300, func() {
		ui.Column().Style(s.Height(s.Fill)).Children(func() {
			CitationBadge(90, sources[89], &st).OnChange(func() { actions++ })
			ui.Column().Style(s.Height(250)).Children(func() { SourcesPanel(sources, &st, func(int) {}) })
		})
	})
	for i := range 2 {
		if err := tt.Click("Source 90: Archive 90"); err != nil {
			t.Fatal(err)
		}
		b, ok := tt.Find("Archive 90")
		if !ok || b.H == 0 || b.Y < 0 || b.Y+b.H > 300 || actions != 1 {
			t.Fatalf("locate %d: bounds %v found %v events %d", i+1, b, ok, actions)
		}
		tt.Scroll(ui.Point{X: 100, Y: 150}, 0, -100000)
	}
}
