package layout

import (
	"fmt"
	"log/slog"
	"maps"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// StatusItemTone colors a status item's text and icon. The zero value is muted text.
type StatusItemTone int

const (
	StatusItemNeutral StatusItemTone = iota
	StatusItemSuccess
	StatusItemWarning
	StatusItemDanger
	StatusItemInfo
)

// StatusItem is one entry of a StatusBar.
type StatusItem struct {
	// ID is the item's stable key and the value OnAction gets.
	ID   string
	Text string
	Icon *ui.SVG
	Tone StatusItemTone
	// ShowProgress draws a short bar filled to Progress, from 0 to 1.
	ShowProgress bool
	Progress     float32
	// Action makes the item a button.
	Action bool
	// Label names an item without Text for assistive technology.
	Label string
	// Secondary items hide first, last first, when the bar is too narrow.
	Secondary bool
}

// StatusBarOptions configure a StatusBar.
type StatusBarOptions struct {
	// Left and Right follow; nil shows none.
	Left, Right func() []StatusItem
	// OnAction runs as the user takes the action item id.
	OnAction func(id string)
}

const (
	statusBarProgressWidth float32 = 64
	statusBarIcon          float32 = 16
)

// statusItems are the items of both groups, checked, and the IDs of those that are folded.
type statusItems struct {
	left, right []StatusItem
	byID        map[string]StatusItem
	hidden      map[string]bool
}

func (a statusItems) all() []StatusItem {
	return append(append([]StatusItem{}, a.left...), a.right...)
}

// statusKey is what an item is made for; the rest it reads by ID.
type statusKey struct {
	id     string
	action bool
}

// statusBar holds what the parts of a StatusBar share.
type statusBar struct {
	items *ui.Memo[statusItems]
	open  *ui.Signal[bool]
	act   func(id string)
	// focused is the bar item that has the focus, or empty.
	focused string
	// folded is that item once it folded, until the "+N" button takes the focus.
	folded string
	// width measures a caption.
	width func(text string) float32
	unit  float32
}

// StatusBar is a window's bottom strip with left and right groups of status items.
func StatusBar(opts StatusBarOptions) ui.Element {
	k, d, c := core.Tokens(), core.Density(), ui.Current()
	u, caption := d.Unit(), s.FontSize(core.FontSize(theme.CaptionSize))
	e := ui.Row().Style(s.MinHeight(max(theme.MinHitSize, d.ControlHeight()-8)), s.NoShrink(true), s.PaddingX(u*2), s.Gap(u*2),
		s.Background(k.Surface), s.BorderWidth(theme.BorderWidth, 0, 0, 0), s.BorderColor(k.Border)).
		Label(core.Msg("status_bar.label"))
	b := &statusBar{open: ui.NewSignal(false), unit: u, width: func(text string) float32 { return c.ShapeText(text, caption, 0).Width }}
	b.act = func(id string) {
		b.open.Set(false)
		slog.Debug("mujica: status_bar clicked", "id", id)
		if opts.OnAction != nil {
			opts.OnAction(id)
		}
	}
	room := ui.NewSignal(float32(0))
	b.items = ui.NewMemoFunc(func() statusItems {
		a := statusItems{byID: map[string]StatusItem{}}
		if opts.Left != nil {
			a.left = opts.Left()
		}
		if opts.Right != nil {
			a.right = opts.Right()
		}
		statusBarCheck(a.all())
		for _, it := range a.all() {
			a.byID[it.ID] = it
		}
		a.hidden = b.hide(a, room.Get()-u*4)
		return a
	}, nil)
	// A remake gives the focus back after its first layout, so nothing folds before that.
	size := e.Size()
	ui.Watch(func() float32 { return size.Get().Width }, func(w, _ float32) { room.Set(w) })
	hidden := func() map[string]bool { return b.items.Get().hidden }
	// Made before the items: it runs while a folding one still has the focus.
	ui.WatchFunc(hidden, func(hidden, _ map[string]bool) {
		if len(hidden) == 0 {
			b.open.Set(false)
		}
		if hidden[b.focused] {
			b.folded = b.focused
		}
	}, maps.Equal)
	return e.Children(func() {
		ui.Box().Style(s.Position(s.Absolute), s.Insets(0)).Placer(statusBarRoom{room})
		b.group(func(a statusItems) []StatusItem { return a.left })
		ui.Spacer()
		ui.Show(func() bool { return len(hidden()) > 0 }, func() {
			more := b.more()
			ui.Effect(func() {
				if hidden(); b.folded != "" {
					more.AutoFocus()
					slog.Debug("mujica: status_bar focus folded", "id", b.folded)
					b.folded = ""
				}
			})
		})
		b.group(func(a statusItems) []StatusItem { return a.right })
	})
}

// statusBarRoom tells a later width of the bar as it is laid out, so that items fold before they are painted.
type statusBarRoom struct{ width *ui.Signal[float32] }

func (r statusBarRoom) ContentSize() (w, h float32) { return 0, 0 }

func (r statusBarRoom) Place(w, _ float32) {
	if r.width.Peek() > 0 {
		r.width.Set(w)
	}
}

// group shows the items of list that are not folded.
func (b *statusBar) group(list func(statusItems) []StatusItem) {
	line := s.Rule{Width: theme.BorderWidth, Color: core.Tokens().Border}
	ui.Row().Style(s.Gap(b.unit*2), s.NoShrink(true)).Dividers(line).Children(func() {
		b.rows(list, false, func(key statusKey) {
			b.item(key).OnFocus(func(on bool) {
				if on {
					b.focused = key.id
				} else if b.focused == key.id {
					b.focused = ""
				}
			})
		})
	})
}

// rows makes a row for each item of list that is folded, or is not.
func (b *statusBar) rows(list func(statusItems) []StatusItem, folded bool, row func(statusKey)) {
	ui.For(func() []statusKey {
		var keys []statusKey
		a := b.items.Get()
		for _, it := range list(a) {
			if a.hidden[it.ID] == folded {
				keys = append(keys, statusKey{it.ID, it.Action})
			}
		}
		return keys
	}, func(k statusKey) string { return k.id }, row)
}

// more is the "+N" button that opens the hidden items.
func (b *statusBar) more() ui.Element {
	n := func() int { return len(b.items.Get().hidden) }
	text := core.Msg("status_bar.hidden")
	e := ui.ButtonBase().Style(statusBarButton, s.PaddingX(b.unit), s.TextColor(s.Palette.Text)).
		Label(func() string { return fmt.Sprintf(text, n()) }).
		OnClick(func() {
			b.open.Set(!b.open.Peek())
			slog.Debug("mujica: status_bar hidden items", "open", b.open.Peek())
		}).
		Children(func() {
			ui.Text(func() string { return statusBarCount(n()) }).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.SingleLine(true))
		})
	look := s.Of(core.OverlayStyle(), s.Padding(b.unit), s.Gap(b.unit), s.Align(s.Stretch))
	core.CloseBlocked(e, b.open, nil, func() {
		ui.PopoverBase(e, b.open, func(panel ui.Element) {
			panel.Style(look)
			b.rows(statusItems.all, true, func(key statusKey) { b.item(key) })
		}, ui.Placement{Offset: b.unit})
	})
	return e
}

