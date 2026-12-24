package code

import (
	"fmt"
	"hash/fnv"
	"log/slog"
	"math"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// FlameNode is a profile frame; Value includes children.
type FlameNode struct {
	Name     string
	Value    float64
	Children []FlameNode
}

// FlamegraphState holds zoom and focus paths and the search.
type FlamegraphState struct {
	Zoom, Focus []int
	Query       string
}

// FlamegraphOptions configure a Flamegraph.
type FlamegraphOptions struct {
	// Unit follows values in the readout, as "ms".
	Unit string
	// Status follows and shows loading or failure in place of the graph.
	Status func() data.DataStatus
	// Error follows and is the failure's text.
	Error func() string
}

// flameRow is a frame row's height, a full hit target.
const flameRow = theme.MinHitSize

// flamePointer is where the pointer is over the graph.
type flamePointer struct {
	x, y float32
	over bool
}

// FlamegraphPalette colors frames at 3:1 on Surface; k must be resolved colors.
func FlamegraphPalette(k theme.Tokens) []s.Color {
	// Ornament alone is too faint on ivory.
	return []s.Color{k.AccentText, k.Info, k.Success, k.Warning, k.Ornament.Mix(k.Text, 0.2), k.TextMuted}
}

// Flamegraph draws a zoomable, searchable profile; a nil root shows the empty state.
func Flamegraph(root func() *FlameNode, state *ui.Signal[FlamegraphState], opts FlamegraphOptions) ui.Element {
	if root == nil {
		panic("mujica: Flamegraph requires non-nil root")
	}
	if state == nil {
		panic("mujica: Flamegraph needs a state")
	}
	profile := ui.NewMemoFunc(func() *FlameNode {
		n := root()
		if n != nil {
			flameCheck(n)
		}
		return n
	}, nil)
	ui.Effect(func() { profile.Get() })
	status := func() data.DataStatus {
		if opts.Status == nil {
			return data.DataReady
		}
		return opts.Status()
	}
	d := core.Density()
	panel := CodePanel()
	query := ui.NewSignal(state.Peek().Query)
	ui.Watch(func() string { return state.Get().Query }, func(now, _ string) { query.Set(now) })
	return panel.Children(func() {
		CodeHeader(func() {
			search, _ := input.SearchInput(query, input.SearchInputOptions{Placeholder: core.Msg("flamegraph.search")})
			search.Style(s.Grow(1)).OnChange(func() {
				st := state.Peek()
				if st.Query != query.Peek() {
					st.Query = query.Peek()
					state.Set(st)
					panel.SetChanged()
				}
			})
		})
		ui.Show(func() bool { return profile.Get() == nil || status() != data.DataReady }, func() {
			ui.Column().Style(s.Height(flameRow * 6)).Children(func() {
				empty := func() string { return core.Msg("flamegraph.empty") }
				data.DataPlaceholder(status, opts.Error, empty, empty(), func() {
					slog.Debug("mujica: flamegraph retry")
					panel.SetChanged()
				})
			})
		}, func() {
			flameGraph(panel, profile, state, opts.Unit, d.Unit())
		})
	})
}

// flameGraph is the drawn frames over their readout.
func flameGraph(panel ui.Element, profile *ui.Memo[*FlameNode], state *ui.Signal[FlamegraphState], unit string, u float32) {
	c := ui.Current()
	// Paths that left the profile count as none.
	view := func() FlamegraphState {
		st, n := state.Get(), profile.Get()
		if n == nil || flameAt(n, st.Zoom) == nil {
			st.Zoom = nil
		}
		if n == nil || flameAt(n, st.Focus) == nil {
			st.Focus = nil
		}
		return st
	}
	g := ui.Box().Style(s.NoShrink(true), s.Margin(u*2, u*3, 0, u*3)).Focusable().Label(core.Msg("flamegraph.label"))
	pointer := ui.NewSignal(flamePointer{})
	hover := func() []int {
		at, st, n, w := pointer.Get(), view(), profile.Get(), g.LayoutBounds().W
		if !at.over || n == nil || w <= 0 {
			return nil
		}
		return flameHit(n, st.Zoom, at.x/w, int(at.y/flameRow))
	}
	change := func(to FlamegraphState) {
		state.Set(to)
		panel.SetChanged()
	}
	zoomTo := func(path []int) {
		st := view()
		st.Zoom, st.Focus = slices.Clone(path), slices.Clone(path)
		change(st)
		slog.Debug("mujica: flamegraph zoom", "depth", len(path))
	}
	focusOn := func(path []int) {
		st := view()
		st.Focus = path
		change(st)
	}
	g.OnPointerMove(func(x, y float32) { pointer.Set(flamePointer{x, y, true}) })
	g.OnHover(func(in bool) {
		if !in {
			pointer.Set(flamePointer{})
		}
	})
	// A touch presses without moving first.
	g.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress {
			pointer.Set(flamePointer{ev.X, ev.Y, true})
		}
	})
	g.OnClick(func() {
		if path := hover(); path != nil {
			zoomTo(path)
		}
	})
	g.OnKey(func(ev ui.KeyEvent) bool { return flameKey(ev, profile.Peek(), view(), zoomTo, focusOn) })
	size := core.FontSize(theme.CaptionSize)
	g.Draw(func(p *ui.Painter, r ui.Rect) {
		st, n := ui.Untrack(view), profile.Peek()
		if n != nil {
			flamePaint(p, r, n, st.Zoom, st.Focus, strings.ToLower(strings.TrimSpace(st.Query)), g.Focused(), size)
		}
	})
	ui.Effect(func() {
		if n := profile.Get(); n != nil {
			g.Style(s.Height(float32(flameDepth(n)) * flameRow))
		}
		view()
		g.Repaint()
	})
	format, hint := core.Msg("flamegraph.readout"), core.Msg("flamegraph.hint")
	readout := func() string {
		path := hover()
		if path == nil {
			path = view().Focus
		}
		return flameReadout(profile.Get(), path, format, hint, unit)
	}
	ui.Text(readout).Style(s.FontSize(size), s.TextColor(core.Tokens().TextMuted), s.Padding(u, u*3), s.NoShrink(true), s.SingleLine(true)).
		Role(ui.RoleStatus)
	said := ""
	ui.Effect(func() {
		if text, focused := readout(), g.Focused(); focused && text != said {
			said = text
			c.Announce(text)
		}
	})
}

