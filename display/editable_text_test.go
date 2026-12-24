package display

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func TestEditableTextBlurConfirms(t *testing.T) {
	name, changed := ui.NewSignal("a"), 0
	tt := open(t, 300, 120, func() {
		ui.Column().Children(func() {
			EditableText(name, EditableTextOptions{}).OnChange(func() { changed++ })
			input.Button("Other", func() {}, input.ButtonOptions{})
		})
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Type("b")
	if name.Peek() != "a" {
		t.Fatalf("typing alone changed the value: %q", name.Peek())
	}
	must(t, tt.Click("Other"))
	if name.Peek() != "ab" || changed != 1 {
		t.Fatalf("name %q, changed %d", name.Peek(), changed)
	}
	if !tt.Focused("Other") {
		t.Fatal("leaving the input did not leave the focus where it went")
	}
}

func TestEditableTextConfirm(t *testing.T) {
	name, heard := ui.NewSignal("report.pdf"), []string{}
	tt := open(t, 300, 120, func() {
		EditableText(name, EditableTextOptions{Label: "File name"}).OnChange(func() { heard = append(heard, name.Peek()) })
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if _, ok := tt.AccessByRole(ui.RoleTextField, "File name"); !ok || !tt.Focused("File name") {
		t.Fatal("editing input not named File name")
	}
	tt.Command("selectAll")
	tt.Type("summary.pdf")
	tt.Key(0, ui.KeyEnter)
	if name.Peek() != "summary.pdf" || len(heard) != 1 || heard[0] != "summary.pdf" {
		t.Fatalf("name %q, OnChange heard %q", name.Peek(), heard)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTextField, "File name"); ok || !tt.Focused("File name") {
		t.Fatal("focus not back on the text after confirm")
	}
}

func TestEditableTextCancel(t *testing.T) {
	name, changed, canceled := ui.NewSignal("report.pdf"), 0, 0
	tt := open(t, 300, 120, func() {
		EditableText(name, EditableTextOptions{OnCancel: func() { canceled++ }}).OnChange(func() { changed++ })
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Type("draft")
	tt.Key(0, ui.KeyEscape)
	if name.Peek() != "report.pdf" || changed != 0 || canceled != 1 {
		t.Fatalf("name %q, changed %d, canceled %d", name.Peek(), changed, canceled)
	}
	if !tt.HasExactText("report.pdf") {
		t.Fatal("text not shown after cancel")
	}
}

func TestEditableTextDoubleClickEdits(t *testing.T) {
	name := ui.NewSignal("report.pdf")
	tt := open(t, 300, 120, func() { EditableText(name, EditableTextOptions{Label: "File name"}) })
	r, ok := tt.Find("report.pdf")
	if !ok {
		t.Fatal("text missing")
	}
	at := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	tt.ClickAt(at)
	if _, ok := tt.AccessByRole(ui.RoleTextField, "File name"); ok {
		t.Fatal("one click edits")
	}
	tt.ClickCount(at, 2)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTextField, "File name"); !ok || !tt.Focused("File name") {
		t.Fatal("a double click does not edit")
	}
}

func TestEditableTextFollowsValue(t *testing.T) {
	name, changed := ui.NewSignal("report.pdf"), 0
	tt := open(t, 300, 120, func() { EditableText(name, EditableTextOptions{}).OnChange(func() { changed++ }) })
	name.Set("summary.pdf")
	tt.Frame()
	if !tt.HasExactText("summary.pdf") || changed != 0 {
		t.Fatalf("texts %v, OnChange ran %d times for the app's own Set", tt.Texts(), changed)
	}
}

func TestEditableTextUnchangedIsSilent(t *testing.T) {
	name, changed := ui.NewSignal("report.pdf"), 0
	tt := open(t, 300, 120, func() { EditableText(name, EditableTextOptions{}).OnChange(func() { changed++ }) })
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyEnter)
	if changed != 0 {
		t.Fatalf("confirming the same text ran OnChange %d times", changed)
	}
}

func TestEditableTextSavingBlocksAndErrorShows(t *testing.T) {
	name := ui.NewSignal("notes")
	tt := open(t, 300, 120, func() { EditableText(name, EditableTextOptions{Saving: fixed(true), Error: fixed("disk full")}) })
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Type("x")
	tt.Key(0, ui.KeyEnter)
	if name.Peek() != "notes" {
		t.Fatalf("edited while saving: %q", name.Peek())
	}
	if !tt.HasText("disk full") {
		t.Fatal("save error not shown")
	}
	if _, ok := tt.Find("Saving"); !ok {
		t.Fatal("saving spinner not labeled")
	}
}

func TestEditableTextSavingEndsEditing(t *testing.T) {
	name, saving, changed := ui.NewSignal("notes"), ui.NewSignal(false), 0
	tt := open(t, 300, 120, func() {
		EditableText(name, EditableTextOptions{Label: "File name", Saving: saving.Get}).OnChange(func() { changed++ })
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Type("x")
	saving.Set(true)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTextField, "File name"); ok || name.Peek() != "notes" || changed != 0 {
		t.Fatalf("a save leaves the edit open or takes it: %q, changed %d", name.Peek(), changed)
	}
	saving.Set(false)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTextField, "File name"); ok {
		t.Fatal("the edit a save ended opens again after it")
	}
}

func TestEditableTextEnterWhileSavingStartsNothing(t *testing.T) {
	saving := ui.NewSignal(true)
	tt := open(t, 300, 120, func() {
		EditableText(ui.NewSignal("notes"), EditableTextOptions{Label: "File name", Saving: saving.Get})
	})
	busy := func() bool { return slices.ContainsFunc(tt.AccessAll(), func(a ui.AccessInfo) bool { return a.Busy }) }
	if !busy() {
		t.Fatal("not read as busy while saving")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("File name") {
		t.Fatal("the text takes no focus while saving")
	}
	tt.Key(0, ui.KeyEnter)
	saving.Set(false)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTextField, "File name"); ok || busy() {
		t.Fatalf("after the save: field open %v, busy %v", ok, busy())
	}
}

func TestEditableTextErrorFollows(t *testing.T) {
	failure := ui.NewSignal("")
	tt := open(t, 300, 120, func() {
		EditableText(ui.NewSignal("notes"), EditableTextOptions{Label: "File name", Error: failure.Get})
	})
	for _, want := range []string{"disk full", "no network"} {
		failure.Set(want)
		tt.Frame()
		if info, _ := tt.AccessNamed("File name"); !tt.HasExactText(want) || !info.Invalid {
			t.Fatalf("error %q: texts %v, invalid %v", want, tt.Texts(), info.Invalid)
		}
	}
	failure.Set("")
	tt.Frame()
	if info, _ := tt.AccessNamed("File name"); tt.HasText("no network") || info.Invalid {
		t.Fatalf("the error stays: %v, invalid %v", tt.Texts(), info.Invalid)
	}
}

// TestEditableTextOffKeepsEdit holds that turning off, unlike leaving, confirms nothing.
func TestEditableTextOffKeepsEdit(t *testing.T) {
	for _, how := range []string{"root", "ancestor"} {
		name, off, changed := ui.NewSignal("a"), ui.NewSignal(false), 0
		tt := open(t, 300, 120, func() {
			box := ui.Column()
			box.Children(func() {
				root := EditableText(name, EditableTextOptions{Label: "File name"}).OnChange(func() { changed++ })
				if how == "root" {
					root.Disabled(off)
				} else {
					box.Disabled(off)
				}
			})
		})
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyEnter)
		tt.Type("b")
		off.Set(true)
		tt.Frame()
		field, ok := tt.AccessByRole(ui.RoleTextField, "File name")
		if !ok || field.Value != "ab" || !field.Disabled || name.Peek() != "a" || changed != 0 {
			t.Fatalf("%s off: field %v %q disabled %v, value %q, OnChange %d", how, ok, field.Value, field.Disabled, name.Peek(), changed)
		}
		off.Set(false)
		tt.Frame()
		tt.ClickAt(ui.Point{X: field.Bounds.X + field.Bounds.W/2, Y: field.Bounds.Y + field.Bounds.H/2})
		tt.Type("c")
		tt.Key(0, ui.KeyEnter)
		if name.Peek() != "abc" || changed != 1 {
			t.Fatalf("%s on again: value %q, OnChange %d", how, name.Peek(), changed)
		}
	}
}

// TestEditableTextFieldWidth holds the widths v0.8.3 gave the field, whatever its text.
func TestEditableTextFieldWidth(t *testing.T) {
	for parent, want := range map[float32]float32{60: 84, 150: 150, 300: 210, 600: 210} {
		for _, text := range []string{"a", "a very long file name that is much wider than the field itself.pdf"} {
			tt := open(t, 800, 120, func() {
				ui.Column().Style(s.Width(parent), s.Align(s.Start)).Children(func() {
					EditableText(ui.NewSignal(text), EditableTextOptions{Label: "File name"})
				})
			})
			if rest, ok := tt.AccessNamed("File name"); !ok || rest.UnclippedBounds.W > parent {
				t.Errorf("in %v with %d letters: resting text %v (found %v)", parent, len(text), rest.UnclippedBounds, ok)
			}
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyEnter)
			info, ok := tt.AccessByRole(ui.RoleTextField, "File name")
			if !ok || info.UnclippedBounds.W != want {
				t.Errorf("in %v with %d letters: field %v (found %v), want width %v", parent, len(text), info.UnclippedBounds, ok, want)
			}
		}
	}
}

func TestEditableTextNilValuePanics(t *testing.T) {
	panics(t, "mujica: EditableText requires non-nil value signal", func() { EditableText(nil, EditableTextOptions{}) })
}

func TestEditableTextInputFocusRing(t *testing.T) {
	name := ui.NewSignal("report.pdf")
	tt := snaptest.Open(t, 300, 160, core.Settings{Mode: core.Light}, ui.TesterOptions{ReduceMotion: true}, func() {
		ui.Column().Style(s.Padding(20), s.Gap(20), s.Align(s.Start)).Children(func() {
			EditableText(name, EditableTextOptions{Label: "File name"})
			input.Button("Other", func() {}, input.ButtonOptions{})
		})
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	info, ok := tt.AccessByRole(ui.RoleTextField, "File name")
	if !ok || !tt.Focused("File name") {
		t.Fatal("editing input not found or not focused")
	}
	// The ring's middle: focus gap plus half its width outside the box.
	r := info.Bounds
	x, y := int(r.X-theme.FocusGap-theme.FocusWidth/2), int(r.Y+r.H/2)
	focused := tt.Image().RGBAAt(x, y)
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyTab)
	if tt.Focused("File name") {
		t.Fatal("focus did not leave")
	}
	plain := tt.Image().RGBAAt(x, y)
	want := theme.Light().Focus
	if d := int(focused.R) - int(want.R); d < -24 || d > 24 || focused == plain {
		t.Fatalf("ring pixel %v focused, %v unfocused, want near %v", focused, plain, want)
	}
}
