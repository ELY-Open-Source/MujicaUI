package core

import (
	"fmt"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func rgba(c s.Color) color.RGBA { return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A} }

// swatches paints one 10 DIP square per color, side by side from the left edge.
func swatches(colors ...s.Color) {
	ui.Row().Children(func() {
		for _, c := range colors {
			ui.Box().Style(s.Size(10, 10), s.Background(c))
		}
	})
}

func swatch(tt *ui.Tester, i int) color.RGBA { return tt.Image().RGBAAt(i*10+5, 5) }

func TestUseLineHeight(t *testing.T) {
	var view, popup, dialog ui.Element
	shown := ui.NewSignal(true)
	text := func() ui.Element { return ui.Text("one\ntwo") }
	tt := open(t, 300, 200, func() {
		Use(nil, func() {
			view = text()
			ui.PopoverBase(view, shown, func(p ui.Element) { p.Style(OverlayStyle()); popup = text() })
			ui.DialogBase(shown, func(_, p ui.Element) { p.Style(OverlayStyle()); dialog = text() })
		})
	})
	tt.Frame()
	for name, el := range map[string]ui.Element{"view": view, "popup": popup, "dialog": dialog} {
		if h, want := el.LayoutBounds().H, 2*theme.BodySize*theme.LineHeight; h < want-0.5 || h > want+0.5 {
			t.Errorf("%s: two lines are %v DIPs, want %v", name, h, want)
		}
	}
}

func TestUseRejectsInvalidSettings(t *testing.T) {
	symbol, pair, unset := theme.Light(), theme.Dark(), theme.Light()
	symbol.Text, pair.AccentText, unset.OnDanger = s.Palette.Text, s.LightDark(symbol.Text, pair.Text), s.Color{}
	for want, bad := range map[string]Settings{
		"mujica: Use invalid Mode 9 (0 to 2)":                       {Mode: 9},
		"mujica: Use invalid Mode -1 (0 to 2)":                      {Mode: -1},
		"mujica: Use invalid Density 9 (0 to 2)":                    {Density: 9},
		"mujica: Use invalid Density -1 (0 to 2)":                   {Density: -1},
		"mujica: Use invalid Locale fr-FR (en-US, zh-CN, or empty)": {Locale: "fr-FR"},
		"mujica: Use Light.Text requires a set, plain color":        {Light: &symbol},
		"mujica: Use Dark.AccentText requires a set, plain color":   {Dark: &pair},
		"mujica: Use Light.OnDanger requires a set, plain color":    {Light: &unset},
		"mujica: Use Dark.Background requires a set, plain color":   {Dark: &theme.Tokens{}},
		`mujica: Use unknown message key "seal"`:                    {Messages: map[string]string{"loading": "Sealing", "seal": "Seal"}},
	} {
		panics(t, want, func() {
			ui.NewTester(func() { Use(func() Settings { return bad }, func() {}) }, 100, 100)
		})
		now := ui.NewSignalFunc(Settings{}, nil)
		tt := open(t, 100, 100, func() { Use(now.Get, func() { ui.Text(Msg("loading")) }) })
		panics(t, want, func() { now.Set(bad) })
		now.Set(Settings{Locale: ZhCN})
		tt.Frame()
		if !tt.HasText("加载中") {
			t.Errorf("after %q good settings do not show: %q", want, tt.Texts())
		}
	}
}

func TestTokensWithoutUsePanics(t *testing.T) {
	panics(t, "mujica: call mujica.Use at the start of the view", func() {
		ui.NewTester(func() { Tokens() }, 100, 100)
	})
}

func TestFontSizeFollowsTextScale(t *testing.T) {
	var got float32
	var body ui.Element
	tt := open(t, 300, 200, func() {
		Use(nil, func() {
			got = FontSize(theme.CaptionSize)
			body = ui.Text("Seal")
		})
	})
	before := body.LayoutBounds().H
	if got != theme.CaptionSize {
		t.Fatalf("FontSize = %v, want %v", got, theme.CaptionSize)
	}
	tt.SetPreferences(ui.Preferences{TextScale: 2})
	if got != 2*theme.CaptionSize {
		t.Fatalf("FontSize = %v, want %v", got, 2*theme.CaptionSize)
	}
	if h := body.LayoutBounds().H; h != 2*before {
		t.Fatalf("body text is %v DIPs high, want %v", h, 2*before)
	}
}

