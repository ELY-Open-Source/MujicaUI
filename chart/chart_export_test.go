package chart

import (
	"bytes"
	"image/color"
	"image/png"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func TestChartExportPNGInTheme(t *testing.T) {
	for _, mode := range []core.Mode{core.Light, core.Dark} {
		var out []byte
		ui.NewTester(func() {
			core.Use(func() core.Settings { return core.Settings{Mode: mode} }, func() {
				b, err := ChartExport(func() {
					BarChart(barCats, barSeries(), BarChartOptions{Frame: ChartFrame{Label: "Tithes", Height: 160}})
				}, ChartExportOptions{Width: 300, Height: 220, Scale: 1.5})
				if err != nil {
					t.Fatal(err)
				}
				out = b
			})
		}, 100, 100)
		img, err := png.Decode(bytes.NewReader(out))
		if err != nil {
			t.Fatal(err)
		}
		if b := img.Bounds(); b.Dx() != 450 || b.Dy() != 330 {
			t.Fatalf("%v: size %v", mode, b)
		}
		k := theme.Light()
		if mode == core.Dark {
			k = theme.Dark()
		}
		if got := color.RGBAModel.Convert(img.At(3, 3)).(color.RGBA); got != toRGBA(k.Surface) {
			t.Fatalf("%v: corner %v, want the theme's Surface", mode, got)
		}
	}
}

func TestChartExportBad(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("no panic for a zero size")
		}
	}()
	ui.NewTester(used(func() { _, _ = ChartExport(func() {}, ChartExportOptions{}) }), 100, 100)
}

func TestChartExportSnapshot(t *testing.T) {
	snapshot(t, "chart_export", 340, 300, func() {
		// The export reads the window once, outside its handlers here.
		var err error
		b := ui.Untrack(func() (out []byte) {
			out, err = ChartExport(func() {
				PieChart(pieSlices, PieChartOptions{Frame: ChartFrame{Label: "Stores", Height: 150}, Donut: true, MinAngle: func() float64 { return 20 }})
			}, ChartExportOptions{Width: 300, Height: 260, Scale: 1})
			return out
		})
		if err != nil {
			t.Fatal(err)
		}
		bmp, err := ui.DecodeBitmap(b)
		if err != nil {
			t.Fatal(err)
		}
		ui.Column().Style(s.Padding(20)).Children(func() { ui.Image(bmp).Style(s.Size(300, 260)) })
	})
}

func TestChartExportPreservesPreferences(t *testing.T) {
	var got ui.Preferences
	export := false
	var button ui.Element
	tt := ui.NewTester(func() {
		core.Use(func() core.Settings { return core.Settings{Mode: core.Dark, Locale: core.ZhCN} }, func() {
			button = ui.ButtonBase().Label("export").Style(s.Size(40, 20)).OnClick(func() {
				_, err := ChartExport(func() { got = ui.Current().Preferences(); ui.Text("Scale") }, ChartExportOptions{Width: 100, Height: 80, Scale: 1})
				if err != nil {
					t.Fatal(err)
				}
				export = true
			})
		})
	}, 100, 80)
	tt.SetPreferences(ui.Preferences{TextScale: 2, ReduceMotion: true, HighContrast: true})
	b := button.Bounds()
	tt.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	if !export || got.TextScale != 2 || !got.ReduceMotion || !got.HighContrast {
		t.Fatalf("export preferences %+v", got)
	}
}
