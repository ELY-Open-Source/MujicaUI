package chat

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var sourcesSample = []Source{
	{Title: "The Palace of Versailles", URL: "https://example.com/versailles", Site: "example.com",
		Snippet: "Seat of the court from 1682.", Published: time.Date(2025, 5, 4, 0, 0, 0, 0, time.UTC)},
	{Title: "Hall of Mirrors", URL: "https://example.org/hall", Snippet: "Seventeen arches of mirrors face the garden."},
	{Title: "Court etiquette", URL: "https://example.net/etiquette", Site: "example.net"},
}

// citationApp shares state between inline citations and sources.
type citationApp struct {
	st     CitationState
	opened []int
}

func (a *citationApp) view() {
	ui.Row().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(16), s.Align(s.Start)).Children(func() {
		ui.Row().Style(s.Gap(4)).Children(func() {
			ui.Text("The court moved in 1682")
			CitationBadge(1, sourcesSample[0], &a.st)
			CitationBadge(3, sourcesSample[2], &a.st)
		})
		ui.Column().Style(s.Width(300), s.Height(400)).Children(func() {
			SourcesPanel(sourcesSample, &a.st, func(n int) { a.opened = append(a.opened, n) })
		})
	})
}

func TestCitationBadgeActivatesAndPreviews(t *testing.T) {
	a := &citationApp{}
	tt := open(t, 900, 500, a.view)
	r, ok := tt.Find("Source 3: Court etiquette")
	if !ok {
		t.Fatal("badge not named")
	}
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Frame()
	if a.st.hover.Peek() != 3 {
		t.Fatalf("hover %d, want 3", a.st.hover.Peek())
	}
	tt.Advance(600 * time.Millisecond)
	if n := len(tt.Texts()); n == 0 || !tt.HasText("example.net") {
		t.Fatalf("no preview card: %q", tt.Texts())
	}
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if a.st.Active.Peek() != 3 {
		t.Fatalf("active %d", a.st.Active.Peek())
	}
	tt.MoveTo(ui.Point{X: 5, Y: 480})
	tt.Frame()
	if a.st.hover.Peek() != 0 {
		t.Fatalf("hover %d after leaving", a.st.hover.Peek())
	}
}

func TestCitationBadgeKeyboard(t *testing.T) {
	a := &citationApp{}
	tt := open(t, 900, 500, a.view)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if a.st.Active.Peek() != 1 {
		t.Fatalf("Enter on the first badge: active %d", a.st.Active.Peek())
	}
}

func TestCitationBadgeChangeAndFollow(t *testing.T) {
	var st CitationState
	changes := 0
	tt := open(t, 200, 100, func() { CitationBadge(1, sourcesSample[0], &st).OnChange(func() { changes++ }) })
	before := encode(t, tt.Image())
	st.Active.Set(1)
	tt.Advance(time.Second)
	if string(before) == string(encode(t, tt.Image())) || changes != 0 {
		t.Fatalf("set from outside: no new look, or OnChange ran %d times", changes)
	}
	st.Active.Set(0)
	tt.Frame()
	_ = tt.Click("Source 1: The Palace of Versailles")
	_ = tt.Click("Source 1: The Palace of Versailles")
	if st.Active.Peek() != 1 || changes != 1 {
		t.Fatalf("active %d changes %d", st.Active.Peek(), changes)
	}
}

func TestCitationBadgeBadNumber(t *testing.T) {
	var st CitationState
	mustPanic(t, "mujica: CitationBadge needs", func() { render(func() { CitationBadge(0, sourcesSample[0], &st) }) })
}

func TestCitationBadgeSnapshot(t *testing.T) {
	st := &CitationState{}
	st.Active.Set(2)
	snapshot(t, "citation_badge", 360, 60, func() {
		ui.Row().Style(s.Padding(16), s.Gap(4)).Children(func() {
			ui.Text("Seventeen arches")
			CitationBadge(1, sourcesSample[0], st)
			CitationBadge(2, sourcesSample[1], st)
		})
	})
}

func TestCitationBadgeHitAreaAndDisabledPreview(t *testing.T) {
	var st CitationState
	off := ui.NewSignal(false)
	tt := open(t, 240, 160, func() {
		ui.Row().Style(s.Padding(16)).Disabled(off.Get).Children(func() {
			CitationBadge(1, sourcesSample[0], &st)
		})
	})
	b, _ := tt.Find("Source 1: The Palace of Versailles")
	if b.W < 28 || b.H < 28 {
		t.Errorf("hit area %v, want at least 28x28", b)
	}
	tt.Key(0, ui.KeyTab)
	tt.Advance(550 * time.Millisecond)
	off.Set(true)
	tt.Advance(time.Second)
	tt.Key(0, ui.KeyEnter)
	if tt.HasText("Seat of the court from 1682.") || st.Active.Peek() != 0 {
		t.Errorf("disabled preview or activation: active %d texts %q", st.Active.Peek(), tt.Texts())
	}
}

func TestCitationBadgePreviewFitsNarrowWindow(t *testing.T) {
	var st CitationState
	tt := open(t, 180, 120, func() {
		ui.Row().Style(s.Padding(8)).Children(func() { CitationBadge(1, sourcesSample[0], &st) })
	})
	tt.Key(0, ui.KeyTab)
	tt.Advance(550 * time.Millisecond)
	preview, ok := tt.Find("Source preview")
	if !ok || preview.X < 0 || preview.X+preview.W > 180 || preview.Y+preview.H > 120 {
		t.Fatalf("preview content outside window: %v found %v", preview, ok)
	}
}

func TestCitationBadgeRemovedOwnerClearsHover(t *testing.T) {
	show := ui.NewSignal(true)
	var st CitationState
	tt := open(t, 400, 300, func() {
		ui.Column().Children(func() {
			ui.Row().Style(s.Height(36)).Children(func() {
				ui.Show(show, func() { CitationBadge(1, sourcesSample[0], &st) })
			})
			ui.Row().Style(s.Width(300)).Children(func() { SourceCard(1, sourcesSample[0], &st, func() {}) })
		})
	})
	b, _ := tt.Find("Source 1: The Palace of Versailles")
	tt.MoveTo(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	tt.Frame()
	if st.hover.Peek() != 1 {
		t.Fatal("hover did not activate")
	}
	show.Set(false)
	tt.MoveTo(ui.Point{X: 390, Y: 290})
	tt.Frame()
	if st.hover.Peek() != 0 {
		t.Fatalf("removed owner retained hover %d", st.hover.Peek())
	}
}
