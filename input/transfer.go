package input

import (
	"cmp"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// TransferItem is one entry of a Transfer; ID must be unique and stable.
type TransferItem struct {
	ID       string
	Label    string
	Disabled bool
}

// TransferOptions configure a Transfer.
type TransferOptions struct {
	// SourceTitle and TargetTitle replace the built-in "Available" and "Chosen".
	SourceTitle, TargetTitle string
	// Height of each list in DIPs; 240 when zero.
	Height float32
}

// transfer is the state both sides of a Transfer share.
type transfer struct {
	byID *ui.Memo[map[string]TransferItem]
	// checked are the items to move.
	checked *ui.Set[string]
}

// Transfer moves items between a source list and target, the chosen IDs in order; OnChange hears each move.
func Transfer[V ui.ListValue[TransferItem]](target *ui.Signal[[]string], items V, opts TransferOptions) ui.Element {
	if target == nil {
		panic("mujica: Transfer requires non-nil value signal")
	}
	list := core.List[TransferItem](items)
	if list == nil {
		panic("mujica: Transfer requires non-nil items")
	}
	t := &transfer{checked: ui.NewSet[string](), byID: ui.NewMemoFunc(func() map[string]TransferItem { return transferByID(list()) }, nil)}
	// A check goes for good as its item goes or turns off.
	ui.WatchFunc(t.byID.Get, func(of, _ map[string]TransferItem) {
		for _, id := range t.checked.PeekKeys() {
			if it, ok := of[id]; !ok || it.Disabled {
				t.checked.Delete(id)
			}
		}
	}, nil)
	source := ui.NewMemoFunc(func() []TransferItem {
		return slices.DeleteFunc(slices.Clone(list()), func(it TransferItem) bool { return slices.Contains(target.Get(), it.ID) })
	}, nil)
	chosen := ui.NewMemoFunc(func() []TransferItem {
		of, ids := t.byID.Get(), target.Get()
		all := make([]TransferItem, len(ids))
		for i, id := range ids {
			it, ok := of[id]
			if !ok {
				panic(fmt.Sprintf("mujica: Transfer target ID %q is not an item", id))
			}
			all[i] = it
		}
		return all
	}, nil)
	d := core.Density()
	root := ui.Row().Style(s.Gap(d.Unit() * 3))
	move := func(from []TransferItem, right bool) {
		var ids []string
		for _, it := range from {
			if t.checked.PeekHas(it.ID) && !it.Disabled {
				ids = append(ids, it.ID)
				t.checked.Delete(it.ID)
			}
		}
		if len(ids) == 0 {
			return
		}
		if right {
			target.Set(append(slices.Clone(target.Peek()), ids...))
		} else {
			target.Set(slices.DeleteFunc(slices.Clone(target.Peek()), func(id string) bool { return slices.Contains(ids, id) }))
		}
		slog.Debug("mujica: transfer moved", "count", len(ids), "right", right)
		root.SetChanged()
	}
	button := func(icon, to string, from *ui.Memo[[]TransferItem], right bool) {
		svg := icons.Must(icon)
		Button("", func() { move(from.Peek(), right) }, ButtonOptions{
			Variant: func() ButtonVariant { return Secondary }, Icon: func() *ui.SVG { return svg },
			Label: fmt.Sprintf(core.Msg("transfer.to"), to),
		}).Disabled(func() bool { return t.count(from.Get()) == 0 })
	}
	height := cmp.Or(opts.Height, 240)
	from, to := cmp.Or(opts.SourceTitle, core.Msg("transfer.source")), cmp.Or(opts.TargetTitle, core.Msg("transfer.target"))
	return root.Children(func() {
		t.panel(from, source, height)
		ui.Column().Style(s.Gap(d.Unit() * 2)).Children(func() {
			button("chevron-right", to, source, true)
			button("chevron-left", from, chosen, false)
		})
		t.panel(to, chosen, height)
	})
}

// transferByID finds the items and checks their IDs.
func transferByID(items []TransferItem) map[string]TransferItem {
	of := make(map[string]TransferItem, len(items))
	for _, it := range items {
		if _, dup := of[it.ID]; dup || it.ID == "" {
			panic(fmt.Sprintf("mujica: Transfer item ID %q is empty or repeated", it.ID))
		}
		of[it.ID] = it
	}
	return of
}

// count counts the checked items that can move.
func (t *transfer) count(items []TransferItem) int {
	n := 0
	for _, it := range items {
		if t.checked.Has(it.ID) && !it.Disabled {
			n++
		}
	}
	return n
}

// panel is one side: header with select-all, search, and the list.
func (t *transfer) panel(title string, items *ui.Memo[[]TransferItem], height float32) {
	k, d := core.Tokens(), core.Density()
	query := ui.NewSignal("")
	needle := func() string { return strings.ToLower(strings.TrimSpace(query.Get())) }
	shown := ui.NewMemoFunc(func() []TransferItem {
		q := needle()
		return slices.DeleteFunc(slices.Clone(items.Get()), func(it TransferItem) bool { return !strings.Contains(strings.ToLower(it.Label), q) })
	}, nil)
	ui.Column().Style(s.Width(240), s.Radius(theme.CardRadius), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border)).Children(func() {
		ui.Row().Style(s.Gap(d.Unit()*2), s.MinHeight(d.ControlHeight()), s.Padding(0, d.Unit()*3, 0, d.Unit()*3-(theme.MinHitSize-16)/2),
			s.BorderWidth(0, 0, theme.BorderWidth, 0), s.BorderColor(k.Border)).Children(func() {
			t.all(title, shown)
			ui.Text(title).Style(s.Font(theme.SerifFont), s.FontWeight(600), s.TextColor(k.Text), s.Grow(1))
			ui.Text(func() string { return fmt.Sprintf("%d / %d", t.count(shown.Get()), len(items.Get())) }).
				Style(s.TextColor(k.TextMuted), s.FontSize(core.FontSize(theme.CaptionSize)), s.FontFeatures("tnum"))
		})
		ui.Box().Style(s.Padding(d.Unit() * 2)).Children(func() {
			InputGroup(query, InputGroupOptions{Placeholder: core.Msg("transfer.search"), Label: fmt.Sprintf(core.Msg("transfer.search_in"), title)})
		})
		ui.ScrollView().Style(s.Height(height), s.Padding(0, d.Unit(), d.Unit(), d.Unit())).FocusGroup(ui.Vertical).Role(ui.RoleList).Label(title).Children(func() {
			ui.Show(func() bool { return len(shown.Get()) == 0 }, func() {
				ui.Text(func() string {
					if needle() != "" {
						return core.Msg("transfer.no_match")
					}
					return core.Msg("transfer.empty")
				}).Style(s.TextColor(k.TextMuted), s.Padding(d.Unit()*3), s.TextAlign(s.Center), s.Width(s.Fill))
			})
			// By ID, so that a changed label keeps the focus.
			ui.For(func() []string {
				ids := make([]string, len(shown.Get()))
				for i, it := range shown.Get() {
					ids[i] = it.ID
				}
				return ids
			}, func(id string) string { return id }, t.row)
		})
	})
}

