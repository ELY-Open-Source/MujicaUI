package account

import (
	"fmt"
	"log/slog"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// SettingEntry identifies a searchable setting and its destination.
type SettingEntry struct {
	ID, Page    string
	Label       string
	Description string
	// Keywords match too, as synonyms.
	Keywords []string
}

// SettingsSearchOptions configure a SettingsSearch.
type SettingsSearchOptions struct {
	// Limit caps the results shown; zero means 8.
	Limit int
	// OnChoose runs with the chosen entry, whose row is then revealed.
	OnChoose func(e SettingEntry)
}

// SettingsSearch highlights matches and navigates to settings.
func SettingsSearch[V ui.ListValue[SettingEntry]](query *ui.Signal[string], entries V, opts SettingsSearchOptions) ui.Element {
	if query == nil {
		panic(fmt.Sprintf("mujica: %s requires non-nil %s", "SettingsSearch", "query signal"))
	}
	if core.IsNil(entries) {
		panic(fmt.Sprintf("mujica: %s requires non-nil %s", "SettingsSearch", "entries"))
	}
	if opts.Limit < 0 {
		panic("mujica: SettingsSearch Limit cannot be negative")
	}
	limit := opts.Limit
	if limit == 0 {
		limit = 8
	}
	read := core.List[SettingEntry](entries)
	all := ui.NewMemoFunc(func() map[string]SettingEntry {
		ids := map[string]SettingEntry{}
		for _, e := range read() {
			if _, twin := ids[e.ID]; e.ID == "" || e.Page == "" || e.Label == "" || twin {
				panic("mujica: SettingEntry needs a unique ID, Page and Label")
			}
			ids[e.ID] = e
		}
		return ids
	}, nil)
	typed := func() string { return strings.ToLower(strings.TrimSpace(query.Get())) }
	hits := ui.NewMemoFunc(func() []string {
		all.Get()
		return settingsSearchPlan(read(), typed(), limit)
	}, nil)
	cursor := ui.NewSignal(0)
	at := func() int { return max(0, min(cursor.Get(), len(hits.Get())-1)) }
	current := func(id string) bool {
		list, i := hits.Get(), at()
		return i < len(list) && list[i] == id
	}
	reveal := settingsRevealUse()
	d := core.Density()
	root := ui.Column().Style(s.Gap(d.Unit()*2), s.MinWidth(280), s.Align(s.Stretch))
	choose := func(id string) {
		e := all.Get()[id]
		reveal.id.Set(e.ID)
		query.Set("")
		cursor.Set(0)
		root.SetChanged()
		slog.Debug("mujica: settings_search chosen", "id", e.ID)
		if opts.OnChoose != nil {
			opts.OnChoose(e)
		}
	}
	var scroll func(int)
	placeholder := core.Msg("settings_search.placeholder")
	return root.Children(func() {
		_, in := input.SearchInput(query, input.SearchInputOptions{Placeholder: placeholder, Label: placeholder, OnSubmit: func() {
			if list := hits.Get(); len(list) > 0 {
				choose(list[at()])
			}
		}})
		in.OnChange(func() {
			cursor.Set(0)
			root.SetChanged()
			scroll(0)
		})
		move := func(by int) {
			if n := len(hits.Get()); n > 0 {
				cursor.Set((at() + by + n) % n)
				scroll(cursor.Peek())
			}
		}
		in.OnShortcut(0, ui.KeyDown, func() { move(1) })
		in.OnShortcut(0, ui.KeyUp, func() { move(-1) })
		ui.Show(func() bool { return typed() != "" && len(hits.Get()) == 0 }, func() {
			ui.Text(core.Msg("settings_search.none")).Style(s.TextColor(core.Tokens().TextMuted)).Role(ui.RoleStatus)
		})
		var list ui.Element
		list, scroll = accountRows(hits.Get, func(id string) string { return id }, func(id string) {
			settingsSearchHit(func() SettingEntry { return all.Get()[id] }, typed, func() bool { return current(id) }).
				OnClick(func() { choose(id) })
		})
		list.Role(ui.RoleList)
	})
}

// settingsSearchPlan lists the IDs of the first limit entries matching q.
func settingsSearchPlan(entries []SettingEntry, q string, limit int) []string {
	var hits []string
	for _, e := range entries {
		text := strings.ToLower(e.Label + " " + e.Description + " " + strings.Join(e.Keywords, " "))
		if q != "" && strings.Contains(text, q) && len(hits) < limit {
			hits = append(hits, e.ID)
		}
	}
	return hits
}

// settingsSearchHit builds a marked search result; the caller gives it its action.
func settingsSearchHit(entry func() SettingEntry, q func() string, current func() bool) ui.Element {
	k, d := core.Tokens(), core.Density()
	b := ui.ButtonBase().Role(ui.RoleListItem).Label(func() string { return entry().Label }).
		Description(func() string { return entry().Description }).Checked(current).
		Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Start), s.MinHeight(d.ControlHeight()), s.Padding(d.Unit(), d.Unit()*3),
			s.Radius(theme.ControlRadius), s.Gap(d.Unit()*2), s.Hover(s.Background(k.SurfaceHover)), s.When(current, s.Background(k.Selection)))
	return b.Children(func() {
		mark := ui.Box().Style(s.Size(8, 8), s.NoShrink(true)).Role(ui.RoleNone)
		mark.Draw(func(p *ui.Painter, r ui.Rect) {
			if ui.Untrack(current) {
				p.FillPath(internal.Diamond(r.X+4, r.Y+4, 8), k.AccentText)
			}
		})
		ui.Effect(func() { current(); mark.Repaint() })
		ui.Column().Style(s.Gap(2)).Children(func() {
			ui.RichText(func() {
				ui.Spans(func() []ui.Span { return settingsSearchSpans(entry().Label, q(), theme.BodySize) })
			})
			ui.Show(func() bool { return entry().Description != "" }, func() {
				ui.RichText(func() {
					ui.Spans(func() []ui.Span { return settingsSearchSpans(entry().Description, q(), theme.CaptionSize) })
				}).Style(s.TextColor(k.TextMuted))
			})
		})
	})
}

// settingsSearchSpans highlights matches while preserving original Unicode text.
func settingsSearchSpans(str, q string, size float32) []ui.Span {
	k := core.Tokens()
	size = core.FontSize(size)
	look := s.Of(s.FontSize(size), s.TextColor(k.Text))
	marked := s.Of(look, s.FontWeight(700), s.Background(k.Selection))
	plain := func(t string) ui.Span { return ui.Span{Text: t, Style: look} }
	if q == "" {
		return []ui.Span{plain(str)}
	}
	var out []ui.Span
	low := strings.ToLower(str)
	original := []rune(str)
	for {
		i := strings.Index(low, q)
		if i < 0 {
			break
		}
		start, count := utf8.RuneCountInString(low[:i]), utf8.RuneCountInString(q)
		if start > 0 {
			out = append(out, plain(string(original[:start])))
		}
		out = append(out, ui.Span{Text: string(original[start : start+count]), Style: marked})
		original, low = original[start+count:], low[i+len(q):]
	}
	if len(original) > 0 {
		out = append(out, plain(string(original)))
	}
	return out
}
