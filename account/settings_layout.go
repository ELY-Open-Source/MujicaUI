package account

import (
	"fmt"
	"log/slog"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/navigation"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// SettingsPage is one page of a SettingsLayout's navigation.
type SettingsPage struct {
	ID, Label string
	Icon      *ui.SVG
}

// SettingsLayoutOptions configure a SettingsLayout.
type SettingsLayoutOptions struct {
	// Title heads the navigation; empty uses the built-in "Settings".
	Title string
}

// SettingsLayout builds section navigation and independently scrolling content.
func SettingsLayout(page *ui.Signal[string], pages []SettingsPage, opts SettingsLayoutOptions, content func(id string)) ui.Element {
	if page == nil {
		panic(fmt.Sprintf("mujica: %s requires non-nil %s", "SettingsLayout", "page signal"))
	}
	if len(pages) == 0 || content == nil {
		panic("mujica: SettingsLayout needs pages and content")
	}
	items := make([]navigation.SidebarItem, len(pages))
	for i, p := range pages {
		if p.ID == "" || p.Label == "" {
			panic("mujica: SettingsLayout page needs an ID and a Label")
		}
		items[i] = navigation.SidebarItem{ID: p.ID, Label: p.Label, Icon: p.Icon}
	}
	c := ui.Current()
	if page.Peek() == "" {
		c.Post(func() { page.Set(pages[0].ID) })
	}
	shown := ui.NewMemo(func() string {
		id := page.Get()
		if id == "" {
			return pages[0].ID
		}
		for _, p := range pages {
			if p.ID == id {
				return id
			}
		}
		panic("mujica: SettingsLayout page " + id + " is not one of pages")
	})
	title := opts.Title
	if title == "" {
		title = core.Msg("settings_layout.title")
	}
	k, d := core.Tokens(), core.Density()
	root := ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch), s.Background(k.Background))
	return root.Children(func() {
		ui.Effect(func() { shown.Get() })
		nav := navigation.Sidebar(page, []navigation.SidebarSection{{ID: "settings", Title: title, Items: items}}, navigation.SidebarOptions{Width: 220})
		nav.OnChange(func() {
			root.SetChanged()
			slog.Debug("mujica: settings_layout page", "page", page.Peek())
		})
		ui.ScrollView().Style(s.Grow(1), s.MinWidth(0), s.Padding(d.Unit()*6, d.Unit()*8)).Children(func() {
			ui.DynamicOn(shown.Get, func(id string) {
				ui.Column().Style(s.MaxWidth(720), s.Gap(d.Unit()*8), s.Align(s.Stretch)).Children(func() { content(id) })
			})
		})
	})
}

// SettingsSection groups rows under a serif heading.
func SettingsSection(title string, rows func()) ui.Element {
	if rows == nil {
		panic(fmt.Sprintf("mujica: %s %q requires non-nil %s", "SettingsSection", title, "rows"))
	}
	k, d := core.Tokens(), core.Density()
	e := ui.Column().Style(s.Gap(d.Unit()*2), s.Align(s.Stretch)).Role(ui.RoleGroup).Label(title)
	return e.Children(func() {
		ui.Text(title).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H3Size)), s.FontWeight(600)).Role(ui.RoleNone)
		ui.Column().Style(s.Radius(theme.CardRadius), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border),
			s.Padding(0, d.Unit()*4), s.Align(s.Stretch)).Dividers(s.Rule{Width: theme.BorderWidth, Color: k.Border}).Children(rows)
	})
}

// SettingsRowOptions configure a SettingsRow.
type SettingsRowOptions struct {
	Description string
	// ID identifies this row for SettingsSearch navigation.
	ID string
}

type settingsRevealState struct {
	id    ui.Signal[string]
	users int
}

// settingsReveals holds the row asked for in each window that has a row or a search.
var settingsReveals = map[*ui.Context]*settingsRevealState{}

func settingsRevealUse() *settingsRevealState {
	c := ui.Current()
	st := settingsReveals[c]
	if st == nil {
		st = &settingsRevealState{}
		settingsReveals[c] = st
	}
	st.users++
	ui.OnCleanup(func() {
		if st.users--; st.users == 0 {
			delete(settingsReveals, c)
		}
	})
	return st
}

// SettingsRow associates a label and description with its control.
func SettingsRow(label string, opts SettingsRowOptions, control func() ui.Element) ui.Element {
	if label == "" || control == nil {
		panic("mujica: SettingsRow needs a label and a control")
	}
	c, k, d := ui.Current(), core.Tokens(), core.Density()
	row := ui.Row().Style(s.MinHeight(d.ControlHeight()+d.Unit()*4), s.Gap(d.Unit()*4), s.Align(s.Center), s.Padding(d.Unit()*3, 0))
	var ctrl, text ui.Element
	row.Children(func() {
		text = ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(d.Unit()))
		text.Children(func() {
			ui.Text(label).Style(s.FontWeight(500)).Role(ui.RoleNone)
			if opts.Description != "" {
				ui.Text(opts.Description).Style(s.TextColor(k.TextMuted), s.FontSize(core.FontSize(theme.CaptionSize))).Role(ui.RoleNone)
			}
		})
		ui.Row().Style(s.NoShrink(true)).Children(func() { ctrl = control() })
	})
	if !ctrl.Valid() {
		panic("mujica: SettingsRow " + label + ": control returned nil")
	}
	ctrl.Label(label).Description(opts.Description)
	text.OnClick(func() { ctrl.Focus() }).FocusRing(false).TabStop(false)
	if opts.ID == "" {
		return row
	}
	reveal := settingsRevealUse()
	var at time.Time
	claim := func() {
		if reveal.id.Peek() != opts.ID {
			return
		}
		reveal.id.Set("")
		at = c.Now()
		ctrl.Focus()
		ctrl.ScrollIntoView(ui.ScrollIntoViewOptions{})
		row.Repaint()
		slog.Debug("mujica: settings_layout reveal", "row", opts.ID)
	}
	ui.Watch(reveal.id.Get, func(string, string) { claim() })
	if reveal.id.Peek() == opts.ID {
		c.Post(claim)
	}
	// A revealed row's face fades from the selection color.
	row.Draw(func(p *ui.Painter, r ui.Rect) {
		if at.IsZero() || p.ReduceMotion() {
			return
		}
		if t := p.Now().Sub(at); t < theme.StateDuration {
			p.Fill(r, k.Selection.Alpha(1-float32(t)/float32(theme.StateDuration)), 0)
			p.AnimationFrame()
		}
	})
	return row
}
