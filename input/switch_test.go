package input

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func TestSwitchToggles(t *testing.T) {
	on, changes := ui.NewSignal(false), 0
	tt := open(t, 300, 120, func() { Switch(on, "Wi-Fi", SwitchOptions{}).OnChange(func() { changes++ }) })
	must(t, tt.Click("Wi-Fi"))
	if !on.Peek() || changes != 1 {
		t.Fatalf("on=%v changes=%d after click", on.Peek(), changes)
	}
	tt.Key(0, ui.KeySpace)
	if on.Peek() || changes != 2 {
		t.Fatalf("on=%v changes=%d after Space", on.Peek(), changes)
	}
	tt.Key(0, ui.KeyEnter)
	if !on.Peek() || changes != 3 {
		t.Fatalf("on=%v changes=%d after Enter", on.Peek(), changes)
	}
}

func TestSwitchKeyboardFocus(t *testing.T) {
	on := ui.NewSignal(false)
	tt := open(t, 300, 120, func() {
		ui.Column().Style(s.Padding(10)).Children(func() { Switch(on, "Sync", SwitchOptions{Description: "Every hour"}) })
	})
	before := picture(t, tt)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Sync") || bytes.Equal(before, picture(t, tt)) {
		t.Fatal("Tab did not focus the switch, or the focus does not show")
	}
	if got := access(t, tt, "Sync"); got.Role != ui.RoleSwitch || got.Checked || got.Description != "Every hour" {
		t.Fatalf("role %v, checked %v, description %q", got.Role, got.Checked, got.Description)
	}
	tt.Key(0, ui.KeySpace)
	if !on.Peek() || !access(t, tt, "Sync").Checked {
		t.Fatal("Space did not turn it on")
	}
}

func TestSwitchFollowsTheCaller(t *testing.T) {
	on, label, changes := ui.NewSignal(false), ui.NewSignal("Sync"), 0
	tt := open(t, 300, 120, func() { Switch(on, label, SwitchOptions{}).OnChange(func() { changes++ }) })
	off := picture(t, tt)
	on.Set(true)
	tt.Frame()
	if !access(t, tt, "Sync").Checked || bytes.Equal(off, picture(t, tt)) {
		t.Fatal("the switch does not follow its signal")
	}
	on.Set(false)
	tt.Frame()
	if !bytes.Equal(off, picture(t, tt)) || changes != 0 {
		t.Fatalf("off again looks otherwise, or %d changes", changes)
	}
	label.Set("Backup")
	if tt.Frame(); !tt.HasText("Backup") || tt.HasText("Sync") {
		t.Fatalf("the label stays: %q", tt.Texts())
	}
}

func TestSwitchBlockedStates(t *testing.T) {
	for _, name := range []string{"disabled", "loading"} {
		t.Run(name, func(t *testing.T) {
			on, changes, blocked := ui.NewSignal(true), 0, ui.NewSignal(true)
			tt := open(t, 300, 120, func() {
				o := SwitchOptions{}
				if name == "loading" {
					o.Loading = blocked.Get
				}
				sw := Switch(on, "Backup", o).OnChange(func() { changes++ })
				if name == "disabled" {
					sw.Disabled(blocked)
				}
			})
			_ = tt.Click("Backup")
			keys(tt, ui.KeyTab, ui.KeySpace, ui.KeyEnter)
			if !on.Peek() || changes != 0 {
				t.Fatalf("value %v after %d changes", on.Peek(), changes)
			}
			if !tt.HasText("Backup") {
				t.Fatal("label lost")
			}
			blocked.Set(false)
			tt.Frame()
			must(t, tt.Click("Backup"))
			if on.Peek() || changes != 1 {
				t.Fatalf("free again: value %v after %d changes", on.Peek(), changes)
			}
		})
	}
}

// TestSwitchLoadingKeepsTheFocus starts to load in OnChange, as a caller that saves does.
func TestSwitchLoadingKeepsTheFocus(t *testing.T) {
	on, saving := ui.NewSignal(false), ui.NewSignal(false)
	tt := open(t, 300, 120, func() { Switch(on, "Backup", SwitchOptions{Loading: saving.Get}).OnChange(func() { saving.Set(true) }) })
	keys(tt, ui.KeyTab, ui.KeySpace, ui.KeySpace)
	sw, ok := tt.AccessByRole(ui.RoleSwitch, "")
	if !on.Peek() || !ok || !sw.Busy || !sw.Focused {
		t.Fatalf("on %v, found %v, busy %v, focused %v", on.Peek(), ok, sw.Busy, sw.Focused)
	}
	saving.Set(false)
	tt.Frame()
	if tt.Key(0, ui.KeySpace); on.Peek() {
		t.Fatal("the switch lost its keys after loading")
	}
}

