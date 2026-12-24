package input

import (
	"cmp"
	"fmt"
	"log/slog"
	"math"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ComboboxOptions configure a Combobox. All but Loading is read once.
type ComboboxOptions struct {
	Placeholder string
	// AllowCustom lets typed text that matches no option become the value.
	AllowCustom bool
	// ExternalFilter shows options as given: the caller already filtered them for the query.
	ExternalFilter bool
	// Loading follows and shows that the caller is fetching options for the query.
	Loading func() bool
	// OnQuery hears the text in the field as the user types: fetch new options then.
	OnQuery func(query string)
	// Label names the field for assistive technology.
	Label string
}

// combobox is the field of one Combobox and the value it edits.
type combobox struct {
	*ui.ComboboxParts
	root         ui.Element
	value, query *ui.Signal[string]
	opts         ComboboxOptions
	loading      func() bool
	// shown are the options in the popup, custom the typed text offered above them, if any.
	shown  *ui.Memo[[]string]
	custom *ui.Memo[string]
}

// Combobox chooses value by typing to filter options and picking one, or typed text with AllowCustom.
func Combobox[V ui.ListValue[string]](value *ui.Signal[string], options V, opts ComboboxOptions) ui.Element {
	title := titled("Combobox", opts.Label)
	if value == nil {
		panic(title + " requires non-nil value signal")
	}
	list := core.List[string](options)
	if list == nil {
		panic(title + " requires non-nil options")
	}
	k, d := core.Tokens(), core.Density()
	b := &combobox{value: value, query: ui.NewSignal(value.Peek()), opts: opts, loading: optional(opts.Loading)}
	b.root = ui.Row().Style(s.MinHeight(d.ControlHeight()), s.MinWidth(200), s.Padding(0, d.Unit()*2, 0, 0), s.Gap(d.Unit()*2),
		s.Radius(theme.ControlRadius), s.Background(k.Surface), s.Cursor(s.CursorText), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.ControlBorder))
	b.root.Children(func() {
		b.ComboboxParts = ui.ComboboxBase(b.query)
		pad := max(0, (d.ControlHeight()-2-theme.BodySize*theme.LineHeight)/2)
		b.Input.Placeholder(opts.Placeholder).Style(s.Width(200), s.Grow(1), s.MinWidth(80), s.Padding(pad, d.Unit()*3))
		if opts.Label != "" {
			b.Input.Label(opts.Label)
		}
		ui.Show(b.loading, func() { core.Spinner(core.SpinnerOptions{Size: 14}) })
		ui.Box().Style(s.Size(s.Length(theme.MinHitSize), s.Length(theme.MinHitSize)), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).
			Role(ui.RoleButton).Label(core.Msg("combobox.toggle")).OnClick(func() {
			on := !ui.Untrack(b.Open)
			b.leave()
			b.SetOpen(on)
			b.Input.Focus()
		}).Children(func() { selectChevron(b.Open) })
	})
	accent := s.BorderColor(k.AccentText)
	b.root.Style(s.Hover(s.BorderColor(k.Text)), s.When(b.Input.Focused, accent, s.Hover(accent))).OnClick(func() {
		b.leave()
		b.Input.Focus()
	})
	b.shown = ui.NewMemoFunc(func() []string {
		all := list()
		core.Unique(all, func(o string) string { return o }, title)
		return comboboxShown(all, b.query.Get(), b.Filtering() && !opts.ExternalFilter)
	}, slices.Equal)
	b.custom = ui.NewMemo(func() string {
		if q := strings.TrimSpace(b.query.Get()); opts.AllowCustom && b.Filtering() && !comboboxHas(b.shown.Get(), q) {
			return q
		}
		return ""
	})
	b.follow()
	b.Popup(b.popup, ui.Placement{Offset: 4})
	return b.root
}

// choose makes v the value and reports a change.
func (b *combobox) choose(v string) {
	if v == b.value.Peek() {
		return
	}
	b.value.Set(v)
	slog.Debug("mujica: combobox changed", "label", b.opts.Label, "value", v)
	b.root.SetChanged()
}

