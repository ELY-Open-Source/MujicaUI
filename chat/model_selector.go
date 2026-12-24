package chat

import (
	"fmt"
	"log/slog"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ModelOption is one model a ModelSelector offers.
type ModelOption struct {
	// ID is the value chosen; required.
	ID   string
	Name string
	// Capabilities are short tags, as "Vision" or "Tools".
	Capabilities []string
	// ContextTokens is the context length; zero hides it.
	ContextTokens int
	// Unavailable explains disabled models; empty permits selection.
	Unavailable string
}

// ModelSelectorOptions configure a ModelSelector.
type ModelSelectorOptions struct {
	// Label names the selector; empty uses the built-in "Model".
	Label string
}

// ModelSelector chooses models with capabilities and availability details.
func ModelSelector[V ui.ListValue[ModelOption]](value *ui.Signal[string], models V, opts ModelSelectorOptions) ui.Element {
	if value == nil {
		panic("mujica: ModelSelector needs value")
	}
	label := opts.Label
	if label == "" {
		label = core.Msg("model_selector.label")
	}
	read := core.List[ModelOption](models)
	if _, fixed := any(models).([]ModelOption); read == nil && !fixed {
		panic(fmt.Sprintf("mujica: ModelSelector %q requires non-nil models", label))
	}
	id := func(m ModelOption) string { return m.ID }
	all := ui.NewMemoFunc(func() []ModelOption {
		list := read()
		for _, m := range list {
			if m.ID == "" || m.Name == "" || m.ContextTokens < 0 {
				panic("mujica: ModelOption needs ID, Name and non-negative ContextTokens")
			}
		}
		core.Unique(list, id, fmt.Sprintf("mujica: ModelSelector %q", label))
		return list
	}, func(_, _ []ModelOption) bool { return false })
	k := core.Tokens()
	open, hi := ui.NewSignal(false), ui.NewSignal(-1)
	root := ui.ButtonBase().Role(ui.RolePopUpButton).Label(label)
	off := core.Disabled(root)
	choose := func(i int) {
		list := all.Peek()
		if off() || i < 0 || i >= len(list) || list[i].Unavailable != "" {
			return
		}
		changed := list[i].ID != value.Peek()
		value.Set(list[i].ID)
		open.Set(false)
		root.Focus()
		if changed {
			slog.Debug("mujica: model_selector changed", "model", list[i].ID)
			root.SetChanged()
		}
	}
	show := func(i int) {
		hi.Set(i)
		open.Set(true)
	}
	current := func() int { return modelSelectorIndex(all.Peek(), value.Peek()) }
	keys := func(e ui.KeyEvent) bool {
		list := all.Peek()
		if e.Mods != 0 || off() {
			return false
		}
		move := 0
		switch e.Key {
		case ui.KeyDown:
			move = 1
		case ui.KeyUp:
			move = -1
		case ui.KeyHome:
			show(modelSelectorIndex(list, ""))
			return true
		case ui.KeyEnd:
			for i := len(list) - 1; i >= 0; i-- {
				if list[i].Unavailable == "" {
					show(i)
					break
				}
			}
			return true
		case ui.KeyEnter, ui.KeySpace:
			if !open.Peek() {
				return false
			}
			if !e.Repeat {
				choose(hi.Peek())
			}
			return true
		default:
			return false
		}
		if !open.Peek() {
			show(current())
			return true
		}
		for i := hi.Peek() + move; i >= 0 && i < len(list); i += move {
			if list[i].Unavailable == "" {
				hi.Set(i)
				break
			}
		}
		return true
	}
	root.OnKey(keys)
	root.OnClick(func() {
		if off() {
			return
		}
		if open.Peek() {
			choose(hi.Peek())
		} else {
			show(current())
		}
	})
	// A list that changes may take the highlighted model away.
	ui.WatchFunc(all.Get, func(list, _ []ModelOption) {
		if i := hi.Peek(); i >= len(list) || i >= 0 && list[i].Unavailable != "" {
			hi.Set(modelSelectorIndex(list, value.Peek()))
		}
	}, nil)
	chosen := func() (ModelOption, bool) { return modelSelectorFind(all.Get(), value.Get()) }
	root.Value(func() string { m, _ := chosen(); return m.Name })
	// The base fills a column and shrinks in a row.
	root.Style(s.Width(s.MaxContent), s.NoShrink(true))
	input.SelectField(root, open.Get, func() {
		ui.Text(func() string {
			if m, ok := chosen(); ok {
				return m.Name
			}
			return core.Msg("model_selector.placeholder")
		}).Style(s.SingleLine(true), s.Grow(1), s.Shrink(1), s.FontWeight(600),
			s.When(func() bool { _, ok := chosen(); return !ok }, s.TextColor(k.TextMuted), s.FontWeight(400)))
	})
	core.CloseBlocked(root, open, nil, func() {
		ui.PopoverBase(root, open, func(panel ui.Element) {
			window := ui.Current().Size()
			// The room on the roomier side of the field.
			height := func() float32 {
				a, h := root.LayoutBounds(), window.Get().Height
				return min(360, max(0, max(a.Y, h-a.Y-a.H)-8))
			}
			panel.Style(core.OverlayStyle(), s.Padding(4), s.Width(overlay.PopoverWide(360)),
				s.Height(height), s.Align(s.Stretch)).Label(label).OnKey(keys)
			modelSelectorList(value, all, hi, choose)
		}, ui.Placement{Offset: 4})
	})
	return root
}

// modelSelectorList is the open popup's rows, built only while in view.
func modelSelectorList(value *ui.Signal[string], all *ui.Memo[[]ModelOption], hi *ui.Signal[int], choose func(int)) {
	k, d := core.Tokens(), core.Density()
	u := d.Unit()
	list := ui.List(all, func(m ModelOption) string { return m.ID }, func(m ModelOption, r ui.ListRow) {
		isHi := func() bool { return hi.Get() == r.Index() }
		selected := func() bool { return value.Get() == m.ID }
		row := ui.Row().Style(s.MinHeight(d.ControlHeight()), s.Padding(u*2, u*3, u*2, u*2), s.Gap(u*2), s.Align(s.Start),
			s.Radius(theme.ControlRadius), s.Cursor(s.CursorPointer), s.Hover(s.Background(k.SurfaceHover)),
			s.When(isHi, s.Background(k.SurfaceHover)),
			s.When(selected, s.Background(k.Selection), s.TextColor(k.Text), s.Hover(s.Background(k.Selection)))).
			Role(ui.RoleListItem).Label(m.Name).Description(m.Unavailable).AccessSelected(selected).Disabled(m.Unavailable != "")
		row.Draw(func(p *ui.Painter, r ui.Rect) {
			if ui.Untrack(isHi) {
				p.Fill(ui.Rect{X: r.X, Y: r.Y + 4, W: 2, H: r.H - 8}, k.AccentText, 1)
			}
		})
		ui.Effect(func() {
			isHi()
			row.Repaint()
		})
		row.OnClick(func() { choose(r.Index()) })
		row.Children(func() {
			ui.Column().Style(s.NoShrink(true)).Children(func() { input.SelectCheck(selected) })
			modelSelectorRow(m)
		})
	})
	list.Style(s.Grow(1), s.MinHeight(0))
	ui.Watch(hi.Get, func(i, _ int) { list.ScrollTo(max(i, 0), 0) })
}

func modelSelectorIndex(models []ModelOption, id string) int {
	first := -1
	for i, m := range models {
		if m.Unavailable != "" {
			continue
		}
		if first < 0 {
			first = i
		}
		if m.ID == id {
			return i
		}
	}
	return first
}

// modelSelectorRow shows a model's name, tags, context and unavailability.
func modelSelectorRow(m ModelOption) {
	k := core.Tokens()
	u := core.Density().Unit()
	small := core.FontSize(theme.CaptionSize)
	ui.Column().Style(s.Gap(u), s.Grow(1), s.MinWidth(0)).Children(func() {
		ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
			ui.Text(m.Name).Style(s.FontWeight(600), s.SingleLine(true))
			if m.ContextTokens > 0 {
				ui.Text(fmt.Sprintf(core.Msg("model_selector.context"), modelSelectorTokens(m.ContextTokens))).
					Style(s.FontSize(small), s.TextColor(k.TextMuted), s.FontFeatures("tnum"), s.SingleLine(true))
			}
		})
		if len(m.Capabilities) > 0 {
			ui.Row().Style(s.Gap(u), s.Wrap(true)).Children(func() {
				for _, tag := range m.Capabilities {
					ui.Text(tag).Style(s.FontSize(small), s.Padding(0, u*1.5), s.Radius(theme.ControlRadius),
						s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border), s.TextColor(k.AccentText), s.SingleLine(true))
				}
			})
		}
		if m.Unavailable != "" {
			ui.Text(m.Unavailable).Style(s.FontSize(small), s.TextColor(k.TextMuted), s.Italic(true))
		}
	})
}

func modelSelectorFind(models []ModelOption, id string) (ModelOption, bool) {
	for _, m := range models {
		if m.ID == id {
			return m, true
		}
	}
	return ModelOption{}, false
}

// modelSelectorTokens writes a token count as 8K, 200K or 1M.
func modelSelectorTokens(n int) string {
	switch {
	case n >= 1_000_000 && n%100_000 == 0:
		return strconv.FormatFloat(float64(n)/1e6, 'f', -1, 64) + "M"
	case n >= 1000:
		return strconv.Itoa(n/1000) + "K"
	}
	return strconv.Itoa(n)
}
