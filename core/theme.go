// Package core holds MujicaUI's theme, copy and the types and helpers every category shares.
package core

import (
	"fmt"
	"maps"
	"reflect"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Mode chooses the appearance of a window.
type Mode int

const (
	System Mode = iota
	Light
	Dark
)

func (m Mode) String() string {
	switch m {
	case Light:
		return "Light"
	case Dark:
		return "Dark"
	}
	return "System"
}

// Settings are a window's theme. Nil token sets use the library defaults.
type Settings struct {
	Mode    Mode
	Density theme.Density
	Light   *theme.Tokens
	Dark    *theme.Tokens
	Locale  Locale
	// Messages overrides built-in copy by key.
	Messages map[string]string
}

// colors are what the window's theme is made of; it follows them without a remake.
type colors struct {
	mode        Mode
	light, dark theme.Tokens
	unit, body  float32
}

// fixed is what a view reads as plain values; Use remakes the view when it changes.
type fixed struct {
	tokens    theme.Tokens
	contrast  bool
	density   theme.Density
	textScale float32
	locale    Locale
	messages  map[string]string
}

func (f *fixed) equal(o *fixed) bool {
	return f.tokens == o.tokens && f.contrast == o.contrast && f.density == o.density &&
		f.textScale == o.textScale && f.locale == o.locale && maps.Equal(f.messages, o.messages)
}

// window is the store of one making of a view.
type window struct {
	*colors
	*fixed
	trend Trend
}

// windows are the stores of each window's views, the one in use last.
var windows = map[*ui.Context][]*window{}

// enter puts w in use until the view being made goes: one that fails leaves the view it was to replace its store and theme.
func (w *window) enter(c *ui.Context) {
	windows[c] = append(windows[c], w)
	ui.OnCleanup(func() {
		all := windows[c]
		used := all[len(all)-1]
		left := slices.DeleteFunc(all, func(o *window) bool { return o == w })
		if len(left) == 0 {
			delete(windows, c)
			return
		}
		windows[c] = left
		if now := left[len(left)-1]; used == w && now.colors != w.colors {
			now.show(c)
		}
	})
}

// show gives the window the theme of k.
func (k *colors) show(c *ui.Context) {
	light, dark := k.theme(k.light), k.theme(k.dark)
	switch k.mode {
	case Light:
		c.SetTheme(light)
	case Dark:
		c.SetTheme(dark)
	default:
		c.SetThemes(light, dark)
	}
}

// Use makes view in the window's theme, once per window; nil settings are the zero ones. New colors show in place; a new density, locale, message, contrast or text scale makes view anew, closing its popups and resetting the state it made.
func Use(settings func() Settings, view func()) {
	if view == nil {
		panic("mujica: Use requires non-nil view")
	}
	c := ui.Current()
	now := ui.NewMemoFunc(func() Settings {
		if settings == nil {
			return Settings{}
		}
		v := settings()
		v.check()
		return v
	}, nil)
	// A layer does not inherit from the root: OverlayStyle sets the line height for popups.
	c.Root().Style(s.LineHeight(theme.LineHeight))
	c.SetTooltipStyle(s.LineHeight(theme.LineHeight))
	made := ui.NewMemoFunc(func() *fixed { return now.Get().fixed(c.Preferences()) }, (*fixed).equal)
	ui.DynamicOn(made.Get, func(f *fixed) {
		w := &window{colors: &colors{}, fixed: f}
		w.enter(c)
		ui.Watch(func() colors {
			// Settings that need another view leave this one's colors.
			if made.Get() != f {
				return *w.colors
			}
			return now.Get().colors(c.Preferences())
		}, func(k, _ colors) {
			*w.colors = k
			w.show(c)
		})
		view()
	})
}

func (v Settings) check() {
	if v.Mode < System || v.Mode > Dark {
		panic(fmt.Sprintf("mujica: Use invalid Mode %d (0 to 2)", v.Mode))
	}
	if v.Density < theme.Default || v.Density > theme.Comfortable {
		panic(fmt.Sprintf("mujica: Use invalid Density %d (0 to 2)", v.Density))
	}
	if v.Locale != "" && v.Locale != EnUS && v.Locale != ZhCN {
		panic(fmt.Sprintf("mujica: Use invalid Locale %s (en-US, zh-CN, or empty)", v.Locale))
	}
	checkTokens("Light", v.Light)
	checkTokens("Dark", v.Dark)
	for _, key := range slices.Sorted(maps.Keys(v.Messages)) {
		if _, ok := messages[key]; !ok {
			panic(fmt.Sprintf("mujica: Use unknown message key %q", key))
		}
	}
}

// checkTokens panics on a color of the caller's set that is unset or that the theme decides; nil is the default set.
func checkTokens(set string, k *theme.Tokens) {
	if k == nil {
		return
	}
	for f, v := range reflect.ValueOf(*k).Fields() {
		if c, ok := v.Interface().(s.Color); ok && (!c.IsSet() || c.Themed()) {
			panic(fmt.Sprintf("mujica: Use %s.%s requires a set, plain color", set, f.Name))
		}
	}
}

// sets returns the resolved tokens of both appearances.
func (v Settings) sets(contrast bool) (light, dark theme.Tokens) {
	light, dark = theme.Light(), theme.Dark()
	if v.Light != nil {
		light = *v.Light
	}
	if v.Dark != nil {
		dark = *v.Dark
	}
	if contrast {
		light, dark = light.HighContrast(), dark.HighContrast()
	}
	light.Dark, dark.Dark = false, true
	return light, dark
}

func (v Settings) colors(p ui.Preferences) colors {
	light, dark := v.sets(p.HighContrast)
	return colors{v.Mode, light, dark, v.Density.Unit(), theme.BodySize * textScale(p)}
}

func (v Settings) fixed(p ui.Preferences) *fixed {
	light, dark := v.sets(p.HighContrast)
	return &fixed{themed(light, dark, p.HighContrast), p.HighContrast, v.Density, textScale(p), v.Locale, maps.Clone(v.Messages)}
}

func textScale(p ui.Preferences) float32 {
	if p.TextScale > 0 {
		return p.TextScale
	}
	return 1
}

func (k colors) theme(t theme.Tokens) *ui.Theme {
	return &ui.Theme{
		Dark:            t.Dark,
		Background:      t.Background,
		Surface:         t.Surface,
		SurfaceHover:    t.SurfaceHover,
		SurfacePressed:  t.Selection,
		Border:          t.ControlBorder,
		Text:            t.Text,
		TextMuted:       t.TextMuted,
		Accent:          t.Accent,
		AccentHover:     t.AccentHover,
		AccentPressed:   t.AccentPressed,
		AccentText:      t.OnAccent,
		Danger:          t.Danger,
		Warning:         t.Warning,
		Success:         t.Success,
		Selection:       t.Selection,
		Focus:           t.Focus,
		FocusRingWidth:  theme.FocusWidth,
		FocusRingOffset: theme.FocusGap,
		Scrollbar:       t.TextMuted.Alpha(0.5),
		Radius:          theme.ControlRadius,
		Spacing:         k.unit,
		FontSize:        k.body,
	}
}

// themed returns tokens that follow the theme at paint: symbols of the palette, and pairs where it has no name.
func themed(light, dark theme.Tokens, contrast bool) theme.Tokens {
	p := s.Palette
	t := theme.Tokens{
		Background:    p.Background,
		Surface:       p.Surface,
		SurfaceHover:  p.SurfaceHover,
		Text:          p.Text,
		TextMuted:     p.TextMuted,
		ControlBorder: p.Border,
		Accent:        p.Accent,
		AccentHover:   p.AccentHover,
		AccentPressed: p.AccentPressed,
		OnAccent:      p.AccentText,
		Selection:     p.Selection,
		Focus:         p.Focus,
		Success:       p.Success,
		Warning:       p.Warning,
		Danger:        p.Danger,

		Border:     p.Border,
		AccentText: pair("AccentText", light.AccentText, dark.AccentText),
		Ornament:   pair("Ornament", light.Ornament, dark.Ornament),
		Info:       pair("Info", light.Info, dark.Info),
		DangerFill: pair("DangerFill", light.DangerFill, dark.DangerFill),
		OnDanger:   pair("OnDanger", light.OnDanger, dark.OnDanger),
	}
	if !contrast {
		t.Border = pair("Border", light.Border, dark.Border)
	}
	return t
}

// pair is s.LightDark, which shows light for ever once the process has no pair left.
func pair(name string, light, dark s.Color) s.Color {
	c := s.LightDark(light, dark)
	if light != dark && !c.Themed() {
		panic("mujica: light/dark color pair limit reached for token " + name)
	}
	return c
}

func current() *window {
	of := windows[ui.Current()]
	if len(of) == 0 {
		panic("mujica: call mujica.Use at the start of the view")
	}
	return of[len(of)-1]
}

// CurrentSettings returns settings that rebuild the window's theme as it shows now, whatever changes later, for an offscreen render a handler starts.
func CurrentSettings() Settings {
	w := current()
	light, dark := w.light, w.dark
	v := Settings{Mode: Light, Density: w.density, Light: &light, Dark: &dark, Locale: w.locale, Messages: maps.Clone(w.messages)}
	if ui.Current().Theme().Dark {
		v.Mode = Dark
	}
	return v
}

// Tokens returns the window's colors, which follow its theme at paint: their channels and Dark are not set, see Resolved.
func Tokens() theme.Tokens { return current().tokens }

// Resolved returns the plain colors the window shows now, for contrast, mixes and ramps in a binding, Draw or a handler; a body would keep the first appearance.
func Resolved() theme.Tokens {
	w := current()
	if ui.Current().Theme().Dark {
		return w.dark
	}
	return w.light
}

// Density returns the window's density.
func Density() theme.Density { return current().density }

var stateColors = &ui.Transition{Colors: true, Animation: ui.Animation{Duration: theme.StateDuration}}

// ColorFade eases an element's colors between states; MyGo keeps it under reduced motion.
var ColorFade = ui.Animate(stateColors)

// Ease is ColorFade that switches at once under reduced motion.
func Ease() s.Attr { return Motion(stateColors) }

// Motion animates with t, and not at all under reduced motion, where ui.Animate still fades colors, opacity, radius and shadows.
func Motion(t *ui.Transition) s.Attr {
	c, moving, still := ui.Current(), ui.Animate(t), ui.Animate(nil)
	return s.Dynamic(func() s.Attr {
		if c.Preferences().ReduceMotion {
			return still
		}
		return moving
	})
}

// FontSize scales a design size by the desktop's text scale.
func FontSize(size float32) float32 { return size * current().textScale }
