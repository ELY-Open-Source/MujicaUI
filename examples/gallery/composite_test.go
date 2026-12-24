package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

// compositeTester opens the gallery on one composition at 1200×800.
func compositeTester(id string) (*gallery, *ui.Tester) {
	g := newGallery()
	g.selected.Set(id)
	return g, ui.NewTester(g.view, 1200, 800)
}

func click(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
}

// await renders frames until done holds or 5 seconds pass.
func await(tt *ui.Tester, done func() bool) {
	for deadline := time.Now().Add(5 * time.Second); !done() && time.Now().Before(deadline); {
		tt.Advance(20 * time.Millisecond)
	}
}

func TestCompositeSettingsSaveAndReset(t *testing.T) {
	g, tt := compositeTester(settingsID)
	s := &g.cSettings
	click(t, tt, "Appearance")
	click(t, tt, "Reduce motion")
	if !s.draft.reduce.Peek() || s.saved.Peek().reduce {
		t.Fatalf("draft reduce %v, saved reduce %v", s.draft.reduce.Peek(), s.saved.Peek().reduce)
	}
	if !tt.HasText("Unsaved changes") {
		t.Fatalf("no unsaved flag in %q", tt.Texts())
	}
	click(t, tt, "Save")
	if s.saved.Peek() != s.draft.values() || !s.saved.Peek().reduce {
		t.Fatalf("saved %+v, draft %+v", s.saved.Peek(), s.draft.values())
	}
	if !tt.HasText("Settings saved") || !tt.HasText("All changes saved") {
		t.Fatalf("no saved toast in %q", tt.Texts())
	}
	// The toast can lie over the footer's buttons.
	click(t, tt, "Dismiss notification")
	click(t, tt, "Reset")
	if s.draft.values() != settingsInitial || !s.saved.Peek().reduce {
		t.Fatalf("reset draft %+v, saved %+v", s.draft.values(), s.saved.Peek())
	}
	if !tt.HasText("Unsaved changes") {
		t.Fatal("reset away from the saved values is not flagged")
	}
	snaptest.Clean(t, tt)
}

func TestCompositeFilesFilterSelectDelete(t *testing.T) {
	g, tt := compositeTester(filesID)
	s := &g.cFiles
	click(t, tt, "Filter files")
	tt.Type("rehearsal")
	rows := len(data.DataTableRows(s.entries.Peek(), g.fileColumns(), s.sort.Peek(), s.query.Peek()))
	if s.query.Peek() != "rehearsal" || rows != 1 || !tt.HasText("rehearsal-0412.wav") || tt.HasText("stage-plot.png") {
		t.Fatalf("query %q shows %d rows, texts %q", s.query.Peek(), rows, tt.Texts())
	}
	click(t, tt, "Select row")
	if s.selection.PeekLen() != 1 || !s.selection.PeekHas(2) {
		t.Fatalf("selection %v", s.selection.PeekKeys())
	}
	click(t, tt, "Delete")
	if !s.deleting.Peek() || !slices.Equal(s.doomed, []int{2}) {
		t.Fatalf("deleting %v, doomed %v", s.deleting.Peek(), s.doomed)
	}
	click(t, tt, "Delete permanently")
	if len(s.entries.Peek()) != 7 || slices.ContainsFunc(s.entries.Peek(), func(f fileEntry) bool { return f.ID == 2 }) {
		t.Fatalf("entries after delete %+v", s.entries.Peek())
	}
	if s.deleting.Peek() || s.selection.PeekLen() != 0 {
		t.Fatalf("deleting %v, selection %d", s.deleting.Peek(), s.selection.PeekLen())
	}
	if !tt.HasText("Nothing matches “rehearsal”.") {
		t.Fatalf("no empty search state in %q", tt.Texts())
	}
	snaptest.Clean(t, tt)
}

func TestCompositeFormInvalidThenValid(t *testing.T) {
	g, tt := compositeTester(formID)
	s := &g.cForm
	click(t, tt, "Submit entry")
	if got := s.st.Error("name"); got != "Required" {
		t.Fatalf("name error %q", got)
	}
	if got := s.st.Error("terms"); got != "Accept the terms to continue." {
		t.Fatalf("terms error %q", got)
	}
	if !tt.Focused("Stage name") {
		t.Fatal("the first invalid field has no focus")
	}
	tt.Type("Mortis")
	click(t, tt, "Password")
	tt.Type("hunter22secret")
	click(t, tt, "Debut date") // the FormItem label now reaches the picker's text box
	tt.Type("2026-12-24")
	tt.Key(0, ui.KeyEnter)
	click(t, tt, "Roles")
	tt.Type("guitar")
	tt.Key(0, ui.KeyEnter)
	click(t, tt, "I accept the covenant of the masquerade")
	name, password, debut, tags := s.name.Peek(), s.password.Peek(), s.debut.Peek().Format("2006-01-02"), s.tags.Peek()
	if name != "Mortis" || password != "hunter22secret" || debut != "2026-12-24" || !slices.Equal(tags, []string{"guitar"}) || !s.terms.Peek() {
		t.Fatalf("values %q, password ok %v, %v %q %v", name, password == "hunter22secret", debut, tags, s.terms.Peek())
	}
	click(t, tt, "Submit entry")
	await(tt, func() bool { return tt.HasText("Submitting…") }) // the name check finishes first
	if !s.st.Submitting() {
		t.Fatalf("no loading overlay in %q", tt.Texts())
	}
	r, ok := tt.Find("Submit entry")
	if !ok {
		t.Fatal("no Submit entry button")
	}
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}) // the overlay blocks a second submit
	await(tt, func() bool { return s.phase.Peek() == formSucceeded })
	if s.phase.Peek() != formSucceeded || !tt.HasText("Entry received") {
		t.Fatalf("phase %d, texts %q", s.phase.Peek(), tt.Texts())
	}
	submits := 0
	for i, e := range g.events.Peek() {
		if strings.Contains(e.text, "hunter22secret") {
			t.Fatalf("password logged in event %d of page %s", i, e.page)
		}
		if e.page == formID && strings.HasPrefix(e.text, "submitted ") {
			submits++
		}
	}
	if submits != 1 {
		t.Fatalf("%d submits, want 1", submits)
	}
	snaptest.Clean(t, tt)
}
