package input

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var comboboxTestFonts = []string{"Garamond", "Georgia", "Baskerville", "Didot", "Bodoni"}

// comboboxRun is a Combobox named Font beside a button, and what it reported.
type comboboxRun struct {
	tt      *ui.Tester
	value   *ui.Signal[string]
	off     *ui.Signal[bool]
	changes int
	queries []string
}

func comboboxTester(t *testing.T, value string, opts ComboboxOptions) *comboboxRun {
	r := &comboboxRun{value: ui.NewSignal(value), off: ui.NewSignal(false)}
	opts.Label, opts.OnQuery = "Font", func(q string) { r.queries = append(r.queries, q) }
	r.tt = open(t, 500, 400, func() {
		ui.Row().Style(s.Padding(10), s.Gap(10), s.Align(s.Start)).Children(func() {
			Button("Other", func() {}, ButtonOptions{})
			Combobox(r.value, comboboxTestFonts, opts).Disabled(r.off).OnChange(func() { r.changes++ })
		})
	})
	return r
}

// want checks the value, the text in the field, the changes reported and the rows shown.
func (r *comboboxRun) want(t *testing.T, step, value, text string, changes int, rows ...string) {
	t.Helper()
	r.tt.Frame()
	var shown []string
	field := access(t, r.tt, "Font").Value
	texts := r.tt.Texts()
	if i := slices.Index(texts, field); i >= 0 {
		// The field itself comes first.
		texts = texts[i+1:]
	}
	for _, row := range texts {
		if slices.Contains(comboboxTestFonts, row) || strings.HasPrefix(row, "Use ") || row == "No matches" {
			shown = append(shown, row)
		}
	}
	// A row reads out its name and its text.
	shown = slices.Compact(shown)
	if r.value.Peek() != value || field != text || r.changes != changes || !slices.Equal(shown, rows) {
		t.Fatalf("%s: value %q field %q changes %d rows %q, want %q %q %d %q", step, r.value.Peek(), field, r.changes, shown, value, text, changes, rows)
	}
}

func (r *comboboxRun) retype(text string) {
	r.tt.Command("selectAll")
	r.tt.Type(text)
}

func TestComboboxFiltersAndChooses(t *testing.T) {
	r := comboboxTester(t, "", ComboboxOptions{})
	must(t, r.tt.Focus("Font"))
	r.tt.Type("bo")
	r.want(t, "typed", "", "bo", 0, "Bodoni")
	keys(r.tt, ui.KeyEnter)
	r.want(t, "Enter", "Bodoni", "Bodoni", 1)
	r.tt.Type("x")
	r.want(t, "typing goes on after the choice", "Bodoni", "Bodonix", 1, "No matches")
	r.retype("")
	keys(r.tt, ui.KeyBackspace)
	if !slices.Equal(r.queries, []string{"bo", "Bodonix", ""}) {
		t.Errorf("OnQuery heard %q", r.queries)
	}
}

func TestComboboxArrowsAndClick(t *testing.T) {
	r := comboboxTester(t, "", ComboboxOptions{})
	must(t, r.tt.Focus("Font"))
	keys(r.tt, ui.KeyDown, ui.KeyDown)
	r.want(t, "Down shows all", "", "", 0, comboboxTestFonts...)
	keys(r.tt, ui.KeyEnter)
	r.want(t, "Enter on the second", "Georgia", "Georgia", 1)
	keys(r.tt, ui.KeyDown)
	must(t, r.tt.Click("Didot"))
	r.want(t, "click", "Didot", "Didot", 2)
	if !r.tt.Focused("Font") {
		t.Error("a click on an option took the focus from the field")
	}
}

