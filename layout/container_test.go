package layout

import (
	"image/color"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func TestContainerPaddingByDensity(t *testing.T) {
	for _, tc := range []struct {
		density theme.Density
		pad     Space
		want    float32
	}{{theme.Default, SpaceDefault, 16}, {theme.Compact, SpaceDefault, 12}, {theme.Comfortable, SpaceS, 10}, {theme.Default, SpaceNone, 0}} {
		var o, i ui.Element
		snaptest.Open(t, 400, 300, core.Settings{Density: tc.density}, ui.TesterOptions{}, func() {
			o = Container(ContainerOptions{Padding: tc.pad}, func() { i = block(10, 10) })
		})
		outer, inner := o.Bounds(), i.Bounds()
		if inner.X-outer.X != tc.want || inner.Y-outer.Y != tc.want {
			t.Errorf("%v %v: inset %v,%v, want %v", tc.density, tc.pad, inner.X-outer.X, inner.Y-outer.Y, tc.want)
		}
	}
}

func TestContainerMaxWidthCentered(t *testing.T) {
	var e ui.Element
	open(t, 600, 300, func() {
		ui.Column().Style(s.Width(600)).Children(func() {
			e = Container(ContainerOptions{MaxWidth: 300, Center: true}, func() { ui.Text("Body") })
		})
	})
	if r := e.Bounds(); r.X != 150 || r.W != 300 {
		t.Fatalf("container at x=%v w=%v, want 150 and 300", r.X, r.W)
	}
}

func TestContainerFill(t *testing.T) {
	var e ui.Element
	open(t, 400, 300, func() {
		ui.Row().Style(s.Size(320, 200)).Children(func() {
			e = Container(ContainerOptions{Fill: true}, func() { ui.Text("x") })
		})
	})
	if r := e.Bounds(); r.W != 320 || r.H != 200 {
		t.Fatalf("filled %vx%v, want 320x200", r.W, r.H)
	}
}

func TestContainerClip(t *testing.T) {
	bg := theme.Light().Background
	for _, clip := range []bool{false, true} {
		tt := open(t, 300, 300, func() {
			Container(ContainerOptions{Padding: SpaceNone, Clip: clip}, func() {
				ui.Box().Style(s.Size(200, 200), s.NoShrink(true), s.Background(s.RGB(255, 0, 0)))
			}).Style(s.Size(100, 100))
		})
		got := tt.Image().At(150, 150)
		if clipped := got == (color.RGBA{bg.R, bg.G, bg.B, 255}); clipped != clip {
			t.Errorf("Clip %v: pixel outside %v", clip, got)
		}
	}
}

func TestContainerRejects(t *testing.T) {
	refuses(t, "mujica: invalid Space value", func() { Container(ContainerOptions{Padding: Space(99)}, func() {}) })
	for _, bad := range []float32{-1, float32(math.NaN())} {
		refuses(t, "mujica: Container MaxWidth must not be negative", func() { Container(ContainerOptions{MaxWidth: bad}, func() {}) })
	}
	refuses(t, "mujica: Container needs children", func() { Container(ContainerOptions{}, nil) })
}

func TestContainerSnapshot(t *testing.T) {
	snapshot(t, "container", 420, 150, func() {
		k := core.Tokens()
		ui.Column().Style(s.Padding(16)).Children(func() {
			Container(ContainerOptions{MaxWidth: 280, Center: true}, func() {
				ui.Text("Of the Court").Style(s.Font(theme.SerifFont), s.FontSize(theme.H3Size))
				ui.Text("A centered container, 280 DIPs at most, padded by four units.").Style(s.TextColor(k.TextMuted))
			}).Style(s.Background(k.Surface), s.BorderWidth(1), s.BorderColor(k.Border), s.Radius(theme.CardRadius))
		})
	})
}
