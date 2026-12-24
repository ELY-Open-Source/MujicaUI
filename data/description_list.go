package data

import (
	"log/slog"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// DescriptionItem is a name and its value.
type DescriptionItem struct {
	// ID identifies the item; required, unique.
	ID    string
	Label string
	Value string
	// Span is how many columns the item takes; negative spans the whole row.
	Span int
	// Copyable adds a button copying Value to the clipboard.
	Copyable bool
}

// DescriptionListOptions configure a DescriptionList.
type DescriptionListOptions struct {
	// Columns is the most columns shown; 0 means 2.
	Columns int
	// MinColumnWidth drops columns when narrower; 0 means 220 DIPs.
	MinColumnWidth float32
	// OnCopy runs with the ID of the item whose value the user copied.
	OnCopy func(id string)
}

// descriptionCopied shows the copied mark for this long.
const descriptionCopied = 1500 * time.Millisecond

// descriptionList is what the cells of a DescriptionList share.
type descriptionList struct {
	byID *ui.Memo[map[string]DescriptionItem]
	cols *ui.Memo[int]
	// copied is the item with the copied mark, stop ends its timer.
	copied *ui.Signal[*string]
	stop   func()
	onCopy func(id string)
}

// DescriptionList shows names and values in columns, one column when narrow.
func DescriptionList[V ui.ListValue[DescriptionItem]](items V, opts DescriptionListOptions) ui.Element {
	if opts.Columns < 0 || opts.MinColumnWidth < 0 {
		panic("mujica: DescriptionList with negative Columns or MinColumnWidth")
	}
	most, minW := opts.Columns, opts.MinColumnWidth
	if most == 0 {
		most = 2
	}
	if minW == 0 {
		minW = 220
	}
	all := itemsOf[DescriptionItem](items, func(it DescriptionItem) string { return it.ID }, "DescriptionList")
	u := core.Density().Unit()
	gap := u * 6
	root := ui.Box()
	size := root.Size()
	l := &descriptionList{copied: ui.NewSignal[*string](nil), stop: func() {}, onCopy: opts.OnCopy}
	ui.OnCleanup(func() { l.stop() })
	l.byID = ui.NewMemoFunc(func() map[string]DescriptionItem {
		of := map[string]DescriptionItem{}
		for _, it := range all.Get() {
			of[it.ID] = it
		}
		return of
	}, nil)
	l.cols = ui.NewMemo(func() int {
		w := size.Get().Width
		if w <= 0 {
			return most
		}
		return max(1, min(most, int(math.Floor(float64((w+gap)/(minW+gap))))))
	})
	root.Style(s.Width(s.Fill), s.GapX(gap), s.GapY(u*4), s.Columns(func() s.TrackList { return s.Repeat(l.cols.Get(), s.Fr(1)) }))
	return root.Children(func() {
		ui.For(func() []string {
			ids := make([]string, len(all.Get()))
			for i, it := range all.Get() {
				ids[i] = it.ID
			}
			return ids
		}, func(id string) string { return id }, l.cell)
	})
}

// cell is the name and value of item id.
func (l *descriptionList) cell(id string) {
	k, u := core.Tokens(), core.Density().Unit()
	item := func() DescriptionItem { return l.byID.Get()[id] }
	ui.Column().Style(s.Gap(u), s.MinWidth(0), s.ColumnSpan(func() int {
		span := item().Span
		if span < 0 || span > l.cols.Get() {
			return -1
		}
		return max(span, 1)
	})).Children(func() {
		ui.Text(func() string { return item().Label }).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
		ui.Row().Style(s.Gap(u), s.MinHeight(theme.MinHitSize)).Children(func() {
			ui.Text(func() string { return item().Value }).Style(s.Shrink(1), s.MinWidth(0))
			ui.Show(func() bool { return item().Copyable }, func() { l.copyButton(id, item) })
		})
	})
}

func (l *descriptionList) copyButton(id string, item func() DescriptionItem) {
	c := ui.Current()
	idle, check := icons.Must("copy"), icons.Must("check")
	verb, copied := core.Msg("description_list.copy"), core.Msg("description_list.copied")
	done := func() bool { at := l.copied.Get(); return at != nil && *at == id }
	name := func() string {
		if done() {
			return copied
		}
		return verb + " " + item().Label
	}
	input.Button("", func() {
		c.WriteClipboard(item().Value)
		c.Announce(copied)
		l.copied.Set(&id)
		l.stop()
		l.stop = c.After(descriptionCopied, func() { l.copied.Set(nil) })
		slog.Debug("mujica: description_list copy", "item", id)
		if l.onCopy != nil {
			l.onCopy(id)
		}
	}, input.ButtonOptions{Variant: always(input.Ghost), Label: verb, Icon: func() *ui.SVG {
		if done() {
			return check
		}
		return idle
	}}).Label(name).Style(s.MinHeight(theme.MinHitSize), s.Padding(0, core.Density().Unit()))
}