func statusBarCount(n int) string { return fmt.Sprintf("+%d", n) }

func statusBarCheck(items []StatusItem) {
	seen := map[string]bool{}
	for _, it := range items {
		switch {
		case it.ID == "":
			panic("mujica: StatusItem needs an ID")
		case seen[it.ID]:
			panic("mujica: duplicate StatusItem ID " + it.ID)
		case !(it.Progress >= 0 && it.Progress <= 1):
			panic("mujica: StatusItem Progress must be within 0 and 1")
		case it.Text == "" && it.Label == "":
			panic("mujica: StatusItem " + it.ID + " needs Text or Label")
		case it.Tone < StatusItemNeutral || it.Tone > StatusItemInfo:
			panic("mujica: invalid StatusItemTone")
		}
		seen[it.ID] = true
	}
}

// hide returns the secondary items to hide, last first, so the rest fit in room DIPs.
func (b *statusBar) hide(a statusItems, room float32) map[string]bool {
	hidden := map[string]bool{}
	if room <= 0 {
		// Not laid out yet: show all; the size follows.
		return hidden
	}
	gap := b.unit * 2
	group := func(items []StatusItem) float32 {
		var w float32
		n := 0
		for _, it := range items {
			if !hidden[it.ID] {
				w += b.itemWidth(it)
				n++
			}
		}
		return w + gap*float32(max(n-1, 0))
	}
	// The bar's children: left group, spacer, the "+N" button when shown, right group.
	need := func() float32 {
		w := group(a.left) + group(a.right) + 2*gap
		if len(hidden) > 0 {
			w += max(theme.MinHitSize, b.width(statusBarCount(len(hidden)))+2*b.unit) + gap
		}
		return w
	}
	all := a.all()
	for i := len(all) - 1; i >= 0 && need() > room; i-- {
		if all[i].Secondary {
			hidden[all[i].ID] = true
		}
	}
	return hidden
}

