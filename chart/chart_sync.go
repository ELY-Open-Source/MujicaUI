package chart

import (
	"log/slog"
	"sort"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ChartSync shares time windows and crosshairs across linked charts.
type ChartSync struct {
	// Count is linked zoom; zero defaults to 120.
	Count int
	// End is inclusive; zero follows each chart's latest candle.
	End time.Time
	// Start is the inclusive left edge across candle intervals.
	Start time.Time
	// Cursor is the crosshair time; zero shows none.
	Cursor time.Time
	// Unlinked charts keep their own view and crosshair.
	Unlinked   map[string]bool
	owner      string
	rangeOwner string
	loaded     map[string]MarketView
	rev        *ui.Signal[int]
}

func (sync *ChartSync) linked(id string) bool { return !sync.Unlinked[id] }

// changes counts shared updates; call it in a component body before a binding reads it.
func (sync *ChartSync) changes() *ui.Signal[int] {
	if sync.rev == nil {
		sync.rev = ui.NewSignal(0)
	}
	return sync.rev
}

// changed tells the bindings that follow the shared state.
func (sync *ChartSync) changed() {
	if sync.rev != nil {
		sync.rev.Set(sync.rev.Peek() + 1)
	}
}

// load applies the shared time window to linked charts.
func (sync *ChartSync) load(id string, candles []Candle, view *MarketView) {
	if !sync.linked(id) {
		return
	}
	view.Count, view.End = sync.Count, 0
	if !sync.End.IsZero() {
		if i := marketIndexAt(candles, sync.End); i+1 < len(candles) {
			view.End = max(1, i+1)
		}
	}
	if sync.rangeOwner == "" {
		sync.rangeOwner = id
	}
	if len(candles) > 0 && (sync.Start.IsZero() || sync.End.IsZero() && sync.rangeOwner == id) {
		from, _ := marketWindow(*view, len(candles), len(candles))
		sync.Start = candles[from].Time
	}
	if !sync.Start.IsZero() && len(candles) > 0 {
		from := sort.Search(len(candles), func(i int) bool { return !candles[i].Time.Before(sync.Start) })
		to := len(candles)
		if view.End > 0 {
			to = view.End
		}
		if from < to {
			view.Count = to - from
		}
	}
	if sync.loaded == nil {
		sync.loaded = map[string]MarketView{}
	}
	sync.loaded[id] = *view
}

// store updates the shared window and active crosshair.
func (sync *ChartSync) store(id string, candles []Candle, view *MarketView, active int) {
	if !sync.linked(id) {
		return
	}
	count, end, start, cursor, owner := sync.Count, sync.End, sync.Start, sync.Cursor, sync.owner
	loaded, ok := sync.loaded[id]
	if !ok || *view != loaded {
		sync.Count, sync.End, sync.rangeOwner = view.Count, time.Time{}, id
		if view.End > 0 && view.End <= len(candles) {
			sync.End = candles[view.End-1].Time
		}
		if len(candles) > 0 {
			from, _ := marketWindow(*view, len(candles), len(candles))
			sync.Start = candles[from].Time
		}
	}
	switch {
	case active >= 0:
		sync.Cursor, sync.owner = candles[active].Time, id
	case sync.owner == id:
		sync.Cursor, sync.owner = time.Time{}, ""
	}
	if sync.Count != count || sync.End != end || sync.Start != start || sync.Cursor != cursor || sync.owner != owner {
		sync.changed()
	}
}

// cursorIndex is the candle at the linked crosshair, or -1.
func (sync *ChartSync) cursorIndex(id string, candles []Candle) int {
	if !sync.linked(id) || sync.Cursor.IsZero() || sync.owner == id {
		return -1
	}
	return marketIndexAt(candles, sync.Cursor)
}

// Link toggles synchronization for a stable chart ID.
func (sync *ChartSync) Link(id string) ui.Element {
	if id == "" {
		panic("mujica: ChartSync.Link needs an id")
	}
	k, u := core.Tokens(), core.Density().Unit()
	rev := sync.changes()
	on := ui.NewSignal(sync.linked(id))
	ui.Watch(func() bool { rev.Get(); return sync.linked(id) }, func(v, _ bool) { on.Set(v) })
	ink := func() s.Color {
		if on.Get() {
			return k.AccentText
		}
		return k.TextMuted
	}
	b := ui.ToggleBase(on).Label(core.Msg("chart_sync.link"))
	b.Style(s.Direction(s.Horizontal), s.Align(s.Center), s.MinHeight(theme.MinHitSize), s.Padding(0, u*2), s.Gap(u),
		s.Radius(theme.ControlRadius), s.BorderWidth(theme.BorderWidth), core.ColorFade, s.Hover(s.Background(k.SurfaceHover)),
		s.Dynamic(func() s.Attr {
			fg := ink()
			look := s.Of(s.TextColor(fg), s.BorderColor(fg))
			if on.Get() {
				return s.Of(look, s.Background(k.Selection), s.Hover(s.Background(k.Selection)))
			}
			return look
		}))
	b.OnChange(func() {
		if sync.Unlinked == nil {
			sync.Unlinked = map[string]bool{}
		}
		sync.Unlinked[id] = !on.Peek()
		if sync.owner == id {
			sync.Cursor, sync.owner = time.Time{}, ""
		}
		slog.Debug("mujica: chart_sync link", "chart", id, "linked", on.Peek())
		sync.changed()
	})
	linkedWord, unlinkedWord := core.Msg("chart_sync.linked"), core.Msg("chart_sync.unlinked")
	return b.Children(func() {
		mark := ui.Box().Style(s.Size(14, 14))
		var name string
		var fg s.Color
		mark.Draw(func(p *ui.Painter, r ui.Rect) { internal.Mark(p, r, name, fg) })
		ui.Effect(func() {
			name, fg = "circle", ink()
			if on.Get() {
				name = "check"
			}
			mark.Repaint()
		})
		ui.Text(func() string {
			if on.Get() {
				return linkedWord
			}
			return unlinkedWord
		}).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.SingleLine(true))
	})
}
