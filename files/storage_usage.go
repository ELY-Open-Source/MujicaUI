package files

import (
	"fmt"
	"log/slog"
	"slices"
	"sort"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/code"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// StorageSegment is one category of used space.
type StorageSegment struct {
	Label string
	Bytes int64
}

// StorageUsageOptions configure a StorageUsage.
type StorageUsageOptions struct {
	// Capacity is the total space; required.
	Capacity int64
	// Label names the volume.
	Label string
}

// storageTotal is the segments with their running ends.
type storageTotal struct {
	segments []StorageSegment
	ends     []int64
	used     int64
}

func storageSum(segments []StorageSegment, capacity int64) storageTotal {
	t := storageTotal{segments: slices.Clone(segments)}
	for _, seg := range segments {
		if seg.Bytes < 0 || seg.Bytes > capacity-t.used {
			panic("mujica: StorageUsage segment size out of range")
		}
		t.used += seg.Bytes
		t.ends = append(t.ends, t.used)
	}
	return t
}

// StorageUsage displays segmented capacity, which follows, with keyboard readouts and details.
func StorageUsage[V ui.ListValue[StorageSegment]](segments V, opts StorageUsageOptions) ui.Element {
	if opts.Capacity <= 0 {
		panic("mujica: StorageUsage needs a positive Capacity")
	}
	read := core.List[StorageSegment](segments)
	if read == nil {
		panic("mujica: StorageUsage requires non-nil segments")
	}
	total := ui.NewMemoFunc(func() storageTotal { return storageSum(read(), opts.Capacity) }, nil)
	ui.Effect(func() { total.Get() })
	c, k, d := ui.Current(), core.Tokens(), core.Density()
	u := d.Unit()
	pal := code.FlamegraphPalette(k)
	pct := func(b int64) float64 { return 100 * float64(b) / float64(opts.Capacity) }
	bytes := func(b int64) string { return code.ProcessListBytes(uint64(b)) }
	free, used, freeLabel := core.Msg("storage_usage.free"), core.Msg("storage_usage.used"), core.Msg("storage_usage.freeLabel")
	focus := ui.NewSignal(0)
	at := func() int { return min(focus.Get(), len(total.Get().segments)) }
	readout := func() string {
		t, i := total.Get(), at()
		if i >= len(t.segments) {
			return fmt.Sprintf(free, bytes(opts.Capacity-t.used), pct(opts.Capacity-t.used))
		}
		seg := t.segments[i]
		return fmt.Sprintf("%s: %s (%.1f%%)", seg.Label, bytes(seg.Bytes), pct(seg.Bytes))
	}
	summary := func() string { return fmt.Sprintf(used, bytes(total.Get().used), bytes(opts.Capacity)) }
	rest := ui.NewMemo(func() s.Color {
		r := core.Resolved()
		return r.Border.Mix(r.Surface, 0.4)
	})
	root := ui.Column().Style(s.Gap(u * 3)).Role(ui.RoleGroup).Label(opts.Label)
	return root.Children(func() {
		ui.Row().Style(s.Gap(u * 2)).Children(func() {
			if opts.Label != "" {
				ui.Text(opts.Label).Style(s.Font(theme.SerifFont), s.FontWeight(600), s.Grow(1))
			}
			ui.Text(summary).Style(s.TextColor(k.TextMuted))
		})
		bar := ui.Box().Style(s.Height(14), s.Radius(theme.ControlRadius)).Focusable().Role(ui.RoleMeter).Label(summary).Description(readout)
		move := func(by int) {
			n := len(total.Peek().segments) + 1
			focus.Set((min(focus.Peek(), n-1) + by + n) % n)
			c.Announce(ui.Untrack(readout))
			slog.Debug("mujica: storage_usage focus", "segment", focus.Peek())
		}
		bar.OnKey(func(ev ui.KeyEvent) bool {
			if ev.Mods != 0 || ev.Key != ui.KeyRight && ev.Key != ui.KeyLeft {
				return false
			}
			if ev.Key == ui.KeyRight {
				move(1)
			} else {
				move(-1)
			}
			return true
		})
		bar.Draw(func(p *ui.Painter, r ui.Rect) {
			storagePaint(p, r, total.Peek(), opts.Capacity, pal, storageMark{bar.Focused(), min(focus.Peek(), len(total.Peek().segments)), rest.Peek(), k.Text})
		})
		ui.Effect(func() {
			total.Get()
			focus.Get()
			rest.Get()
			bar.Focused()
			bar.Repaint()
		})
		ui.Show(bar.Focused, func() {
			ui.Text(readout).Style(s.FontSize(core.FontSize(theme.CaptionSize))).Role(ui.RoleStatus)
		})
		storageLegends(total, opts.Capacity, pal, rest.Get, freeLabel)
	})
}

// storageLegends lists every segment and the free space, building only the rows in view.
func storageLegends(total *ui.Memo[storageTotal], capacity int64, pal []s.Color, rest func() s.Color, freeLabel string) {
	row := core.Density().ControlHeight()
	places := ui.NewMemoFunc(func() []int {
		out := make([]int, len(total.Get().segments)+1)
		for i := range out {
			out[i] = i
		}
		return out
	}, slices.Equal)
	ui.List(places, func(i int) int { return i }, func(i int, _ ui.ListRow) {
		storageLegend(func() (s.Color, string, int64) {
			t := total.Get()
			if i >= len(t.segments) {
				return rest(), freeLabel, capacity - t.used
			}
			return pal[i%len(pal)], t.segments[i].Label, t.segments[i].Bytes
		}, capacity)
	}).Style(s.Dynamic(func() s.Attr { return s.Height(min(float32(len(total.Get().segments)+1)*row, row*6)) }))
}

// storageMark is how the bar shows the chosen segment and the free space.
type storageMark struct {
	focused    bool
	at         int
	rest, ring s.Color
}

func storagePaint(p *ui.Painter, r ui.Rect, t storageTotal, capacity int64, pal []s.Color, m storageMark) {
	p.Fill(r, m.rest, 3)
	if len(t.segments) > int(r.W) {
		for px := float32(0); px < r.W; px++ {
			b := int64(float64(px) / float64(r.W) * float64(capacity))
			i := sort.Search(len(t.ends), func(i int) bool { return t.ends[i] > b })
			if i == len(t.segments) {
				break
			}
			p.Fill(ui.Rect{X: r.X + px, Y: r.Y, W: min(1, r.W-px), H: r.H}, pal[i%len(pal)], 0)
		}
		return
	}
	x := r.X
	for i, seg := range t.segments {
		w := r.W * float32(seg.Bytes) / float32(capacity)
		if w <= 0 {
			continue
		}
		box := ui.Rect{X: x, Y: r.Y, W: max(w-2, 1), H: r.H}
		p.Fill(box, pal[i%len(pal)], 2)
		if m.focused && i == m.at {
			p.Border(ui.Rect{X: box.X - 1, Y: box.Y - 1, W: box.W + 2, H: box.H + 2}, m.ring, 1.5, 3)
		}
		x += w
	}
}

func storageLegend(read func() (s.Color, string, int64), capacity int64) {
	k, d := core.Tokens(), core.Density()
	ui.Row().Style(s.MinHeight(d.ControlHeight()), s.Gap(d.Unit()*2), s.Align(s.Center)).Children(func() {
		ui.Box().Style(s.Size(10, 10), s.Radius(2), s.NoShrink(true), s.Dynamic(func() s.Attr {
			col, _, _ := read()
			return s.Background(col)
		})).Role(ui.RoleNone)
		ui.Text(func() string { _, label, _ := read(); return label }).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true))
		ui.Text(func() string { _, _, n := read(); return code.ProcessListBytes(uint64(n)) }).Style(s.TextColor(k.TextMuted), s.NoShrink(true))
		ui.Text(func() string { _, _, n := read(); return fmt.Sprintf("%.1f%%", 100*float64(n)/float64(capacity)) }).
			Style(s.TextColor(k.TextMuted), s.FontFeatures("tnum"), s.Width(52), s.TextAlign(s.End), s.NoShrink(true))
	})
}
