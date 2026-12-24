package chart

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// IndicatorSelector searches, adds, removes, and configures chart indicators.
func IndicatorSelector(overlays *ui.Signal[[]IndicatorOverlay], panes *ui.Signal[IndicatorPanes]) ui.Element {
	if overlays == nil || panes == nil {
		panic("mujica: IndicatorSelector needs overlays and panes")
	}
	k, u := core.Tokens(), core.Density().Unit()
	height := core.Density().ControlHeight()
	caption := core.FontSize(theme.CaptionSize)
	open, query := ui.NewSignal(false), ui.NewSignal("")
	words := indicatorWords{core.Msg("indicator_selector.title"), core.Msg("indicator_selector.search"), core.Msg("indicator_selector.available"),
		core.Msg("indicator_selector.pane"), core.Msg("indicator_selector.overlay"), core.Msg("indicator_selector.add"), core.Msg("indicator_selector.add_named"),
		core.Msg("indicator_selector.none"), core.Msg("indicator_selector.active"), core.Msg("indicator_pane.remove")}
	button := core.Msg("indicator_selector.button")
	count := func() int { return len(overlays.Get()) + len(panes.Get().Panes) }
	box := ui.Row()
	muted := s.Of(s.FontSize(caption), s.TextColor(k.TextMuted))
	return box.Children(func() {
		trigger := input.Button(func() string { return fmt.Sprintf(button, count()) }, func() { open.Set(!open.Peek()) },
			input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }, Icon: func() *ui.SVG { return icons.Must("plus") }})
		popover := func(content func()) {
			overlay.Popover(trigger, open, overlay.PopoverOptions{Title: func() string { return words.title }, Width: 340}, content)
		}
		content := func() {
			input.TextInput(query, input.TextInputOptions{Placeholder: words.search, Label: words.search, Clearable: true})
			ui.Text(words.available).Style(muted, s.Margin(u, 0, 0, 0))
			found := func() []IndicatorKind {
				q := strings.ToLower(strings.TrimSpace(query.Get()))
				var out []IndicatorKind
				for kind := IndicatorMA; kind <= IndicatorOBV; kind++ {
					if strings.Contains(strings.ToLower(kind.String()), q) {
						out = append(out, kind)
					}
				}
				return out
			}
			ui.For(found, func(kind IndicatorKind) IndicatorKind { return kind }, func(kind IndicatorKind) {
				name, info := kind.String(), indicatorInfo[kind]
				ui.Row().Style(s.Align(s.Center), s.Gap(u*2), s.MinHeight(height)).Children(func() {
					ui.Text(name).Style(s.FontWeight(600), s.Width(56))
					where := words.pane
					if info.overlay {
						where = words.overlay
					}
					ui.Text(where).Style(muted, s.Grow(1))
					input.Button(words.add, func() {
						if info.overlay {
							overlays.Set(append(slices.Clone(overlays.Peek()), IndicatorOverlay{Kind: kind, Params: kind.DefaultParams()}))
						} else {
							next := panes.Peek()
							next.Panes = append(slices.Clone(next.Panes), IndicatorPaneSpec{Kind: kind, Params: kind.DefaultParams()})
							panes.Set(next)
						}
						slog.Debug("mujica: indicator_selector add", "kind", name)
						box.SetChanged()
					}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Ghost }, Label: fmt.Sprintf(words.addNamed, name)})
				})
			})
			ui.Show(func() bool { return len(found()) == 0 }, func() { ui.Text(words.none).Style(s.TextColor(k.TextMuted)) })
			ui.Show(func() bool { return count() > 0 }, func() {
				ui.Text(words.active).Style(muted, s.Margin(u*2, 0, 0, 0))
				indicatorSelectorOverlays(box, overlays, words.remove, u)
				indicatorSelectorPanes(box, panes, words.remove, u)
			})
		}
		core.CloseBlocked(trigger, open, nil, func() { popover(content) })
	})
}

