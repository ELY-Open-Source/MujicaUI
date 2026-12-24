package input

import (
	"cmp"
	"log/slog"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// CascaderNode is one choice at a level of a Cascader; Value is unique there.
type CascaderNode struct {
	Value, Label string
	// Leaf marks a node without children.
	Leaf     bool
	Disabled bool
}

// CascaderStatus is how far the caller got loading a level. The zero value is loaded.
type CascaderStatus int

const (
	CascaderLoaded CascaderStatus = iota
	// CascaderIdle asks the Cascader to call Load for the level.
	CascaderIdle
	CascaderLoading
	CascaderFailed
)

// CascaderLevel is what the caller knows of the children under a path.
type CascaderLevel struct {
	Nodes  []CascaderNode
	Status CascaderStatus
	// Err explains a failed load; it shows beside the retry button.
	Err error
}

// CascaderOptions configure a Cascader. Level is required.
type CascaderOptions struct {
	// Level returns the children under path and follows the signals it reads; the empty path is the roots.
	Level func(path []string) CascaderLevel
	// Load fetches the children under path while Idle and on retry; it marks the level Loading.
	Load func(path []string)
	// AnyLevel lets branches be chosen too; by default only leaves are.
	AnyLevel bool
	// Placeholder shows while nothing is chosen; empty uses "Select…".
	Placeholder string
	// Label names the field for assistive technology.
	Label string
}

// cascader is what the field, the columns and the rows of one Cascader share.
type cascader struct {
	c    *ui.Context
	name string
	path *ui.Signal[[]string]
	opts CascaderOptions
	open *ui.Signal[bool]
	// active is the open path in the popup.
	active *ui.Signal[[]string]
	// want is the ID of the row that takes the focus once it is there, or cascaderFirst of a column's.
	want      *ui.Signal[string]
	requested map[string]bool
	root      ui.Element
}

// cascaderID is a path as one key; the roots' is empty.
func cascaderID(path []string) string {
	id := ""
	for _, v := range path {
		id += "\x00" + v
	}
	return id
}

// cascaderFirst stands for the first enabled row of the column under path.
func cascaderFirst(path []string) string { return cascaderID(path) + "\x01" }

// Cascader chooses a path through levels the caller supplies, loading children on demand.
func Cascader(path *ui.Signal[[]string], opts CascaderOptions) ui.Element {
	if opts.Level == nil {
		panic("mujica: Cascader needs Level")
	}
	name := titled("Cascader", opts.Label)
	if path == nil {
		panic(name + " requires non-nil value signal")
	}
	root := ui.ButtonBase().Role(ui.RolePopUpButton)
	if opts.Label != "" {
		root.Label(opts.Label)
	}
	a := &cascader{c: ui.Current(), name: name, path: path, opts: opts, open: ui.NewSignal(false), root: root,
		active: ui.NewSignalFunc([]string(nil), slices.Equal), want: ui.NewSignal(""), requested: map[string]bool{}}
	toggle := func() {
		if !a.open.Peek() {
			at := path.Peek()
			a.active.Set(slices.Clone(at))
			a.want.Set(cascaderID(at))
			if len(at) == 0 {
				a.want.Set(cascaderFirst(nil))
			}
		}
		a.open.Set(!a.open.Peek())
	}
	root.OnClick(toggle).OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 || k.Key != ui.KeyDown || a.open.Peek() {
			return false
		}
		toggle()
		return true
	})
	placeholder := cmp.Or(opts.Placeholder, core.Msg("select.placeholder"))
	empty := func() bool { return len(path.Get()) == 0 }
	SelectField(root, a.open.Get, func() {
		ui.Text(func() string {
			if empty() {
				return placeholder
			}
			return cascaderLabels(opts, path.Get())
		}).Style(s.SingleLine(true), s.Grow(1), s.Shrink(1), s.When(empty, s.TextColor(s.Palette.TextMuted)))
	})
	core.CloseBlocked(root, a.open, nil, func() {
		ui.PopoverBase(root, a.open, func(panel ui.Element) {
			SelectPanel(panel, cmp.Or(opts.Label, placeholder)).Style(s.Padding(0))
			ui.Row().Style(s.Align(s.Stretch)).Dividers(s.Rule{Width: theme.BorderWidth, Color: core.Tokens().Border}).Children(func() {
				ui.For(a.columns, func(id string) string { return id }, func(id string) { a.column(panel, id) })
			})
		}, ui.Placement{Offset: 4})
	})
	return root
}