// leave ends the typing: the text becomes the value with AllowCustom, else the value's text comes back.
func (b *combobox) leave() {
	if b.opts.AllowCustom {
		b.choose(strings.TrimSpace(b.query.Peek()))
	}
	b.query.Set(b.value.Peek())
	b.Close()
}

// comboboxTyped is the text the user typed since the options showed; on is false while there is none.
type comboboxTyped struct {
	on   bool
	text string
}

// follow keeps the typed text and the value together.
func (b *combobox) follow() {
	c, in, off := ui.Current(), b.Input, core.Disabled(b.root)
	// The input's own OnChange hears a choice too.
	ui.Watch(func() comboboxTyped { return comboboxTyped{b.Filtering(), b.Filter()} }, func(now, _ comboboxTyped) {
		if now.on && b.opts.OnQuery != nil {
			b.opts.OnQuery(now.text)
		}
	})
	in.OnSubmit(func() {
		switch shown := b.shown.Peek(); {
		case b.opts.AllowCustom:
			b.choose(strings.TrimSpace(b.query.Peek()))
		case ui.Untrack(b.Open) && len(shown) > 0:
			// Results that came after typing may leave nothing highlighted: Enter takes the first.
			in.ReplaceText(0, math.MaxInt, shown[0])
			b.Close()
			b.choose(shown[0])
		}
	})
	ui.Watch(b.value.Get, func(v, _ string) {
		// What is being typed stays.
		if !ui.Untrack(in.Focused) {
			b.query.Set(v)
		}
	})
	ui.Watch(in.Focused, func(on, was bool) {
		if on || !was {
			return
		}
		// Turning off takes the focus too, before it shows in a style: that commits nothing.
		c.Post(func() {
			switch {
			case !in.Valid() || ui.Untrack(in.Focused):
			case off():
				b.query.Set(b.value.Peek())
			default:
				b.leave()
			}
		})
	})
}

// comboboxRow is an option, or the typed text to use as it is.
type comboboxRow struct {
	custom bool
	text   string
}

// popup shows the options, or that there are none yet.
func (b *combobox) popup(panel ui.Element) {
	SelectPanel(panel, cmp.Or(b.opts.Label, b.opts.Placeholder)).Style(s.MinWidth(b.Input.LayoutBounds().W))
	ui.Column().Style(s.MaxHeight(240), s.Overflow(s.Scroll)).Children(func() {
		ui.For(func() []comboboxRow {
			var rows []comboboxRow
			if q := b.custom.Get(); q != "" {
				rows = append(rows, comboboxRow{true, q})
			}
			for _, o := range b.shown.Get() {
				rows = append(rows, comboboxRow{text: o})
			}
			return rows
		}, func(r comboboxRow) comboboxRow { return r }, func(r comboboxRow) {
			label := r.text
			if r.custom {
				label = fmt.Sprintf(core.Msg("combobox.use"), r.text)
			}
			row := b.Item(r.text).OnClick(func() { b.choose(r.text) })
			SelectRow(row, func() bool {
				at, ok := b.Highlighted()
				return ok && at == r.text
			}, func() bool { return !r.custom && b.value.Get() == r.text }, label)
		})
	})
	ui.Show(b.loading, func() {
		b.Empty(func() {
			ui.Row().Style(s.Gap(8), s.Padding(8, 12)).Children(func() {
				core.Spinner(core.SpinnerOptions{})
				ui.Text(core.Msg("combobox.loading")).Style(s.TextColor(core.Tokens().TextMuted))
			})
		})
	}, func() {
		b.Empty(func() { SelectNote(core.Msg("combobox.no_results")) })
	})
}

// comboboxShown returns the options containing query, those starting with it first.
func comboboxShown(options []string, query string, filter bool) []string {
	q := strings.ToLower(strings.TrimSpace(query))
	if !filter || q == "" {
		return options
	}
	var starts, contains []string
	for _, o := range options {
		switch l := strings.ToLower(o); {
		case strings.HasPrefix(l, q):
			starts = append(starts, o)
		case strings.Contains(l, q):
			contains = append(contains, o)
		}
	}
	return append(starts, contains...)
}

func comboboxHas(options []string, s string) bool {
	for _, o := range options {
		if strings.EqualFold(o, s) {
			return true
		}
	}
	return false
}