// TestAppearanceChangesInPlace switches light and dark by the desktop, the mode and the token sets.
func TestAppearanceChangesInPlace(t *testing.T) {
	now := ui.NewSignalFunc(Settings{}, nil)
	made := 0
	var own *ui.Signal[int]
	tt := open(t, 200, 40, func() {
		Use(now.Get, func() {
			made++
			own = ui.NewSignal(0)
			k := Tokens()
			swatches(k.Surface, k.Border, k.ControlBorder, k.AccentText, k.OnAccent, k.Ornament, k.Info, k.Danger, k.DangerFill, k.OnDanger, k.TextMuted, k.Selection)
			ui.Box().Style(s.Size(10, 10), s.Background(func() s.Color { return Resolved().Surface }))
			ui.Text(func() string {
				if Resolved().Dark {
					return "dark"
				}
				return "light"
			})
		})
	})
	own.Set(7)
	check := func(step string, k theme.Tokens) {
		t.Helper()
		tt.Frame()
		for i, want := range []s.Color{k.Surface, k.Border, k.ControlBorder, k.AccentText, k.OnAccent, k.Ornament, k.Info, k.Danger, k.DangerFill, k.OnDanger, k.TextMuted, k.Selection} {
			if got := swatch(tt, i); got != rgba(want) {
				t.Errorf("%s: swatch %d shows %v, want %v", step, i, got, rgba(want))
			}
		}
		if got := tt.Image().RGBAAt(5, 15); got != rgba(k.Surface) {
			t.Errorf("%s: resolved surface shows %v, want %v", step, got, rgba(k.Surface))
		}
		if !tt.HasExactText(map[bool]string{true: "dark", false: "light"}[k.Dark]) {
			t.Errorf("%s: resolved Dark is not %v", step, k.Dark)
		}
	}
	check("system light", theme.Light())
	tt.SetDark(true)
	check("system dark", theme.Dark())
	now.Set(Settings{Mode: Light})
	check("mode light", theme.Light())
	now.Set(Settings{Mode: Dark})
	check("mode dark", theme.Dark())
	own2 := theme.Dark()
	own2.Surface = s.Hex("#102030")
	now.Set(Settings{Mode: Dark, Dark: &own2})
	check("own surface", own2)
	if made != 1 || own.Peek() != 7 {
		t.Fatalf("the view was made %d times and its state is %d; want 1 and 7", made, own.Peek())
	}
	own3 := own2
	own3.Ornament = s.Hex("#405060")
	now.Set(Settings{Mode: Dark, Dark: &own3})
	check("own ornament", own3)
	if made != 2 {
		t.Fatalf("a color ui.Theme has no name for made the view %d times, want 2", made)
	}
}

// TestMetricsRemakeTheView changes each setting a view reads as a plain value.
func TestMetricsRemakeTheView(t *testing.T) {
	now := ui.NewSignalFunc(Settings{}, nil)
	made := 0
	var row, button ui.Element
	tt := open(t, 400, 300, func() {
		Use(now.Get, func() {
			made++
			row = ui.Box().Style(s.Size(10, s.Length(Density().ControlHeight())))
			ui.Row().Children(func() { button = ui.Button("Seal") })
			ui.Text(Msg("loading"))
			swatches(Tokens().Border)
		})
	})
	regular := button.LayoutBounds().W
	step := func(name string, want int, act func()) {
		t.Helper()
		act()
		if tt.Frame(); made != want {
			t.Fatalf("%s: the view was made %d times, want %d", name, made, want)
		}
	}
	step("same settings", 1, func() { now.Set(Settings{Messages: map[string]string{}}) })
	step("compact", 2, func() { now.Set(Settings{Density: theme.Compact}) })
	if h := row.LayoutBounds().H; h != 28 {
		t.Errorf("compact control is %v high, want 28", h)
	}
	if w := button.LayoutBounds().W; w >= regular {
		t.Errorf("MyGo's own button is %v wide in compact, %v before: the theme kept its spacing", w, regular)
	}
	step("comfortable", 3, func() { now.Set(Settings{Density: theme.Comfortable}) })
	if h := row.LayoutBounds().H; h != 44 {
		t.Errorf("comfortable control is %v high, want 44", h)
	}
	step("Chinese", 4, func() { now.Set(Settings{Density: theme.Comfortable, Locale: ZhCN}) })
	if !tt.HasText("加载中") {
		t.Errorf("Chinese copy missing: %q", tt.Texts())
	}
	words := map[string]string{"loading": "Sealing"}
	step("override", 5, func() { now.Set(Settings{Messages: words}) })
	step("override changed in place", 6, func() {
		words["loading"] = "Waxing"
		now.Set(Settings{Messages: words})
	})
	if !tt.HasText("Waxing") {
		t.Errorf("override missing: %q", tt.Texts())
	}
	step("contrast", 7, func() { tt.SetPreferences(ui.Preferences{HighContrast: true}) })
	step("text scale", 8, func() { tt.SetPreferences(ui.Preferences{HighContrast: true, TextScale: 1.5}) })
	step("reduced motion", 8, func() { tt.SetPreferences(ui.Preferences{HighContrast: true, TextScale: 1.5, ReduceMotion: true}) })
}