func TestSwitchChecks(t *testing.T) {
	panics(t, `mujica: Switch "Sync" requires non-nil value signal`, func() { Switch(nil, "Sync", SwitchOptions{}) })
	panics(t, "mujica: Switch requires non-nil label", func() { Switch(ui.NewSignal(false), (func() string)(nil), SwitchOptions{}) })
}

func TestSwitchSnapshot(t *testing.T) {
	snapshot(t, "switch", 480, 120, func() {
		on, off := ui.NewSignal(true), ui.NewSignal(false)
		ui.Column().Style(s.Padding(20), s.Gap(12)).Children(func() {
			ui.Row().Style(s.Gap(24)).Children(func() {
				Switch(on, "On", SwitchOptions{})
				Switch(off, "Off", SwitchOptions{})
				Switch(on, "Saving", SwitchOptions{Loading: fixed(true)})
			})
			ui.Row().Style(s.Gap(24)).Children(func() {
				Switch(on, "Disabled on", SwitchOptions{}).Disabled(true)
				Switch(off, "Disabled off", SwitchOptions{}).Disabled(true)
			})
		})
	})
}

// switchGaps measures the edge-to-thumb gaps of a switch's track.
func switchGaps(t *testing.T, on bool) (left, right, top, bottom int) {
	t.Helper()
	tt := snaptest.Open(t, 300, 120, core.Settings{}, ui.TesterOptions{ReduceMotion: true}, func() {
		ui.Column().Style(s.Padding(10)).Children(func() { Switch(ui.NewSignal(on), "Wi-Fi", SwitchOptions{}) })
	})
	tt.Advance(settle)
	b := access(t, tt, "Wi-Fi").Bounds
	x0, y0 := int(b.X), int(b.Y+(b.H-switchH)/2)
	k := theme.Light()
	thumb, bg, from := k.ControlBorder, k.Surface, x0+1
	if on {
		thumb, bg, from = k.OnAccent, k.Accent, x0+12 // past the "on" bar
	}
	img := tt.Image()
	near := func(x, y int, c s.Color) int {
		p := img.RGBAAt(x, y)
		return abs(int(p.R)-int(c.R)) + abs(int(p.G)-int(c.G)) + abs(int(p.B)-int(c.B))
	}
	isThumb := func(x, y int) bool { return near(x, y, thumb) < near(x, y, bg) }
	row, minX, maxX := y0+int(switchH)/2, -1, -1
	for x := from; x < x0+int(switchW)-1; x++ {
		if isThumb(x, row) {
			if minX < 0 {
				minX = x
			}
			maxX = x
		}
	}
	if minX < 0 {
		t.Fatalf("on %v: no thumb in the track", on)
	}
	col, minY, maxY := (minX+maxX)/2, -1, -1
	for y := y0 + 1; y < y0+int(switchH)-1; y++ {
		if isThumb(col, y) {
			if minY < 0 {
				minY = y
			}
			maxY = y
		}
	}
	return minX - x0, x0 + int(switchW) - 1 - maxX, minY - y0, y0 + int(switchH) - 1 - maxY
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func TestSwitchThumbCenteredInsideBorder(t *testing.T) {
	for _, on := range []bool{false, true} {
		l, r, top, bottom := switchGaps(t, on)
		side := l
		if on {
			side = r
		}
		if top != bottom || side != top {
			t.Errorf("on %v: gaps left %d right %d top %d bottom %d", on, l, r, top, bottom)
		}
	}
}

// TestSwitchHover wants the hover look on both states, and none while loading.
func TestSwitchHover(t *testing.T) {
	on, loading := ui.NewSignal(false), ui.NewSignal(false)
	tt := snaptest.Open(t, 300, 120, core.Settings{}, ui.TesterOptions{ReduceMotion: true}, func() {
		ui.Column().Style(s.Padding(10)).Children(func() { Switch(on, "Wi-Fi", SwitchOptions{Loading: loading.Get}) })
	})
	k := theme.Light()
	b := access(t, tt, "Wi-Fi").Bounds
	want := func(when string, c s.Color) {
		t.Helper()
		tt.Advance(settle)
		// Between the "on" bar and either place of the thumb.
		if p := tt.Image().RGBAAt(int(b.X+18), int(b.Y+b.H/2+5)); p.R != c.R || p.G != c.G || p.B != c.B {
			t.Errorf("%s: track %v, want %v", when, p, c)
		}
	}
	want("off", k.Surface)
	must(t, tt.Hover("Wi-Fi"))
	want("off, hovered", k.SurfaceHover)
	on.Set(true)
	want("on, hovered", k.AccentHover)
	loading.Set(true)
	hovered := picture(t, tt)
	tt.MoveTo(ui.Point{X: 290, Y: 110})
	if !bytes.Equal(hovered, picture(t, tt)) {
		t.Error("the pointer shows on a switch that loads")
	}
	loading.Set(false)
	want("on", k.Accent)
}
