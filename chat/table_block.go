package chat

import (
	"log/slog"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// TableBlockOptions configure a TableBlock.
type TableBlockOptions struct {
	// Align sets each column's alignment: s.Start, s.Center or s.End; missing columns start.
	Align []s.Alignment
	// OnCopy runs after the table is written to the clipboard.
	OnCopy func()
}

// TableBlock shows a small table inside a message; it scrolls sideways and copies as TSV.
func TableBlock(header []string, rows [][]string, opts TableBlockOptions) ui.Element {
	n := len(header)
	if n == 0 {
		panic("mujica: TableBlock needs a header")
	}
	if len(opts.Align) > n {
		panic("mujica: TableBlock has more alignments than columns")
	}
	for _, row := range rows {
		if len(row) != n {
			panic("mujica: TableBlock row width differs from the header")
		}
	}
	k := core.Tokens()
	u := core.Density().Unit()
	root := ui.Column().Style(s.Radius(theme.CardRadius), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border), s.Background(k.Surface), s.Overflow(s.Clip), s.MinWidth(0))
	return root.Children(func() {
		ui.Row().Style(s.Padding(0, u, 0, u*3), s.Align(s.Center), s.Background(k.SurfaceHover)).Children(func() {
			ui.Text(core.Msg("table_block.title")).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.Grow(1))
			chatCopyButton(func() string { return core.Msg("table_block.copy") }, func() {
				ui.Current().WriteClipboard(tableBlockTSV(header, rows))
				slog.Debug("mujica: table_block copy", "rows", len(rows))
				if opts.OnCopy != nil {
					opts.OnCopy()
				}
			})
		})
		tracks := make([]s.Track, n)
		for i := range tracks {
			tracks[i] = s.FitContent()
		}
		sc := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Align(s.Start))
		// Rows span the block: the grid is at least the scroll area's width.
		size := sc.Size()
		sc.Children(func() {
			ui.Box().Style(s.Columns(s.Tracks(tracks...)), s.NoShrink(true), s.MinWidth(func() float32 { return size.Get().Width })).Children(func() {
				for i, h := range header {
					tableBlockCell(h, tableBlockAlign(opts.Align, i), true, false)
				}
				for ri, row := range rows {
					for i, cell := range row {
						tableBlockCell(cell, tableBlockAlign(opts.Align, i), false, ri == len(rows)-1)
					}
				}
			})
		})
	})
}

func tableBlockAlign(a []s.Alignment, i int) s.Alignment {
	if i < len(a) {
		return a[i]
	}
	return s.Start
}

func tableBlockCell(text string, align s.Alignment, head, last bool) {
	k := core.Tokens()
	u := core.Density().Unit()
	cell := ui.Box().Style(s.Padding(u*2, u*3)).Role(ui.RoleCell)
	if !last {
		cell.Style(s.BorderWidth(0, 0, theme.BorderWidth, 0), s.BorderColor(k.Border))
	}
	if head {
		cell.Role(ui.RoleColumnHeader)
	}
	cell.Children(func() {
		t := ui.Text(tableBlockClean.Replace(text)).Style(s.NoWrap(true), s.TextAlign(align))
		if head {
			t.Style(s.FontWeight(600))
		}
	})
}

// tableBlockClean turns a cell's tabs and newlines into spaces.
var tableBlockClean = strings.NewReplacer("\t", " ", "\r\n", " ", "\n", " ")

// tableBlockTSV joins cells with tabs and rows with newlines.
func tableBlockTSV(header []string, rows [][]string) string {
	var b strings.Builder
	line := func(cells []string) {
		for i, c := range cells {
			if i > 0 {
				b.WriteByte('\t')
			}
			b.WriteString(tableBlockClean.Replace(c))
		}
		b.WriteByte('\n')
	}
	line(header)
	for _, row := range rows {
		line(row)
	}
	return b.String()
}