type indicatorWords struct{ title, search, available, pane, overlay, add, addNamed, none, active, remove string }

// indicatorKeys names each indicator by kind and its place among its kind.
func indicatorKeys(kinds []IndicatorKind) []string {
	seen := map[IndicatorKind]int{}
	out := make([]string, len(kinds))
	for i, k := range kinds {
		out[i] = fmt.Sprintf("%s#%d", k, seen[k])
		seen[k]++
	}
	return out
}

func indicatorSelectorOverlays(box ui.Element, overlays *ui.Signal[[]IndicatorOverlay], remove string, u float32) {
	keys := func() []string {
		var kinds []IndicatorKind
		for _, o := range overlays.Get() {
			kinds = append(kinds, o.Kind)
		}
		return indicatorKeys(kinds)
	}
	ui.For(keys, func(key string) string { return key }, func(key string) {
		at := func() int { return slices.Index(ui.Untrack(keys), key) }
		o := ui.Untrack(overlays.Get)[at()]
		indicatorSelectorActive(box, u, remove, o.Kind, func() []float64 {
			if i := slices.Index(keys(), key); i >= 0 {
				return overlays.Get()[i].Params
			}
			return o.Params
		}, func(p []float64) {
			next := slices.Clone(overlays.Peek())
			next[at()].Params = p
			overlays.Set(next)
		}, func() {
			i := at()
			overlays.Set(slices.Delete(slices.Clone(overlays.Peek()), i, i+1))
		})
	})
}

func indicatorSelectorPanes(box ui.Element, panes *ui.Signal[IndicatorPanes], remove string, u float32) {
	keys := func() []string {
		var kinds []IndicatorKind
		for _, p := range panes.Get().Panes {
			kinds = append(kinds, p.Kind)
		}
		return indicatorKeys(kinds)
	}
	ui.For(keys, func(key string) string { return key }, func(key string) {
		at := func() int { return slices.Index(ui.Untrack(keys), key) }
		spec := ui.Untrack(panes.Get).Panes[at()]
		edit := func(f func(list []IndicatorPaneSpec, i int) []IndicatorPaneSpec) {
			next, i := panes.Peek(), at()
			next.Panes = f(slices.Clone(next.Panes), i)
			panes.Set(next)
		}
		indicatorSelectorActive(box, u, remove, spec.Kind, func() []float64 {
			if i := slices.Index(keys(), key); i >= 0 {
				return panes.Get().Panes[i].Params
			}
			return spec.Params
		}, func(p []float64) {
			edit(func(list []IndicatorPaneSpec, i int) []IndicatorPaneSpec { list[i].Params = p; return list })
		}, func() {
			edit(func(list []IndicatorPaneSpec, i int) []IndicatorPaneSpec { return slices.Delete(list, i, i+1) })
		})
	})
}

// indicatorSelectorActive edits the parameters of one indicator and removes it.
func indicatorSelectorActive(box ui.Element, u float32, remove string, kind IndicatorKind, params func() []float64, set func([]float64), drop func()) {
	ui.Row().Style(s.Align(s.Center), s.Gap(u*2), s.Wrap(true)).Children(func() {
		ui.Text(kind.String()).Style(s.FontWeight(600), s.Width(56))
		if len(kind.DefaultParams()) > 0 {
			own := ui.NewSignalFunc(ui.Untrack(params), slices.Equal[[]float64])
			ui.Watch(func() string { return fmt.Sprint(params()) }, func(string, string) { own.Set(ui.Untrack(params)) })
			field := IndicatorParamsField(kind, own)
			field.OnChange(func() {
				set(own.Peek())
				box.SetChanged()
			})
		}
		ui.Spacer()
		core.IconAction(icons.Must("x"), func() string { return fmt.Sprintf(remove, indicatorName(kind, indicatorParams(kind, params()))) }, func() {
			slog.Debug("mujica: indicator_selector remove", "kind", kind)
			drop()
			box.SetChanged()
		})
	})
}