// itemWidth is the width an item takes, as item lays it out.
func (b *statusBar) itemWidth(it StatusItem) float32 {
	var parts []float32
	if it.Icon != nil {
		parts = append(parts, statusBarIcon)
	}
	if it.Text != "" {
		parts = append(parts, b.width(it.Text))
	}
	if it.ShowProgress {
		parts = append(parts, statusBarProgressWidth)
	}
	w := 2 * b.unit
	for i, p := range parts {
		w += p
		if i > 0 {
			w += b.unit
		}
	}
	if it.Action {
		w = max(w, theme.MinHitSize)
	}
	return w
}

// statusBarButton is the look of the bar's buttons.
var statusBarButton = s.Of(
	s.MinHeight(theme.MinHitSize), s.MinWidth(theme.MinHitSize), s.Radius(theme.ControlRadius),
	s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Background(s.Palette.Selection)))

// item builds one item, which follows the item of its ID.
func (b *statusBar) item(key statusKey) ui.Element {
	it := func() StatusItem { return b.items.Get().byID[key.id] }
	k := core.Tokens()
	color := func() s.Color {
		switch it().Tone {
		case StatusItemSuccess:
			return k.Success
		case StatusItemWarning:
			return k.Warning
		case StatusItemDanger:
			return k.Danger
		case StatusItemInfo:
			return k.Info
		}
		if key.action {
			return k.Text
		}
		return k.TextMuted
	}
	var e ui.Element
	if key.action {
		e = ui.ButtonBase().Style(statusBarButton).OnClick(func() { b.act(key.id) })
	} else {
		e = ui.Row().Style(s.MinHeight(theme.MinHitSize))
	}
	e.Style(s.PaddingX(b.unit), s.Gap(b.unit), s.TextColor(color), s.NoShrink(true)).Label(func() string { return it().Label })
	return e.Children(func() {
		ui.Show(func() bool { return it().Icon != nil }, func() {
			ui.Icon(func() *ui.SVG { return it().Icon }).Style(s.Size(s.Length(statusBarIcon)))
		})
		ui.Show(func() bool { return it().Text != "" }, func() {
			ui.Text(func() string { return it().Text }).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.SingleLine(true))
		})
		ui.Show(func() bool { return it().ShowProgress }, func() { statusBarProgress(it) })
	})
}

func statusBarProgress(it func() StatusItem) {
	k := core.Tokens()
	v := ui.NewMemo(func() float32 { return it().Progress })
	e := ui.Box().Style(s.Size(s.Length(statusBarProgressWidth), 4), s.NoShrink(true)).Role(ui.RoleProgress).
		Label(func() string {
			if it := it(); it.Label == "" {
				return it.Text
			}
			return it().Label
		}).
		Range(0, 1, func() float64 { return float64(v.Get()) }).
		Value(func() string { return fmt.Sprintf("%.0f%%", v.Get()*100) })
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, k.Border, 2)
		if v := v.Peek(); v > 0 {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(r.W*v, r.H), H: r.H}, k.AccentText, 2)
		}
	})
	ui.Effect(func() {
		v.Get()
		e.Repaint()
	})
}
