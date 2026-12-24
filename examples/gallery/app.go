package main

import (
	"fmt"
	"log/slog"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/feedback"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/layout"
	"github.com/ELY-Open-Source/MujicaUI/navigation"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// event is one line of the gallery's event log.
type event struct {
	seq  int
	at   time.Time
	page string
	text string
}

type gallery struct {
	pages    []page
	byID     map[string]int
	selected *ui.Signal[string]
	query    *ui.Signal[string]
	mode     *ui.Signal[string]
	density  *ui.Signal[string]
	zh       *ui.Signal[bool]
	folded   *ui.Signal[bool]
	autoFold bool
	palette  *ui.Signal[bool]
	events   *ui.Signal[[]event]
	logged   int
	win      *ui.Context
	// scroll is the content's place; offsets keeps it per page.
	scroll   *ui.ScrollState
	offsets  map[string]float32
	overture overtureState
	// Composition state lives here so it survives page switches.
	cSettings settingsDemo
	cFiles    filesDemo
	cForm     formSubmitDemo
}

// densities maps the density control's segments to theme densities.
var densities = []theme.Density{theme.Compact, theme.Default, theme.Comfortable}

// modeIDs are the theme control's segments, in core.Mode order.
var modeIDs = []string{core.Mode(0).String(), core.Mode(1).String(), core.Mode(2).String()}

func densityIDs() []string {
	ids := make([]string, len(densities))
	for i, d := range densities {
		ids[i] = d.String()
	}
	return ids
}

func newGallery() *gallery {
	g := &gallery{pages: catalog(), byID: map[string]int{},
		selected: ui.NewSignal(overtureID), query: ui.NewSignal(""), mode: ui.NewSignal(modeIDs[0]),
		density: ui.NewSignal(densities[1].String()), zh: ui.NewSignal(false), folded: ui.NewSignal(false),
		palette: ui.NewSignal(false), events: ui.NewSignalFunc([]event(nil), nil), offsets: map[string]float32{}, scroll: ui.NewScrollState(),
		overture:  newOvertureState(),
		cSettings: newSettingsDemo(), cFiles: newFilesDemo(), cForm: newFormSubmitDemo()}
	for i, p := range g.pages {
		if _, dup := g.byID[p.ID]; dup {
			panic("gallery: duplicate page " + p.ID)
		}
		g.byID[p.ID] = i
	}
	return g
}

// logFor returns the event logger of one page.
func (g *gallery) logFor(id string) func(string) {
	return func(s string) {
		g.logged++
		all := append(slices.Clone(g.events.Peek()), event{g.logged, g.win.Now(), id, s})
		g.events.Set(all[max(0, len(all)-200):])
		slog.Info("gallery: event", "page", id, "event", s)
	}
}

func (g *gallery) themeMode() core.Mode { return core.Mode(slices.Index(modeIDs, g.mode.Get())) }

func densityOf(id string) theme.Density { return densities[slices.Index(densityIDs(), id)] }

func (g *gallery) locale() core.Locale {
	if g.zh.Get() {
		return core.ZhCN
	}
	return core.EnUS
}

func (g *gallery) settings() core.Settings {
	return core.Settings{Mode: g.themeMode(), Density: densityOf(g.density.Get()), Locale: g.locale()}
}

func (g *gallery) cycleTheme() {
	g.mode.Set(modeIDs[(slices.Index(modeIDs, g.mode.Peek())+1)%len(modeIDs)])
	g.overture.switches.Set(g.overture.switches.Peek() + 1)
}

func (g *gallery) cycleDensity() {
	ids := densityIDs()
	g.density.Set(ids[(slices.Index(ids, g.density.Peek())+1)%len(ids)])
	g.overture.switches.Set(g.overture.switches.Peek() + 1)
}

func (g *gallery) view() {
	c := ui.Current()
	g.win = c
	ui.Watch(func() bool { return c.Size().Get().Width < 900 }, func(narrow, _ bool) {
		if narrow != g.autoFold {
			g.autoFold = narrow
			g.folded.Set(narrow)
		}
	})
	ui.Watch(g.selected.Get, func(now, before string) {
		if before == "" {
			return
		}
		g.offsets[before] = g.scroll.Y()
		g.scroll.ScrollTo(0, g.offsets[now])
	})
	core.Use(g.settings, func() {
		layout.AppShell(g.folded, layout.AppShellOptions{
			TitleBar:      g.titleBar,
			Sidebar:       g.sidebar,
			Content:       g.content,
			StatusBar:     g.statusBar,
			ContentScroll: g.scroll,
		})
		g.commandPalette()
		feedback.Toaster(feedback.ToasterOptions{})
	})
}

func ghost() input.ButtonVariant { return input.Ghost }

func (g *gallery) titleBar() {
	layout.TitleBar("MujicaUI", layout.TitleBarOptions{Trailing: func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			navigation.SegmentedControl(g.mode, []navigation.Segment{
				{ID: modeIDs[0], Label: g.t("System", "跟随系统"), Icon: icons.Must("settings"), HideLabel: true},
				{ID: modeIDs[1], Label: g.t("Light", "浅色"), Icon: icons.Must("sun"), HideLabel: true},
				{ID: modeIDs[2], Label: g.t("Dark", "深色"), Icon: icons.Must("moon"), HideLabel: true},
			}, navigation.SegmentedControlOptions{Label: g.t("Theme", "主题")}).OnChange(func() {
				g.logFor("shell")("theme " + g.mode.Peek())
				g.overture.switches.Set(g.overture.switches.Peek() + 1)
			})
			ids := densityIDs()
			navigation.SegmentedControl(g.density, []navigation.Segment{
				{ID: ids[0], Label: g.t("Compact", "紧凑")}, {ID: ids[1], Label: g.t("Default", "默认")}, {ID: ids[2], Label: g.t("Comfortable", "宽松")},
			}, navigation.SegmentedControlOptions{Label: g.t("Density", "密度")}).OnChange(func() {
				g.logFor("shell")("density " + g.density.Peek())
				g.overture.switches.Set(g.overture.switches.Peek() + 1)
			})
			input.Button(g.t("中文", "English"), func() {
				g.zh.Set(!g.zh.Peek())
				g.logFor("shell")(fmt.Sprintf("locale %s", g.locale()))
			}, input.ButtonOptions{Variant: ghost})
			input.IconButton(icons.Must("command"), g.t("Command palette", "命令面板"), func() { g.palette.Set(true) },
				input.IconButtonOptions{Variant: ghost})
		})
	}})
}