func TestHighContrastRaisesTextAndBorders(t *testing.T) {
	tt := open(t, 200, 40, func() {
		Use(nil, func() { swatches(Tokens().TextMuted, Tokens().Border) })
	})
	tt.SetPreferences(ui.Preferences{HighContrast: true})
	for _, dark := range []bool{false, true} {
		k := theme.Light()
		if dark {
			k = theme.Dark()
		}
		tt.SetDark(dark)
		if got := swatch(tt, 0); got != rgba(k.Text) {
			t.Errorf("dark %v: muted text %v, want %v", dark, got, rgba(k.Text))
		}
		if got := swatch(tt, 1); got != rgba(k.ControlBorder) {
			t.Errorf("dark %v: border %v, want %v", dark, got, rgba(k.ControlBorder))
		}
	}
}

func TestEachWindowHasItsOwnStore(t *testing.T) {
	before := len(windows)
	label := func(l Locale) *ui.Tester {
		return ui.NewTester(func() {
			Use(func() Settings { return Settings{Locale: l} }, func() { ui.Text(func() string { return Msg("loading") + string(CurrentLocale()) }) })
		}, 200, 100)
	}
	en, zh := label(""), label(ZhCN)
	if !en.HasExactText("Loadingen-US") || !zh.HasExactText("加载中zh-CN") {
		t.Fatalf("windows share copy: %q and %q", en.Texts(), zh.Texts())
	}
	if len(windows) != before+2 {
		t.Fatalf("%d stores, want %d", len(windows), before+2)
	}
	for _, tt := range []*ui.Tester{en, zh} {
		snaptest.Clean(t, tt)
		tt.Close()
	}
	if len(windows) != before {
		t.Fatalf("%d stores left, want %d", len(windows), before)
	}
}

// TestUseMadeAnewKeepsAStore remakes what holds Use: the new store comes before the old one goes.
func TestUseMadeAnewKeepsAStore(t *testing.T) {
	page := ui.NewSignal(0)
	tt := open(t, 200, 100, func() {
		ui.DynamicOn(page.Get, func(int) {
			Use(nil, func() { ui.Button("Seal").OnClick(func() { ui.Current().Announce(Msg("loading")) }) })
		})
	})
	page.Set(1)
	tt.Frame()
	click(t, tt, "Seal")
}

// TestUseKeepsTheStoreOfTheViewThatStays fails or ends a newer view, then asks the old one for its copy, tokens and theme.
func TestUseKeepsTheStoreOfTheViewThatStays(t *testing.T) {
	light, dark := theme.Light(), theme.Dark()
	light.Ornament, light.Background = s.Hex("#405060"), s.Hex("#F0F1F2")
	dark.Ornament = s.Hex("#A0B0C0")
	first := Settings{Mode: Light, Light: &light, Density: theme.Compact, Locale: ZhCN}
	second := Settings{Mode: Dark, Dark: &dark, Density: theme.Comfortable}
	for name, c := range map[string]struct {
		view func(on *ui.Signal[bool], old func())
		stay bool // the newer view shows until on goes
	}{
		"holder made anew": {func(on *ui.Signal[bool], old func()) {
			ui.DynamicOn(on.Get, func(on bool) {
				if on {
					Use(func() Settings { return second }, func() { panic("torn") })
				} else {
					Use(func() Settings { return first }, old)
				}
			})
		}, false},
		"settings": {func(on *ui.Signal[bool], old func()) {
			Use(func() Settings {
				if on.Get() {
					return second
				}
				return first
			}, func() {
				if Density() == theme.Comfortable {
					panic("torn")
				}
				old()
			})
		}, false},
		"nested, failing": {func(on *ui.Signal[bool], old func()) {
			Use(func() Settings { return first }, func() {
				old()
				ui.Show(on, func() { Use(func() Settings { return second }, func() { panic("torn") }) })
			})
		}, false},
		"nested, ending": {func(on *ui.Signal[bool], old func()) {
			Use(func() Settings { return first }, func() {
				old()
				ui.Show(on, func() { Use(func() Settings { return second }, func() { ui.Text(Msg("loading")) }) })
			})
		}, true},
	} {
		on := ui.NewSignal(false)
		var got string
		var c0 *ui.Context
		tt := open(t, 200, 100, func() {
			c0 = ui.Current()
			c.view(on, func() {
				ui.Box().Style(s.Size(10, 10), s.Background(func() s.Color { return Tokens().Ornament }))
				ui.Button("Seal").OnClick(func() { got = fmt.Sprint(Msg("loading"), Density(), Resolved() == *CurrentSettings().Light) })
			})
		})
		check := func(step string) {
			t.Helper()
			tt.Frame()
			click(t, tt, "Seal")
			if want := fmt.Sprint("加载中", theme.Compact, true); got != want {
				t.Errorf("%s, %s: the old view reads %s, want %s", name, step, got, want)
			}
			if a, b := swatch(tt, 0), tt.Image().RGBAAt(190, 90); a != rgba(light.Ornament) || b != rgba(light.Background) {
				t.Errorf("%s, %s: shows %v on %v, want %v on %v", name, step, a, b, rgba(light.Ornament), rgba(light.Background))
			}
		}
		check("at first")
		if c.stay {
			on.Set(true)
			if tt.Frame(); !tt.HasText("Loading") {
				t.Errorf("%s: the newer view does not show: %q", name, tt.Texts())
			}
			on.Set(false)
		} else {
			panics(t, "torn", func() { on.Set(true) })
		}
		check("afterwards")
		if n := len(windows[c0]); n != 1 {
			t.Errorf("%s: %d stores, want 1", name, n)
		}
	}
}

