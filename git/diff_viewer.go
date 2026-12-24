package git

import (
	"fmt"
	"log/slog"
	"maps"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// DiffViewerOptions configure a DiffViewer.
type DiffViewerOptions struct {
	// SideBySide follows and shows old and new in two columns.
	SideBySide func() bool
	// Context is unchanged lines kept around changes; zero means 3.
	Context int
	// Language picks syntax colors, as "go"; empty is plain.
	Language string
}

// diffViewerRow is a fold or one line per side.
type diffViewerRow struct {
	left, right  int
	fold, hidden int
}

// diffViewerItem is a row with the lines it shows.
type diffViewerItem struct {
	diffViewerRow
	old, new internal.DiffLine
	split    bool
	numW     float32
}

// diffViewerDiff is one comparison; a new one closes every fold.
type diffViewerDiff struct {
	lines []internal.DiffLine
	n     int
}

type diffViewerFolds struct {
	n    int
	open map[int]bool
}

// DiffViewer compares two texts by line; give it a height.
func DiffViewer[F, T ui.StringValue](from F, to T, opts DiffViewerOptions) ui.Element {
	if core.IsNil(from) || core.IsNil(to) {
		panic("mujica: DiffViewer requires non-nil text")
	}
	ctx := opts.Context
	if ctx == 0 {
		ctx = 3
	}
	if ctx < 0 {
		panic("mujica: DiffViewer Context is negative")
	}
	readFrom, readTo := core.Str(from), core.Str(to)
	n := 0
	diff := ui.NewMemoFunc(func() diffViewerDiff {
		d := internal.LineDiff(internal.SplitLines(readFrom()), internal.SplitLines(readTo()))
		add, del := internal.DiffStats(d)
		slog.Debug("mujica: diff viewer diff", "lines", len(d), "added", add, "deleted", del)
		n++
		return diffViewerDiff{d, n}
	}, nil)
	u := core.Density().Unit()
	// expanded holds the opened folds of comparison n, by their first line.
	expanded := ui.NewSignalFunc(diffViewerFolds{}, nil)
	opened := func(n int) map[int]bool {
		if f := expanded.Get(); f.n == n {
			return f.open
		}
		return map[int]bool{}
	}
	items := ui.NewMemoFunc(func() []diffViewerItem {
		d := diff.Get()
		split := opts.SideBySide != nil && opts.SideBySide()
		rows := diffViewerRows(d.lines, ctx, opened(d.n), split)
		numW := float32(len(strconv.Itoa(max(len(d.lines), 1))))*8 + u*3
		out := make([]diffViewerItem, len(rows))
		for i, r := range rows {
			out[i] = diffViewerItem{diffViewerRow: r, split: split, numW: numW}
			if r.left >= 0 {
				out[i].old = d.lines[r.left]
			}
			if r.right >= 0 {
				out[i].new = d.lines[r.right]
			}
		}
		return out
	}, nil)
	k := core.Tokens()
	unfold := func(r diffViewerRow) {
		n := diff.Peek().n
		open := map[int]bool{r.fold: true}
		if f := expanded.Peek(); f.n == n {
			maps.Copy(open, f.open)
		}
		expanded.Set(diffViewerFolds{n, open})
		slog.Debug("mujica: diff viewer unfold", "at", r.fold, "lines", r.hidden)
	}
	key := func(it diffViewerItem) [3]int { return [3]int{it.left, it.right, it.fold} }
	l := ui.List(items, key, func(r diffViewerItem, _ ui.ListRow) {
		if r.hidden > 0 {
			diffViewerFold(r.diffViewerRow, unfold)
			return
		}
		ui.Row().Style(s.Align(s.Stretch), s.MinHeight(theme.MinHitSize)).Children(func() {
			if !r.split {
				diffViewerCell(r.old, opts.Language, r.numW, true)
				return
			}
			for _, side := range []struct {
				at   int
				line internal.DiffLine
			}{{r.left, r.old}, {r.right, r.new}} {
				half := ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Align(s.Stretch), s.Overflow(s.Clip))
				if side.at < 0 {
					half.Style(s.Background(k.Background))
					continue
				}
				half.Children(func() { diffViewerCell(side.line, opts.Language, r.numW, false) })
			}
		})
	})
	return l.Style(s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border), s.Radius(theme.ControlRadius), s.Font(theme.MonoFont)).Element
}