func (g *gallery) statusBar() {
	layout.StatusBar(layout.StatusBarOptions{
		Left: func() []layout.StatusItem {
			return []layout.StatusItem{
				{ID: "count", Text: fmt.Sprintf(g.t("%d components", "%d 个组件"), len(g.pages)), Icon: icons.Must("layout-grid")},
				{ID: "look", Text: fmt.Sprintf("%s · %s", g.themeMode(), densityOf(g.density.Get())), Secondary: true},
			}
		},
		Right: func() []layout.StatusItem {
			all := g.events.Get()
			if len(all) == 0 {
				return nil
			}
			e := all[len(all)-1]
			return []layout.StatusItem{{ID: "last", Text: e.page + " · " + e.text, Icon: icons.Must("bell"), Secondary: true}}
		},
	})
}

func (g *gallery) content() {
	ui.DynamicOn(g.selected.Get, func(id string) {
		ui.Box().Style(s.Width(s.Fill)).Children(func() {
			switch id {
			case overtureID:
				g.overturePage()
			case settingsID:
				g.compositePage(settingsID, g.settingsView)
			case filesID:
				g.compositePage(filesID, g.filesView)
			case formID:
				g.compositePage(formID, g.formView)
			default:
				i, ok := g.byID[id]
				if !ok {
					panic("gallery: no page " + id)
				}
				g.componentPage(g.pages[i])
			}
		})
	})
}

// t picks the English or Chinese copy; it does not follow, as core.Use remakes on a locale switch.
func (g *gallery) t(en, zh string) string {
	if g.zh.Peek() {
		return zh
	}
	return en
}