// flameKey zooms and moves the focus; it takes only what acts.
func flameKey(ev ui.KeyEvent, root *FlameNode, st FlamegraphState, zoomTo, focusOn func([]int)) bool {
	if ev.Mods != 0 || root == nil {
		return false
	}
	f := st.Focus
	last := len(f) - 1
	switch {
	case ev.Key == ui.KeyEnter:
		zoomTo(f)
	case ev.Key == ui.KeyEscape && len(st.Zoom) > 0:
		zoomTo(st.Zoom[:len(st.Zoom)-1])
	case ev.Key == ui.KeyUp && len(f) > 0:
		focusOn(f[:last])
	case ev.Key == ui.KeyDown && len(flameAt(root, f).Children) > 0:
		focusOn(append(slices.Clone(f), 0))
	case ev.Key == ui.KeyLeft && len(f) > 0 && f[last] > 0:
		focusOn(append(slices.Clone(f[:last]), f[last]-1))
	case ev.Key == ui.KeyRight && len(f) > 0 && f[last] < len(flameAt(root, f[:last]).Children)-1:
		focusOn(append(slices.Clone(f[:last]), f[last]+1))
	default:
		return false
	}
	return true
}

// flameCheck panics on impossible values.
func flameCheck(n *FlameNode) {
	sum := 0.0
	for i := range n.Children {
		flameCheck(&n.Children[i])
		sum += n.Children[i].Value
	}
	if n.Value < 0 || sum > n.Value*(1+1e-9) {
		panic("mujica: FlameNode " + n.Name + " has a negative value or children larger than itself")
	}
}

func flameAt(root *FlameNode, path []int) *FlameNode {
	n := root
	for _, i := range path {
		if i < 0 || i >= len(n.Children) {
			return nil
		}
		n = &n.Children[i]
	}
	return n
}

