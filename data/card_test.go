package data

import (
	"image/color"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func cardView(decorated bool) func() {
	return func() {
		ui.Column().Style(s.Padding(20), s.Align(s.Start)).Children(func() {
			Card(CardOptions{Title: "Archive", Decorated: decorated, Footer: func() {
				input.Button("Open", func() {}, input.ButtonOptions{})
			}}, func() {
				ui.Text("Letters of the court")
			}).Style(s.Width(260))
		})
	}
}

func TestCardSlots(t *testing.T) {
	tt := showLight(t, 400, 300, cardView(false))
	for _, text := range []string{"Archive", "Letters of the court", "Open"} {
		if !tt.HasText(text) {
			t.Fatalf("missing %q in %q", text, tt.Texts())
		}
	}
	title, _ := tt.Find("Archive")
	body, _ := tt.Find("Letters of the court")
	foot, _ := tt.Find("Open")
	if !(title.Y < body.Y && body.Y < foot.Y) {
		t.Fatalf("slot order: title %v body %v footer %v", title.Y, body.Y, foot.Y)
	}
}

func TestCardNoTitleNoFooter(t *testing.T) {
	tt := show(t, 300, 200, func() { Card(CardOptions{}, func() { ui.Text("Only body") }) })
	if got := tt.Texts(); len(got) != 1 || got[0] != "Only body" {
		t.Fatalf("texts %q", got)
	}
}

func TestCardDecorationColor(t *testing.T) {
	for _, dec := range []bool{false, true} {
		var card ui.Element
		tt := showLight(t, 300, 200, func() {
			ui.Column().Style(s.Padding(20), s.Align(s.Start)).Children(func() {
				card = Card(CardOptions{Title: "T", Decorated: dec}, func() {}).Style(s.Width(200))
			})
		})
		tt.Frame()
		img, bounds := tt.Image(), card.Bounds()
		// The inner corner diamond sits at the inset corner.
		px := img.At(int(bounds.X+cardInset), int(bounds.Y+cardInset))
		want := toRGBA(theme.Light().Ornament)
		if got := color.RGBAModel.Convert(px).(color.RGBA); (got == want) != dec {
			t.Fatalf("decorated=%v: corner pixel %v, ornament %v", dec, got, want)
		}
	}
}

func toRGBA(c s.Color) color.RGBA { return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A} }

func TestCardSnapshot(t *testing.T) {
	snapshot(t, "card", 640, 240, func() {
		ui.Row().Style(s.Padding(20), s.Gap(20), s.Align(s.Start)).Children(func() {
			Card(CardOptions{Title: "Archive", Footer: func() {
				input.Button("Open", func() {}, input.ButtonOptions{Variant: always(input.Secondary)})
			}}, func() { ui.Text("Letters of the court, sealed in wine-red wax.") }).Style(s.Width(280))
			Card(CardOptions{Title: "Chapel", Decorated: true, Footer: func() {
				input.Button("Enter", func() {}, input.ButtonOptions{})
			}}, func() { ui.Text("Vespers at seven; candles by the north door.") }).Style(s.Width(280))
		})
	})
	for _, d := range []theme.Density{theme.Compact, theme.Comfortable} {
		snaptest.Run(t, "card-"+strings.ToLower(d.String()), 640, 260, func() {
			core.Use(func() core.Settings { return core.Settings{Density: d} }, cardView(true))
		}, nil)
	}
}
