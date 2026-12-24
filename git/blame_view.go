package git

import (
	"fmt"
	"log/slog"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// BlameLine is a source line and its last commit.
type BlameLine struct {
	Hash    string
	Author  string
	When    time.Time
	Summary string
	Text    string
}

// BlameViewOptions configure a BlameView.
type BlameViewOptions struct {
	// Language picks syntax colors, as "go"; empty is plain.
	Language string
	// TimeFormat lays out commit dates; empty means "2006-01-02".
	TimeFormat string
}

// blameViewRow is a line with what its neighbors decide; n is its place in the file.
type blameViewRow struct {
	BlameLine
	n           int
	head, block bool
	digits      int
}

// BlameView shows code with its commits; give it a height.
func BlameView[V ui.ListValue[BlameLine]](lines V, opts BlameViewOptions) ui.Element {
	if core.IsNil(lines) {
		panic("mujica: BlameView requires non-nil lines")
	}
	read := core.List[BlameLine](lines)
	layout := opts.TimeFormat
	if layout == "" {
		layout = "2006-01-02"
	}
	rows := ui.NewMemoFunc(func() []blameViewRow {
		all := read()
		blocks := blameViewBlocks(all, opts.Language)
		out := make([]blameViewRow, len(all))
		digits := len(strconv.Itoa(len(all)))
		for i, ln := range all {
			out[i] = blameViewRow{ln, i, i == 0 || all[i-1].Hash != ln.Hash, blocks[i], digits}
		}
		slog.Debug("mujica: blame view index", "lines", len(all))
		return out
	}, nil)
	k := core.Tokens()
	u := core.Density().Unit()
	l := ui.List(rows, func(r blameViewRow) int { return r.n }, func(ln blameViewRow, _ ui.ListRow) {
		if ln.Hash == "" {
			panic("mujica: BlameLine needs a Hash")
		}
		row := ui.Row().Style(s.Align(s.Stretch), s.MinHeight(theme.MinHitSize))
		if ln.head && ln.n > 0 {
			row.Draw(func(p *ui.Painter, r ui.Rect) { p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: 1}, k.Border, 0) })
		}
		row.Children(func() {
			gut := ui.Row().Style(s.Width(240), s.NoShrink(true), s.Align(s.Center), s.Gap(u*2), s.Padding(0, u*3), s.Background(k.Surface),
				s.Hover(s.Background(k.SurfaceHover)), core.ColorFade).
				Label(fmt.Sprintf(core.Msg("blame_view.line"), ln.n+1, ln.Author, gitShortHash(ln.Hash)))
			gut.Tooltip(fmt.Sprintf("%s\n%s · %s\n%s", ln.Hash, ln.Author, ln.When.Format(layout), ln.Summary))
			gut.Children(func() {
				if !ln.head {
					return
				}
				small := core.FontSize(theme.CaptionSize)
				ui.Text(gitShortHash(ln.Hash)).Style(s.Font(theme.MonoFont), s.FontSize(small), s.TextColor(k.AccentText), s.NoShrink(true))
				ui.Text(ln.Author).Style(s.FontSize(small), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
				ui.Text(ln.When.Format(layout)).Style(s.FontSize(small), s.FontFeatures("tnum"), s.TextColor(k.TextMuted), s.NoShrink(true))
			})
			ui.Text(strconv.Itoa(ln.n+1)).Style(s.Font(theme.MonoFont), s.FontSize(core.FontSize(theme.CaptionSize)), s.FontFeatures("tnum"),
				s.TextColor(k.TextMuted), s.Width(s.Length(float32(ln.digits)*8+u*4)), s.TextAlign(s.End), s.Padding(u, u*2, 0, 0), s.NoShrink(true))
			spans, _ := internal.CodeSpans(k, opts.Language, ln.Text, ln.block)
			ui.Spans(spans).Style(s.Font(theme.MonoFont), s.NoWrap(true), s.Padding(u, u*2), s.AlignSelf(s.Center))
		})
	}).RowLabel(func(r blameViewRow) string { return r.Text })
	return l.Style(s.Background(k.Background), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border), s.Radius(theme.ControlRadius)).Element
}

// blameViewBlocks records where block comments are open.
func blameViewBlocks(lines []BlameLine, language string) []bool {
	blocks := make([]bool, len(lines))
	open := false
	for i, ln := range lines {
		blocks[i] = open
		_, open = internal.Highlight(language, ln.Text, open)
	}
	return blocks
}