func flameDepth(n *FlameNode) int {
	d := 0
	for i := range n.Children {
		d = max(d, flameDepth(&n.Children[i]))
	}
	return d + 1
}

// flameSpan returns a frame's fractional left and width.
func flameSpan(root *FlameNode, zoom, path []int) (x, w float64) {
	if len(path) <= len(zoom) {
		return 0, 1
	}
	z := flameAt(root, zoom)
	x, w = 0, 1
	n := z
	for _, i := range path[len(zoom):] {
		for j := range i {
			x += w * n.Children[j].Value / max(n.Value, 1e-12)
		}
		w *= n.Children[i].Value / max(n.Value, 1e-12)
		n = &n.Children[i]
	}
	return x, w
}

// flameHit finds the frame at fx in row.
func flameHit(root *FlameNode, zoom []int, fx float32, row int) []int {
	if row < len(zoom) {
		return slices.Clone(zoom[:row])
	}
	path := slices.Clone(zoom)
	for len(path) < row {
		n := flameAt(root, path)
		next := -1
		for i := range n.Children {
			x, w := flameSpan(root, zoom, append(path, i))
			if float64(fx) >= x && float64(fx) < x+w {
				next = i
			}
		}
		if next < 0 {
			return nil
		}
		path = append(path, next)
	}
	if x, w := flameSpan(root, zoom, path); float64(fx) < x || float64(fx) >= x+w {
		return nil
	}
	return path
}

func flameColor(k theme.Tokens, name string) s.Color {
	h := fnv.New32a()
	h.Write([]byte(name))
	pal := FlamegraphPalette(k)
	return pal[h.Sum32()%uint32(len(pal))]
}

// flameSnap rounds v to a device pixel.
func flameSnap(p *ui.Painter, v float32) float32 {
	return float32(math.Round(float64(v*p.Scale()))) / p.Scale()
}

// flamePaint draws visible frames with search and focus marks.
func flamePaint(p *ui.Painter, r ui.Rect, root *FlameNode, zoom, focus []int, q string, focused bool, size float32) {
	k := core.Resolved()
	var walk func(n *FlameNode, path []int)
	walk = func(n *FlameNode, path []int) {
		fx, fw := flameSpan(root, zoom, path)
		w := float32(fw) * r.W
		if w < 1 {
			return
		}
		box := ui.Rect{X: flameSnap(p, r.X+float32(fx)*r.W), Y: r.Y + float32(len(path))*flameRow, W: flameSnap(p, w) - 1, H: flameRow - 2}
		col := flameColor(k, n.Name)
		face := col.Mix(k.Surface, 0.78)
		match := q != "" && strings.Contains(strings.ToLower(n.Name), q)
		above := len(path) < len(zoom)
		if q != "" && !match || above {
			face, col = k.Surface, k.Border
		}
		p.Fill(box, face, 2)
		p.Border(box, col, 1, 2)
		if match {
			p.Border(box, k.AccentText, 2, 2)
		}
		if focused && slices.Equal(path, focus) {
			p.FocusRing(box, 2)
		}
		if box.W > 24 {
			fg := k.Text
			if above || q != "" && !match {
				fg = k.TextMuted
			}
			label := ui.ShapeText(n.Name, s.Of(s.FontSize(size)), 0)
			p.Clip(box, 2, func() { p.Text(label, box.X+6, box.Y+(box.H-size*1.3)/2, fg) })
		}
		for i := range n.Children {
			if len(path) < len(zoom) && i != zoom[len(path)] {
				continue
			}
			walk(&n.Children[i], append(slices.Clone(path), i))
		}
	}
	walk(root, nil)
}

// flameReadout names a frame's time and share.
func flameReadout(root *FlameNode, path []int, format, hint, unit string) string {
	if root == nil {
		return hint
	}
	n := flameAt(root, path)
	if n == nil {
		return hint
	}
	share := 100 * n.Value / max(root.Value, 1e-12)
	return fmt.Sprintf(format, n.Name, n.Value, unit, share)
}
