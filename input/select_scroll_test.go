package input

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

// selectShowOff opens 40 disabled options by the keyboard.
func selectShowOff(t *testing.T, value *ui.Signal[int], opts SelectOptions) (tt *ui.Tester, options *ui.Signal[[]SelectOption[int]], scrolled func() float32) {
	t.Helper()
	off := selectMany(40)
	for i := range off {
		off[i].Disabled = true
	}
	options = ui.NewSignalFunc(off, nil)
	tt = snaptest.Open(t, 400, 400, core.Settings{}, ui.TesterOptions{}, func() { Select(value, options, opts) })
	keys(tt, ui.KeyTab, ui.KeyDown)
	top := func() float32 {
		t.Helper()
		first, ok := tt.AccessByRole(ui.RoleListItem, "Option 00")
		if !ok {
			t.Fatal("Option 00 has no node")
		}
		return first.UnclippedBounds.Y
	}
	start := top()
	return tt, options, func() float32 { t.Helper(); return start - top() }
}

func TestSelectKeysScrollWhenAllIsOff(t *testing.T) {
	v := ui.NewSignal(-1)
	tt, _, scrolled := selectShowOff(t, v, SelectOptions{Label: "Many"})
	// 40 rows of 36 in a view of 280.
	for i, step := range []struct {
		mods ui.Modifiers
		key  ui.Key
		want float32
	}{
		{0, ui.KeyUp, 0}, {0, ui.KeyDown, 40}, {0, ui.KeyDown, 80}, {0, ui.KeyUp, 40}, {0, ui.KeyPageDown, 280}, {0, ui.KeyPageUp, 40},
		{ui.Shift, ui.KeyEnd, 40}, {0, ui.KeyEnd, 1160}, {0, ui.KeyDown, 1160}, {0, ui.KeyPageUp, 920}, {0, ui.KeyHome, 0},
	} {
		if tt.Key(step.mods, step.key); scrolled() != step.want {
			t.Errorf("step %d, key %v: scrolled %v, want %v", i, step.key, scrolled(), step.want)
		}
		if list, ok := tt.AccessByRole(ui.RoleList, "Many"); !ok || !list.Focused {
			t.Errorf("step %d: the list is named %v, focused %v", i, ok, list.Focused)
		}
		for n, name := range map[int]string{1: "Option 00", 40: "Option 39"} {
			if row, ok := tt.AccessByRole(ui.RoleListItem, name); !ok || row.PosInSet != n || row.SetSize != 40 || !row.Disabled {
				t.Errorf("step %d: %s found %v, %+v", i, name, ok, row)
			}
		}
	}
	if keys(tt, ui.KeyEscape); tt.HasText("Option 00") || !tt.Focused("Many") || v.Peek() != -1 {
		t.Errorf("Escape: open %v, focus back %v, value %d", tt.HasText("Option 00"), tt.Focused("Many"), v.Peek())
	}
}

// TestSelectPagesAShortList has a window that leaves it little room.
func TestSelectPagesAShortList(t *testing.T) {
	off := selectMany(40)
	for i := range off {
		off[i].Disabled = true
	}
	for _, window := range []float32{90, 110, 150} {
		tt := snaptest.Open(t, 400, window, core.Settings{}, ui.TesterOptions{}, func() { Select(ui.NewSignal(-1), off, SelectOptions{Label: "Many"}) })
		keys(tt, ui.KeyTab, ui.KeyDown)
		list, _ := tt.AccessByRole(ui.RoleList, "Many")
		top := func() float32 {
			first, _ := tt.AccessByRole(ui.RoleListItem, "Option 00")
			return first.UnclippedBounds.Y
		}
		// The panel pads by 4 inside a border of 1.
		start, h := top(), list.Bounds.H-2*(4+1)
		if h <= 0 || h > 120 {
			t.Fatalf("window %v: the options have %v", window, h)
		}
		if keys(tt, ui.KeyPageDown); start-top() != max(h-40, h/2) {
			t.Errorf("window %v, options %v high: a page is %v, want %v", window, h, start-top(), max(h-40, h/2))
		}
		if keys(tt, ui.KeyPageUp); top() != start {
			t.Errorf("window %v: a page back ends at %v, want %v", window, top(), start)
		}
	}
}

func TestSelectKeysChooseOnceAnOptionTurnsOn(t *testing.T) {
	v := ui.NewSignal(-1)
	tt, options, scrolled := selectShowOff(t, v, SelectOptions{Label: "Many"})
	off := options.Peek()
	keys(tt, ui.KeyDown)
	on := slices.Clone(off)
	on[3].Disabled = false
	set := func(all []SelectOption[int]) {
		options.Set(all)
		tt.Frame()
		tt.Frame()
	}
	set(on)
	for _, k := range []ui.Key{ui.KeyDown, ui.KeyDown, ui.KeyPageDown, ui.KeyEnd} {
		if keys(tt, k); !tt.Focused("Option 03") || scrolled() != 40 {
			t.Errorf("one on, key %v: highlighted %v, scrolled %v, want 40", k, tt.Focused("Option 03"), scrolled())
		}
	}
	set(off)
	if keys(tt, ui.KeyEnd); tt.Focused("Option 03") || scrolled() != 1160 {
		t.Errorf("off again, End: highlighted %v, scrolled %v, want 1160", tt.Focused("Option 03"), scrolled())
	}
	set(on)
	if keys(tt, ui.KeyHome, ui.KeyEnter); v.Peek() != 3 {
		t.Errorf("on again, Home and Enter chose %d, want 3", v.Peek())
	}
}

// TestSelectNamesTheListItScrolls reads the list that holds the focus.
func TestSelectNamesTheListItScrolls(t *testing.T) {
	for name, opts := range map[string]SelectOptions{
		"Many": {Label: "Many", Placeholder: "Pick one"}, "Pick one": {Placeholder: "Pick one"}, "Select…": {},
	} {
		tt, _, _ := selectShowOff(t, ui.NewSignal(-1), opts)
		if list, ok := tt.AccessByRole(ui.RoleList, name); !ok || !list.Focused {
			t.Errorf("list %q: found %v, focused %v", name, ok, list.Focused)
		}
	}
}