// TestComboboxTypingEnds holds what v0.8.3 did at each step, measured on it.
func TestComboboxTypingEnds(t *testing.T) {
	r := comboboxTester(t, "Didot", ComboboxOptions{})
	must(t, r.tt.Click("Font"))
	r.want(t, "click", "Didot", "Didot", 0, comboboxTestFonts...)
	r.retype("bo")
	r.want(t, "typed", "Didot", "bo", 0, "Bodoni")
	must(t, r.tt.Click("Show options"))
	r.want(t, "the arrow reverts and shows all", "Didot", "Didot", 0, comboboxTestFonts...)
	keys(r.tt, ui.KeyEscape)
	r.want(t, "Escape", "Didot", "Didot", 0)
	r.retype("ge")
	r.value.Set("Bodoni")
	r.want(t, "set while typing", "Bodoni", "ge", 0, "Georgia")
	must(t, r.tt.Click("Other"))
	r.want(t, "blur", "Bodoni", "Bodoni", 0)
	r.value.Set("Didot")
	r.want(t, "set at rest", "Didot", "Didot", 0)
	must(t, r.tt.Click("Font"))
	r.retype("zzz")
	keys(r.tt, ui.KeyEnter)
	r.want(t, "Enter with no match", "Didot", "zzz", 0, "No matches")
}

// TestComboboxClickWhileTyping clicks in the text, which keeps the typing, and beside the arrow, which ends it, as measured on v0.8.3.
func TestComboboxClickWhileTyping(t *testing.T) {
	r := comboboxTester(t, "Didot", ComboboxOptions{})
	must(t, r.tt.Focus("Font"))
	r.retype("ge")
	must(t, r.tt.Click("Font"))
	r.want(t, "in the text", "Didot", "ge", 0, "Georgia")
	arrow := access(t, r.tt, "Show options").Bounds
	beside := ui.Point{X: arrow.X + arrow.W + 4, Y: arrow.Center().Y}
	r.tt.Press(beside, 0)
	r.tt.Release(beside)
	r.want(t, "beside the arrow", "Didot", "Didot", 0)
	if !r.tt.Focused("Font") {
		t.Error("a click on the frame did not focus the field")
	}
}

// TestComboboxScrollsToHighlighted goes down past the popup's height.
func TestComboboxScrollsToHighlighted(t *testing.T) {
	var many []string
	for i := range 20 {
		many = append(many, fmt.Sprintf("Font %02d", i))
	}
	tt := open(t, 500, 500, func() { Combobox(ui.NewSignal(""), many, ComboboxOptions{Label: "Font"}) })
	must(t, tt.Focus("Font"))
	keys(tt, slices.Repeat([]ui.Key{ui.KeyDown}, 17)...)
	tt.Frame()
	field, row := access(t, tt, "Font").Bounds, access(t, tt, "Font 16").Bounds
	if row.H < 20 || row.Y < field.Y+field.H || row.Y+row.H > field.Y+field.H+260 {
		t.Errorf("the highlighted row is at %v, the field at %v", row, field)
	}
}

func TestComboboxCustomValue(t *testing.T) {
	r := comboboxTester(t, "Didot", ComboboxOptions{AllowCustom: true})
	must(t, r.tt.Focus("Font"))
	r.retype("bo")
	r.want(t, "typed", "Didot", "bo", 0, "Use “bo”", "Bodoni")
	must(t, r.tt.Click("Show options"))
	r.want(t, "the arrow commits and shows all", "bo", "bo", 1, comboboxTestFonts...)
	r.retype(" Caslon ")
	keys(r.tt, ui.KeyEnter)
	r.want(t, "Enter", "Caslon", "Caslon", 2)
	r.tt.Type(" Pro")
	must(t, r.tt.Click("Other"))
	r.want(t, "blur", "Caslon Pro", "Caslon Pro", 3)
	must(t, r.tt.Focus("Font"))
	r.retype("BODONI")
	r.want(t, "an option in other letters", "Caslon Pro", "BODONI", 3, "Bodoni")
	keys(r.tt, ui.KeyEscape, ui.KeyEnter)
	r.want(t, "Enter with the popup closed", "BODONI", "BODONI", 4)
}

// TestComboboxTurnsOff types and turns the field off: that commits nothing.
func TestComboboxTurnsOff(t *testing.T) {
	r := comboboxTester(t, "Didot", ComboboxOptions{AllowCustom: true})
	must(t, r.tt.Focus("Font"))
	r.tt.Type("x")
	r.off.Set(true)
	r.want(t, "turned off", "Didot", "Didot", 0)
	_ = r.tt.Click("Font")
	r.tt.Type("x")
	r.want(t, "while off", "Didot", "Didot", 0)
}