// all is the box that checks and clears every enabled item shown.
func (t *transfer) all(title string, shown *ui.Memo[[]TransferItem]) {
	checked := func() int { return t.count(shown.Get()) }
	enabled := func() int {
		n := 0
		for _, it := range shown.Get() {
			if !it.Disabled {
				n++
			}
		}
		return n
	}
	full := func() bool { return checked() > 0 && checked() == enabled() }
	mixed := func() bool { return checked() > 0 && !full() }
	transferCheck(full, mixed, func() {
		on := !full()
		for _, it := range shown.Peek() {
			if !it.Disabled {
				t.checked.Set(it.ID, on)
			}
		}
	}).Style(s.Size(s.Length(theme.MinHitSize), s.Length(theme.MinHitSize)), s.Justify(s.Center)).
		Label(fmt.Sprintf(core.Msg("transfer.all"), title)).
		Description(func() string { return transferPartial(checked(), enabled()) }).
		Disabled(func() bool { return enabled() == 0 })
}

// row is one item with its check box.
func (t *transfer) row(id string) {
	d := core.Density()
	it := func() TransferItem { return t.byID.Get()[id] }
	on := func() bool { return t.checked.Has(id) }
	transferCheck(on, nil, func() { t.checked.Toggle(id) }).
		Style(s.Gap(d.Unit()*2), s.MinHeight(max(d.ControlHeight()-d.Unit(), theme.MinHitSize)), s.Padding(0, d.Unit()*2),
			s.Width(s.Fill), s.Justify(s.Start), s.Hover(s.Background(s.Palette.SurfaceHover)),
			s.When(on, s.Background(s.Palette.Selection), s.Hover(s.Background(s.Palette.Selection)))).
		Disabled(func() bool { return it().Disabled }).
		Children(func() {
			ui.Text(func() string { return it().Label }).Style(s.SingleLine(true), s.MinWidth(0))
		})
}

// transferPartial describes a select-all box that is neither clear nor full.
func transferPartial(checked, enabled int) string {
	if checked == 0 || checked == enabled {
		return ""
	}
	return fmt.Sprintf(core.Msg("transfer.partial"), checked, enabled)
}

// transferCheck is a check box for a state kept elsewhere, with its square inside; a nil mixed is never.
func transferCheck(on, mixed func() bool, onClick func()) ui.Element {
	k, partly := core.Tokens(), optional(mixed)
	check, minus := icons.Must("check"), icons.Must("minus")
	marked := func() bool { return on() || partly() }
	box := ui.ButtonBase().Role(ui.RoleCheckBox).Checked(on).AccessMixed(partly).OnClick(onClick).Style(s.Radius(theme.ControlRadius))
	return box.Children(func() {
		ui.Box().Role(ui.RoleNone).Style(s.Size(16, 16), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(theme.ControlRadius),
			s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.ControlBorder),
			s.When(marked, s.Background(k.Accent), s.TextColor(k.OnAccent), s.BorderWidth(0))).Children(func() {
			iconOf(func() *ui.SVG {
				switch {
				case on():
					return check
				case partly():
					return minus
				}
				return nil
			}, 12)
		})
	})
}
