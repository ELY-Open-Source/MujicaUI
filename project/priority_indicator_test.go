package project

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func TestPriorityIndicatorNamesAndShapes(t *testing.T) {
	tt := ui.NewTester(func() {
		core.Use(func() core.Settings { return core.Settings{Mode: core.Light, Locale: core.ZhCN} }, func() {
			ui.Column().Children(func() {
				for p := PriorityNone; p <= PriorityUrgent; p++ {
					PriorityIndicator(func() Priority { return p }, PriorityIndicatorOptions{})
				}
				PriorityIndicator(func() Priority { return PriorityHigh }, PriorityIndicatorOptions{IconOnly: true})
			})
		})
	}, 200, 200)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	for _, s := range []string{"无优先级", "低", "中", "高", "紧急"} {
		if !tt.HasText(s) {
			t.Fatalf("missing %q: %v", s, tt.Texts())
		}
	}
}

func TestPriorityIndicatorBarsShowLevel(t *testing.T) {
	tt := ui.NewTester(func() {
		core.Use(func() core.Settings { return core.Settings{Mode: core.Light} }, func() {
			ui.Column().Children(func() {
				for p := PriorityLow; p <= PriorityHigh; p++ {
					ui.Box().Style(s.Height(20)).Children(func() { PriorityIndicator(func() Priority { return p }, PriorityIndicatorOptions{IconOnly: true}) })
				}
			})
		})
	}, 100, 100)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	if !tt.HasText("Medium") {
		t.Fatal("icon-only indicator lost its name")
	}
	img := tt.Image()
	k := theme.Light()
	for i, want := range []struct {
		n   int
		col s.Color
	}{{1, k.TextMuted}, {2, k.TextMuted}, {3, k.Warning}} {
		runs, on := 0, false
		for x := 0; x < 16; x++ {
			hit := datetimeNear(img.RGBAAt(x, i*20+13), want.col)
			if hit && !on {
				runs++
			}
			on = hit
		}
		if runs != want.n {
			t.Errorf("priority %d: %d filled bars, want %d", i+1, runs, want.n)
		}
	}
}

func TestPriorityIndicatorInvalid(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	ui.NewTester(func() {
		core.Use(nil, func() { PriorityIndicator(func() Priority { return 9 }, PriorityIndicatorOptions{}) })
	}, 10, 10)
}

func TestPriorityIndicatorSnapshot(t *testing.T) {
	snapshot(t, "priority_indicator", 520, 60, func() {
		ui.Row().Style(s.Padding(16), s.Gap(16)).Children(func() {
			for p := PriorityNone; p <= PriorityUrgent; p++ {
				PriorityIndicator(func() Priority { return p }, PriorityIndicatorOptions{})
			}
		})
	})
}