func TestComboboxAsyncResults(t *testing.T) {
	value, query, loading, queries := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(true), 0
	remote := func() []string {
		var out []string
		for _, f := range comboboxTestFonts {
			if q := query.Get(); !loading.Get() && q != "" && strings.Contains(strings.ToLower(f), q) {
				out = append(out, f+" (remote)")
			}
		}
		return out
	}
	tt := open(t, 400, 400, func() {
		Combobox(value, remote, ComboboxOptions{ExternalFilter: true, Loading: loading.Get, OnQuery: func(q string) {
			query.Set(q)
			queries++
		}})
	})
	keys(tt, ui.KeyTab)
	tt.Type("di")
	if queries != 1 || query.Peek() != "di" {
		t.Fatalf("%d queries, the last %q", queries, query.Peek())
	}
	if !tt.HasText("Loading…") {
		t.Fatalf("loading state missing: %q", tt.Texts())
	}
	// The spinner's name comes first.
	if a := tt.Announcements(); !slices.Equal(a, []string{"Loading Loading…"}) {
		t.Errorf("announced %q", a)
	}
	loading.Set(false)
	tt.Frame()
	if tt.HasText("Loading…") {
		t.Fatal("loading state stays")
	}
	keys(tt, ui.KeyEnter)
	if value.Peek() != "Didot (remote)" {
		t.Fatalf("value %q", value.Peek())
	}
}

// TestComboboxEnterTakesFirst loses the highlighted row to new results, which leaves none highlighted.
func TestComboboxEnterTakesFirst(t *testing.T) {
	value, options := ui.NewSignal(""), ui.NewSignalFunc([]string{"Arno", "Bembo"}, nil)
	tt := open(t, 400, 400, func() { Combobox(value, options, ComboboxOptions{ExternalFilter: true, Label: "Font"}) })
	must(t, tt.Focus("Font"))
	tt.Type("x")
	keys(tt, ui.KeyDown)
	options.Set([]string{"Caslon", "Didot"})
	tt.Frame()
	keys(tt, ui.KeyEnter)
	if got := access(t, tt, "Font").Value; value.Peek() != "Caslon" || got != "Caslon" || tt.HasText("Didot") {
		t.Fatalf("value %q field %q shows %q", value.Peek(), got, tt.Texts())
	}
	tt.Type("y")
	if got := access(t, tt, "Font").Value; got != "Caslony" {
		t.Errorf("typing after it gives %q", got)
	}
}

func TestComboboxPanics(t *testing.T) {
	v := ui.NewSignal("")
	panics(t, `mujica: Combobox "Font" requires non-nil value signal`, func() { Combobox(nil, comboboxTestFonts, ComboboxOptions{Label: "Font"}) })
	panics(t, "mujica: Combobox requires non-nil options", func() { Combobox(v, (func() []string)(nil), ComboboxOptions{}) })
	tt := open(t, 300, 200, func() { Combobox(v, []string{"Arno", "Arno"}, ComboboxOptions{}) })
	keys(tt, ui.KeyTab)
	panicsLater(t, tt, "mujica: Combobox duplicate key Arno (keys must be unique)", func() { keys(tt, ui.KeyDown) })
}

func TestComboboxSnapshot(t *testing.T) {
	snapshot(t, "combobox", 460, 110, func() {
		ui.Row().Style(s.Padding(20), s.Gap(16), s.Align(s.Start)).Children(func() {
			Combobox(ui.NewSignal(""), comboboxTestFonts, ComboboxOptions{Placeholder: "Typeface"})
			Combobox(ui.NewSignal("Didot"), comboboxTestFonts, ComboboxOptions{Loading: fixed(true)})
		})
	})
}

func TestComboboxOptionsEditedInPlace(t *testing.T) {
	options := ui.NewSignalFunc([]string{"Garamond", "Georgia"}, nil)
	value := ui.NewSignal("")
	tt := open(t, 500, 400, func() { Combobox(value, options, ComboboxOptions{Label: "Font"}) })
	must(t, tt.Focus("Font"))
	keys(tt, ui.KeyDown)
	if !tt.HasText("Georgia") {
		t.Fatalf("the list is not open: %q", tt.Texts())
	}
	options.Peek()[1] = "Bembo"
	options.Notify()
	tt.Frame()
	if tt.HasText("Georgia") || !tt.HasText("Bembo") {
		t.Fatalf("the open list reads %q", tt.Texts())
	}
}
