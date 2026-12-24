package core

import (
	"bytes"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func TestIconAction(t *testing.T) {
	playing, off, clicks := ui.NewSignal(false), ui.NewSignal(false), 0
	var b ui.Element
	tt := open(t, 100, 100, func() {
		Use(nil, func() {
			b = IconAction(func() *ui.SVG {
				if playing.Get() {
					return MediaPause
				}
				return MediaPlay
			}, func() string {
				if playing.Get() {
					return "Pause"
				}
				return "Play"
			}, func() { clicks++; playing.Set(!playing.Peek()) })
			b.Disabled(off).Style(s.Position(s.Absolute), s.Left(20), s.Top(20))
		})
	})
	if r := b.LayoutBounds(); r.W != theme.MinHitSize || r.H != theme.MinHitSize {
		t.Fatalf("bounds %v", r)
	}
	k := theme.Light()
	face := func(state string, want s.Color) {
		t.Helper()
		if got := tt.Image().RGBAAt(24, 34); got != rgba(want) {
			t.Errorf("%s: face %v, want %v", state, got, rgba(want))
		}
	}
	idle := snaptest.Encode(t, tt.Image())
	face("idle", k.Background)
	at := ui.Point{X: 34, Y: 34}
	tt.MoveTo(at)
	face("hovered", k.SurfaceHover)
	tt.Press(at, 0)
	face("pressed", k.Selection)
	tt.Release(at)
	if _, ok := tt.Find("Pause"); !ok || clicks != 1 {
		t.Fatalf("after a click: %d clicks, texts %q", clicks, tt.Texts())
	}
	tt.MoveTo(ui.Point{X: 90, Y: 90})
	if bytes.Equal(idle, snaptest.Encode(t, tt.Image())) {
		t.Error("the icon did not follow")
	}
	if tt.Key(0, ui.KeyTab); !tt.Focused("Pause") {
		t.Error("Tab does not reach it")
	}
	if tt.Key(0, ui.KeyEnter); clicks != 2 {
		t.Errorf("Enter made %d clicks, want 2", clicks)
	}
	off.Set(true)
	tt.Frame()
	if tt.ClickAt(at); clicks != 2 {
		t.Error("a disabled one was clicked")
	}
	panics(t, "mujica: IconAction Close requires non-nil onClick", func() {
		ui.NewTester(func() { IconAction(icons.Must("x"), "Close", nil) }, 100, 100)
	})
}

func TestSpinner(t *testing.T) {
	text := ui.NewSignal("Fetching mail")
	tt := open(t, 400, 300, func() {
		Use(func() Settings { return Settings{Locale: ZhCN} }, func() {
			Spinner(SpinnerOptions{})
			Spinner(SpinnerOptions{Size: 32, Label: text.Get, ShowLabel: true})
		})
	})
	if r, ok := tt.Find("加载中"); !ok || r.W != 16 || r.H != 16 {
		t.Fatalf("default mark %v %v", r, ok)
	}
	if r, ok := tt.Find("Fetching mail"); !ok || r.W != 32 {
		t.Fatalf("sized mark %v %v", r, ok)
	}
	count := func(want string) (n int) {
		for _, got := range tt.Texts() {
			if got == want {
				n++
			}
		}
		return n
	}
	if count("加载中") != 1 || count("Fetching mail") != 2 {
		t.Fatalf("want the default label unread on screen and the other as name and text: %q", tt.Texts())
	}
	text.Set("Reading mail")
	if tt.Frame(); count("Reading mail") != 2 {
		t.Fatalf("the label did not follow: %q", tt.Texts())
	}
	text.Set("")
	if tt.Frame(); count("加载中") != 3 {
		t.Fatalf("an empty label is not the default: %q", tt.Texts())
	}
	for size, shown := range map[float32]string{-4: "-4", float32(math.NaN()): "NaN", float32(math.Inf(1)): "+Inf"} {
		for label, name := range map[string]string{"Fetching mail": "Fetching mail", "": "Loading"} {
			panics(t, "mujica: Spinner "+name+" invalid Size "+shown+" (finite >=0; 0 means 16)", func() {
				ui.NewTester(func() {
					Use(nil, func() { Spinner(SpinnerOptions{Size: size, Label: func() string { return label }}) })
				}, 100, 100)
			})
		}
	}
	panics(t, "mujica: Spinner Loading invalid Size -4 (finite >=0; 0 means 16)", func() {
		ui.NewTester(func() { Use(nil, func() { Spinner(SpinnerOptions{Size: -4}) }) }, 100, 100)
	})
}

func TestSpinnerMotion(t *testing.T) {
	show := ui.NewSignal(true)
	tt := open(t, 100, 100, func() {
		Use(nil, func() { ui.Show(show, func() { Spinner(SpinnerOptions{Size: 40}) }) })
	})
	shot := func() []byte { return snaptest.Encode(t, tt.Image()) }
	a := shot()
	tt.Advance(150 * time.Millisecond)
	if bytes.Equal(a, shot()) {
		t.Fatal("spinner did not turn")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	a = shot()
	tt.Advance(150 * time.Millisecond)
	if !bytes.Equal(a, shot()) || tt.FrameRequested() {
		t.Fatal("spinner turned under reduced motion")
	}
	tt.SetPreferences(ui.Preferences{TextScale: 1})
	show.Set(false)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.Find("Loading"); ok || tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("hidden spinner: found %v, asks for frames %v, %d timers", ok, tt.FrameRequested(), tt.Timers())
	}
}

// TestSpinnerColor reads the leading diamond, at rest right of the center.
func TestSpinnerColor(t *testing.T) {
	tt := open(t, 100, 100, func() {
		Use(nil, func() {
			Spinner(SpinnerOptions{Size: 40})
			Spinner(SpinnerOptions{Size: 40, Color: Tokens().Success})
		})
	})
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	for _, k := range []theme.Tokens{theme.Light(), theme.Dark()} {
		tt.SetDark(k.Dark)
		img := tt.Image()
		if got := img.RGBAAt(32, 20); got != rgba(k.AccentText) {
			t.Errorf("dark %v: default color %v, want %v", k.Dark, got, rgba(k.AccentText))
		}
		if got := img.RGBAAt(32, 60); got != rgba(k.Success) {
			t.Errorf("dark %v: own color %v, want %v", k.Dark, got, rgba(k.Success))
		}
	}
}

// TestSpinnerColorWithoutAlpha wants AccentText wherever the color shows nothing, and else the color, as in v0.8.3.
func TestSpinnerColorWithoutAlpha(t *testing.T) {
	light, dark := theme.Light(), theme.Dark()
	accent := [2]s.Color{light.AccentText, dark.AccentText}
	for name, c := range map[string]struct {
		color s.Color
		want  [2]s.Color
	}{
		"zero":              {s.Color{}, accent},
		"transparent":       {s.Transparent, accent},
		"alpha 0":           {s.RGBA(1, 2, 3, 0), accent},
		"symbol, alpha 0":   {s.Palette.Success.Alpha(0), accent},
		"pair, alpha 0":     {s.LightDark(light.Warning, dark.Warning).Alpha(0), accent},
		"transparent light": {s.LightDark(s.Transparent, dark.Warning), [2]s.Color{light.AccentText, dark.Warning}},
		"symbol":            {s.Palette.Success, [2]s.Color{light.Success, dark.Success}},
		"pair":              {s.LightDark(light.Warning, dark.Warning), [2]s.Color{light.Warning, dark.Warning}},
		"plain":             {light.Danger, [2]s.Color{light.Danger, light.Danger}},
	} {
		tt := open(t, 100, 50, func() {
			Use(nil, func() { Spinner(SpinnerOptions{Size: 40, Color: c.color}) })
		})
		tt.SetReduceMotion(true)
		for i, on := range []bool{false, true} {
			tt.SetDark(on)
			tt.Frame()
			if got := tt.Image().RGBAAt(32, 20); got != rgba(c.want[i]) {
				t.Errorf("%s, dark %v: %v, want %v", name, on, got, rgba(c.want[i]))
			}
		}
	}
}

// TestStateColors wants both to fade, and under Reduce Motion only ColorFade, as in v0.8.3.
func TestStateColors(t *testing.T) {
	k := theme.Light()
	for name, c := range map[string]struct {
		attr         func() s.Attr
		reduce, fade bool
	}{
		"ColorFade":         {func() s.Attr { return ColorFade }, false, true},
		"ColorFade reduced": {func() s.Attr { return ColorFade }, true, true},
		"Ease":              {Ease, false, true},
		"Ease reduced":      {Ease, true, false},
	} {
		on := ui.NewSignal(false)
		tt := open(t, 40, 40, func() {
			Use(nil, func() {
				ui.Box().Style(s.Size(20, 20), c.attr(), s.Background(s.Palette.Surface), s.When(on, s.Background(s.Palette.Text)))
			})
		})
		tt.SetReduceMotion(c.reduce)
		tt.Frame()
		on.Set(true)
		tt.Advance(theme.StateDuration / 3)
		v := tt.Image().RGBAAt(10, 10)
		if fades := v != rgba(k.Surface) && v != rgba(k.Text); fades != c.fade || tt.Animating() != c.fade {
			t.Errorf("%s: a third in it shows %v, animating %v; want a fade: %v", name, v, tt.Animating(), c.fade)
		}
		tt.Advance(theme.StateDuration)
		if v := tt.Image().RGBAAt(10, 10); v != rgba(k.Text) || tt.Animating() {
			t.Errorf("%s: settled at %v, animating %v", name, v, tt.Animating())
		}
	}
}

func TestProgressArc(t *testing.T) {
	tt := open(t, 100, 100, func() {
		ui.Box().Style(s.Size(100, 100)).Draw(func(p *ui.Painter, _ ui.Rect) {
			p.StrokePath(ProgressArc(50, 50, 40, 0, 0.5), 6, s.RGB(255, 0, 0))
		})
	})
	img := tt.Image()
	if right, left := img.RGBAAt(90, 50), img.RGBAAt(10, 50); right != rgba(s.RGB(255, 0, 0)) || left == right {
		t.Errorf("half a turn from the top shows %v right and %v left", right, left)
	}
}

func TestTrend(t *testing.T) {
	trend := ui.NewSignal(GreenUp)
	tt := open(t, 200, 40, func() {
		Use(nil, func() {
			UseTrend(trend.Get, func() {
				swatches(TrendColor(1), TrendColor(-1), TrendColor(0))
				ui.Text(TrendWord(1) + "/" + TrendWord(-1) + "/" + TrendWord(0))
			})
		})
	})
	check := func(k theme.Tokens, up, down s.Color) {
		t.Helper()
		tt.Frame()
		for i, want := range []s.Color{up, down, k.TextMuted} {
			if got := swatch(tt, i); got != rgba(want) {
				t.Errorf("%v, dark %v: swatch %d is %v, want %v", trend.Peek(), k.Dark, i, got, rgba(want))
			}
		}
	}
	light, dark := theme.Light(), theme.Dark()
	check(light, light.Success, light.Danger)
	trend.Set(RedUp)
	check(light, light.Danger, light.Success)
	tt.SetDark(true)
	check(dark, dark.Danger, dark.Success)
	words := messages["price_text.up"][0] + "/" + messages["price_text.down"][0] + "/" + messages["price_text.flat"][0]
	if !tt.HasExactText(words) {
		t.Errorf("words %q, want %q", tt.Texts(), words)
	}
	panics(t, "mujica: UseTrend invalid Trend 7 (0 or 1)", func() { trend.Set(7) })
}

// TestUseTrendKeepsTheTrendOfTheViewThatStays fails the view made for another trend.
func TestUseTrendKeepsTheTrendOfTheViewThatStays(t *testing.T) {
	trend := ui.NewSignal(RedUp)
	tt := open(t, 200, 40, func() {
		Use(nil, func() {
			UseTrend(trend.Get, func() {
				if trend.Peek() == GreenUp {
					panic("torn")
				}
				ui.Box().Style(s.Size(10, 10), s.Background(func() s.Color { Resolved(); return TrendColor(1) }))
			})
		})
	})
	panics(t, "torn", func() { trend.Set(GreenUp) })
	tt.SetDark(true)
	if got, want := swatch(tt, 0), rgba(theme.Dark().Danger); got != want {
		t.Errorf("a rise shows %v, want %v", got, want)
	}
}

func TestReadersOfValues(t *testing.T) {
	type name string
	text, n := ui.NewSignal("a"), ui.NewSignal(1.5)
	var str []func() string
	var num []func() float64
	open(t, 100, 100, func() {
		str = []func() string{Str(text), Str(text.Get), Str(ui.NewMemo(text.Get)), Str("a"), Str(name("a"))}
		num = []func() float64{Num(n), Num(n.Get), Num(ui.NewMemo(n.Get)), Num(1.5), Num(float32(1.5)), Num(1)}
	})
	text.Set("b")
	n.Set(2.5)
	for i, want := range []string{"b", "b", "b", "a", "a"} {
		if got := str[i](); got != want {
			t.Errorf("Str %d reads %q, want %q", i, got, want)
		}
	}
	for i, want := range []float64{2.5, 2.5, 2.5, 1.5, 1.5, 1} {
		if got := num[i](); got != want {
			t.Errorf("Num %d reads %v, want %v", i, got, want)
		}
	}
}