// cascaderLabels writes the full path of labels, as "Europe / France / Paris".
func cascaderLabels(opts CascaderOptions, path []string) string {
	labels := make([]string, len(path))
	for i, v := range path {
		labels[i] = v
		for _, n := range opts.Level(path[:i]).Nodes {
			if n.Value == v {
				labels[i] = n.Label
			}
		}
	}
	return strings.Join(labels, " / ")
}

// columns are the IDs of the paths whose children show, down the open path as far as it is loaded.
func (a *cascader) columns() []string {
	ids, active := []string{""}, a.active.Get()
	for i, v := range active {
		lv := a.opts.Level(slices.Clone(active[:i]))
		if lv.Status != CascaderLoaded || !slices.ContainsFunc(lv.Nodes, func(n CascaderNode) bool { return n.Value == v && !n.Leaf }) {
			break
		}
		ids = append(ids, cascaderID(active[:i+1]))
	}
	return ids
}

// column shows the children under the path of id, or how far their load is.
func (a *cascader) column(panel ui.Element, id string) {
	prefix := strings.Split(id, "\x00")[1:]
	lv := ui.NewMemoFunc(func() CascaderLevel { return a.opts.Level(slices.Clone(prefix)) }, nil)
	ui.Watch(func() CascaderStatus { return lv.Get().Status }, func(now, _ CascaderStatus) {
		if now != CascaderIdle {
			delete(a.requested, id)
			return
		}
		if a.requested[id] {
			return
		}
		if a.opts.Load == nil {
			panic("mujica: Cascader level is Idle but Load is nil")
		}
		a.requested[id] = true
		slog.Debug("mujica: cascader load", "path", prefix)
		a.opts.Load(slices.Clone(prefix))
	})
	// A row or button that goes or turns off drops the focus.
	ui.WatchFunc(lv.Get, func(_, _ CascaderLevel) {
		a.c.Post(func() {
			if panel.Valid() && !a.c.FocusInOverlay() {
				panel.Focus()
			}
		})
	}, nil)
	const list, loading, failed, empty = 0, 1, 2, 3
	shape := func() int {
		switch now := lv.Get(); {
		case now.Status == CascaderIdle || now.Status == CascaderLoading:
			return loading
		case now.Status == CascaderFailed:
			return failed
		case len(now.Nodes) == 0:
			return empty
		}
		return list
	}
	ui.Column().Style(s.Width(180)).FocusGroup(ui.Vertical).Children(func() {
		ui.DynamicOn(shape, func(now int) {
			switch now {
			case loading:
				ui.Row().Style(s.Gap(8), s.Padding(8)).Role(ui.RoleStatus).Children(func() {
					core.Spinner(core.SpinnerOptions{})
					ui.Text(core.Msg("cascader.loading")).Style(s.TextColor(s.Palette.TextMuted))
				})
			case failed:
				a.failed(prefix, lv)
			case empty:
				SelectNote(core.Msg("cascader.empty"))
			default:
				a.rows(prefix, lv)
			}
		})
	})
}

// failed tells why a load failed and offers another.
func (a *cascader) failed(prefix []string, lv *ui.Memo[CascaderLevel]) {
	again := icons.Must("refresh-cw")
	ui.Column().Style(s.Gap(8), s.Padding(8), s.Align(s.Start)).Children(func() {
		ui.Text(func() string {
			text := core.Msg("cascader.failed")
			if err := lv.Get().Err; err != nil {
				text += ": " + err.Error()
			}
			return text
		}).Style(s.TextColor(s.Palette.Danger))
		Button(core.Msg("cascader.retry"), func() {
			slog.Debug("mujica: cascader retry", "path", prefix)
			a.opts.Load(slices.Clone(prefix))
		}, ButtonOptions{Variant: func() ButtonVariant { return Secondary }, Icon: func() *ui.SVG { return again }})
	})
}