// diffViewerCell shows one diff line with numbers, sign and tint.
func diffViewerCell(d internal.DiffLine, language string, numW float32, both bool) {
	k := core.Tokens()
	u := core.Density().Unit()
	small := core.FontSize(theme.CaptionSize)
	sign, col, name := " ", k.TextMuted, ""
	switch d.Op {
	case internal.DiffDelete:
		sign, col, name = "−", k.Danger, core.Msg("diff_viewer.deleted")
	case internal.DiffInsert:
		sign, col, name = "+", k.Success, core.Msg("diff_viewer.added")
	}
	cell := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center))
	if d.Op != internal.DiffEqual {
		cell.Style(s.Background(col.Alpha(0.12)))
	}
	num := func(n int) {
		t := ""
		if n > 0 {
			t = strconv.Itoa(n)
		}
		ui.Text(t).Style(s.FontSize(small), s.FontFeatures("tnum"), s.TextColor(k.TextMuted), s.Width(s.Length(numW)), s.TextAlign(s.End),
			s.NoShrink(true), s.Padding(0, u, 0, 0))
	}
	cell.Children(func() {
		if both || d.Op != internal.DiffInsert {
			num(d.Old)
		}
		if both || d.Op == internal.DiffInsert {
			num(d.New)
		}
		ui.Text(sign).Style(s.FontWeight(700), s.TextColor(col), s.Width(s.Length(u*4)), s.TextAlign(s.Center), s.NoShrink(true))
		spans, _ := internal.CodeSpans(k, language, d.Text, false)
		if len(spans) == 0 || d.Text == "" {
			spans = []ui.Span{{Text: " "}}
		}
		t := ui.Spans(spans).Style(s.NoWrap(true), s.MinWidth(0), s.Padding(u*0.5, u*2, u*0.5, 0))
		if name != "" {
			t.Label(name + ": " + d.Text)
		}
	})
}

// diffViewerFold is the button standing for hidden unchanged lines.
func diffViewerFold(r diffViewerRow, unfold func(diffViewerRow)) {
	k := core.Tokens()
	u := core.Density().Unit()
	label := fmt.Sprintf(core.Msg("diff_viewer.fold"), r.hidden)
	ui.ButtonBase().OnClick(func() { unfold(r) }).Label(label).Style(s.Justify(s.Start), s.Gap(u*2), s.MinHeight(theme.MinHitSize),
		s.Padding(0, u*3), s.Background(k.Background), s.TextColor(k.TextMuted), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(k.SurfaceHover), s.TextColor(k.Text)), core.ColorFade).FocusRingOffset(-2).Children(func() {
		ui.Text("⋯").Style(s.FontWeight(700))
		ui.Text(label).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.CaptionSize)))
	})
}

// diffViewerRows folds long unchanged runs and pairs split sides.
func diffViewerRows(diff []internal.DiffLine, ctx int, expanded map[int]bool, split bool) []diffViewerRow {
	var rows []diffViewerRow
	var dels, ins []int
	flush := func() {
		for j := 0; j < max(len(dels), len(ins)); j++ {
			r := diffViewerRow{left: -1, right: -1}
			if j < len(dels) {
				r.left = dels[j]
			}
			if j < len(ins) {
				r.right = ins[j]
			}
			rows = append(rows, r)
		}
		dels, ins = dels[:0], ins[:0]
	}
	line := func(i int) {
		switch {
		case !split:
			rows = append(rows, diffViewerRow{left: i, right: -1})
		case diff[i].Op == internal.DiffDelete:
			dels = append(dels, i)
		case diff[i].Op == internal.DiffInsert:
			ins = append(ins, i)
		default:
			flush()
			rows = append(rows, diffViewerRow{left: i, right: i})
		}
	}
	for i := 0; i < len(diff); {
		if diff[i].Op != internal.DiffEqual {
			line(i)
			i++
			continue
		}
		end := i
		for end < len(diff) && diff[end].Op == internal.DiffEqual {
			end++
		}
		keepHead, keepTail := ctx, ctx
		if i == 0 {
			keepHead = 0
		}
		if end == len(diff) {
			keepTail = 0
		}
		hidden := end - i - keepHead - keepTail
		if hidden <= 1 || expanded[i+keepHead] {
			for j := i; j < end; j++ {
				line(j)
			}
		} else {
			for j := i; j < i+keepHead; j++ {
				line(j)
			}
			flush()
			rows = append(rows, diffViewerRow{left: -1, right: -1, fold: i + keepHead, hidden: hidden})
			for j := end - keepTail; j < end; j++ {
				line(j)
			}
		}
		i = end
	}
	flush()
	return rows
}