// TestCurrentSettingsAreTheCallersOwn changes the window after the call, and the settings themselves.
func TestCurrentSettingsAreTheCallersOwn(t *testing.T) {
	now := ui.NewSignalFunc(Settings{Mode: Light, Messages: map[string]string{"loading": "Sealing"}}, nil)
	var kept Settings
	tt := open(t, 200, 100, func() {
		Use(now.Get, func() {
			ui.Button("Export").OnClick(func() { kept = CurrentSettings() })
			ui.Button("Read").OnClick(func() { ui.Current().Announce(Msg("loading")) })
		})
	})
	click(t, tt, "Export")
	next := now.Peek()
	light, dark := theme.Light(), theme.Dark()
	light.Surface, dark.Surface = s.Hex("#102030"), s.Hex("#302010")
	next.Light, next.Dark = &light, &dark
	now.Set(next)
	tt.Frame()
	if *kept.Light != theme.Light() || *kept.Dark != theme.Dark() {
		t.Errorf("the kept tokens follow the window: surfaces %v and %v", kept.Light.Surface, kept.Dark.Surface)
	}
	kept.Light.Text, kept.Messages["loading"] = s.Hex("#FF0000"), "Waxing"
	click(t, tt, "Read")
	click(t, tt, "Export")
	if kept.Light.Text != light.Text || kept.Messages["loading"] != "Sealing" {
		t.Errorf("a caller's edit reached the window: text %v, copy %q", kept.Light.Text, kept.Messages["loading"])
	}
}

// TestCurrentSettingsTakesTheWindowsTheme switches the desktop after the view was made, then renders apart.
func TestCurrentSettingsTakesTheWindowsTheme(t *testing.T) {
	own := theme.Dark()
	own.Ornament = s.Hex("#405060")
	var got []color.RGBA
	export := func() {
		settings := CurrentSettings()
		apart := ui.NewTester(func() {
			Use(func() Settings { return settings }, func() { swatches(Tokens().Surface, Tokens().Ornament) })
		}, 40, 40)
		defer apart.Close()
		got = []color.RGBA{swatch(apart, 0), swatch(apart, 1)}
		snaptest.Clean(t, apart)
	}
	tt := open(t, 200, 100, func() {
		Use(func() Settings { return Settings{Dark: &own} }, func() { ui.Button("Export").OnClick(export) })
	})
	for _, k := range []theme.Tokens{theme.Light(), own} {
		tt.SetDark(k.Dark)
		click(t, tt, "Export")
		if got[0] != rgba(k.Surface) || got[1] != rgba(k.Ornament) {
			t.Errorf("dark %v: exported %v, want %v and %v", k.Dark, got, rgba(k.Surface), rgba(k.Ornament))
		}
	}
}

// TestFocusRing wants 2 DIPs of ring, 2 DIPs outside the element.
func TestFocusRing(t *testing.T) {
	tt := open(t, 100, 100, func() {
		Use(nil, func() {
			ui.ButtonBase().Label("Seal").Style(s.Position(s.Absolute), s.Left(20), s.Top(20), s.Size(40, 40))
		})
	})
	tt.Key(0, ui.KeyTab)
	img, k := tt.Image(), theme.Light()
	for y, want := range map[int]s.Color{15: k.Background, 16: k.Focus, 17: k.Focus, 18: k.Background, 19: k.Background} {
		if got := img.RGBAAt(40, y); got != rgba(want) {
			t.Errorf("row %d shows %v, want %v", y, got, rgba(want))
		}
	}
}