// rows lists the loaded children under prefix.
func (a *cascader) rows(prefix []string, lv *ui.Memo[CascaderLevel]) {
	byValue := ui.NewMemoFunc(func() map[string]CascaderNode {
		all, of := lv.Get().Nodes, map[string]CascaderNode{}
		core.Unique(all, func(n CascaderNode) string { return n.Value }, a.name)
		for _, n := range all {
			of[n.Value] = n
		}
		return of
	}, nil)
	entry := ui.NewMemo(func() string {
		for _, n := range lv.Get().Nodes {
			if !n.Disabled {
				return cascaderID(append(slices.Clone(prefix), n.Value))
			}
		}
		return ""
	})
	ui.ScrollView().Style(s.MaxHeight(260), s.Padding(4)).Children(func() {
		// By value, so that a changed label keeps the focus.
		ui.For(func() []string {
			values := make([]string, len(lv.Get().Nodes))
			for i, n := range lv.Get().Nodes {
				values[i] = n.Value
			}
			return values
		}, func(v string) string { return v }, func(v string) {
			a.row(prefix, func() CascaderNode { return byValue.Get()[v] }, append(slices.Clone(prefix), v), entry.Get)
		})
	})
}

// row is the node at full; entry follows the ID of the column's first enabled row.
func (a *cascader) row(prefix []string, node func() CascaderNode, full []string, entry func() string) {
	d, id, depth := core.Density(), cascaderID(full), len(prefix)
	on := func() bool {
		active := a.active.Get()
		return depth < len(active) && slices.Equal(active[:depth+1], full)
	}
	chosen := func() bool { path := a.path.Get(); return depth < len(path) && slices.Equal(path[:depth+1], full) }
	choose := func() {
		if slices.Equal(a.path.Peek(), full) {
			return
		}
		a.path.Set(slices.Clone(full))
		slog.Debug("mujica: cascader changed", "label", a.opts.Label, "path", full)
		a.root.SetChanged()
	}
	expand := func() {
		a.active.Set(slices.Clone(full))
		if a.opts.AnyLevel {
			choose()
		}
	}
	row := ui.ButtonBase().Role(ui.RoleListItem).AccessSelected(chosen).Disabled(func() bool { return node().Disabled }).OnClick(func() {
		if !node().Leaf {
			expand()
			return
		}
		a.active.Set(slices.Clone(full))
		choose()
		a.open.Set(false)
	}).OnKey(func(k ui.KeyEvent) bool {
		switch {
		case k.Mods != 0:
			return false
		case k.Key == ui.KeyRight && !node().Leaf:
			a.want.Set(cascaderFirst(full))
			expand()
		case k.Key == ui.KeyLeft && depth > 0:
			a.want.Set(cascaderID(prefix))
		default:
			return false
		}
		return true
	})
	ui.Watch(func() bool {
		want := a.want.Get()
		return want == id || want == cascaderFirst(prefix) && entry() == id
	}, func(wanted, _ bool) {
		if wanted {
			row.Focus()
			a.want.Set("")
		}
	})
	fill := s.Background(s.Palette.Selection)
	row.Style(s.MinHeight(d.ControlHeight()), s.Padding(0, d.Unit()*2), s.Gap(d.Unit()*2), s.Justify(s.Start), s.Radius(theme.ControlRadius),
		s.Width(s.Fill), s.TextColor(s.Palette.Text), s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.When(on, fill, s.Hover(fill)), s.When(chosen, s.TextColor(core.Tokens().AccentText)))
	row.Children(func() {
		SelectCheck(chosen)
		ui.Text(func() string { return node().Label }).Style(s.SingleLine(true), s.Grow(1), s.Shrink(1))
		ui.Show(func() bool { return !node().Leaf }, func() {
			ui.Icon(icons.Must("chevron-right")).Style(iconSize(14), s.TextColor(s.Palette.TextMuted))
		})
	})
}
