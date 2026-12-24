package finance

import (
	"cmp"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// OptionGreeks are an option's sensitivities.
type OptionGreeks struct {
	Delta, Gamma, Theta, Vega, Rho float64
}

// GreeksRow is a labeled contract's greeks under a stable ID; NaN shows a dash.
type GreeksRow struct {
	ID, Label string
	Greeks    OptionGreeks
}

// GreeksTableOptions configure a GreeksTable.
type GreeksTableOptions struct {
	// Decimals per value; zero means 4.
	Decimals int
	// Notes shows what each greek means under the table.
	Notes bool
}

var greekNames = [5]string{"Delta", "Gamma", "Theta", "Vega", "Rho"}

// GreeksTable lists contracts with their greeks.
func GreeksTable[V ui.ListValue[GreeksRow]](rows V, opts GreeksTableOptions) ui.Element {
	if opts.Decimals < 0 || opts.Decimals > 12 {
		panic("mujica: GreeksTable Decimals is negative")
	}
	if core.IsNil(rows) {
		panic("mujica: GreeksTable requires non-nil rows")
	}
	dec := cmp.Or(opts.Decimals, 4)
	read := core.List[GreeksRow](rows)
	list := ui.NewMemoFunc(func() []GreeksRow {
		all := read()
		core.Unique(all, func(r GreeksRow) string { return r.ID }, "mujica: GreeksTable")
		return all
	}, nil)
	k := core.Tokens()
	d := core.Density()
	u := d.Unit()
	columns := s.Columns(s.Tracks(s.Fr(2), s.Fr(1), s.Fr(1), s.Fr(1), s.Fr(1), s.Fr(1)))
	frame := s.Of(s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border), s.Radius(theme.CardRadius))
	return ui.Column().Style(s.Gap(u * 2)).Children(func() {
		head := ui.Box().Style(columns, s.GapX(u*2), s.Padding(u*2, u*3), frame).Role(ui.RoleTable).Label(core.Msg("greeks_table.title"))
		head.Children(func() {
			ui.Text(core.Msg("greeks_table.contract")).Style(s.TextColor(k.TextMuted), s.FontSize(core.FontSize(theme.CaptionSize)),
				s.MinHeight(d.ControlHeight())).Role(ui.RoleColumnHeader)
			for i, name := range greekNames {
				note := core.Msg("greeks_table.note_" + greekKey(i))
				h := ui.Row().Style(s.Gap(2), s.Align(s.Center), s.Justify(s.End), s.MinHeight(d.ControlHeight())).
					Role(ui.RoleColumnHeader).Label(name).Description(note).Tooltip(note)
				h.Children(func() {
					ui.Text(name).Style(s.SingleLine(true), s.Font(theme.SerifFont), s.TextColor(k.Text))
					ui.Icon(icons.Must("info")).Style(s.Size(12, 12), s.TextColor(k.TextMuted))
				})
			}
		})
		body := ui.List(list, func(r GreeksRow) string { return r.ID }, func(r GreeksRow, _ ui.ListRow) {
			ui.Box().Style(columns, s.GapX(u*2), s.Padding(0, u*3), s.MinHeight(d.ControlHeight())).Children(func() {
				vals := [5]float64{r.Greeks.Delta, r.Greeks.Gamma, r.Greeks.Theta, r.Greeks.Vega, r.Greeks.Rho}
				ui.Text(r.Label).Style(s.SingleLine(true), s.MinHeight(d.ControlHeight())).Role(ui.RoleCell)
				for i, v := range vals {
					text := "—"
					if !math.IsNaN(v) {
						text = data.StatisticSigned(v, dec)
					}
					ui.Text(text).Style(s.JustifySelf(s.End), s.FontFeatures("tnum"), s.TextColor(k.Text)).
						Role(ui.RoleCell).Label(greekNames[i] + " " + text)
				}
			})
		}).Style(frame)
		ui.Effect(func() { body.Style(s.Height(min(float32(len(list.Get()))*d.ControlHeight(), 240))) })
		if opts.Notes {
			ui.Column().Style(s.Gap(u)).Children(func() {
				for i, name := range greekNames {
					ui.RichText(func() {
						ui.Text(name + "  ").Style(s.FontWeight(700))
						ui.Text(core.Msg("greeks_table.note_" + greekKey(i)))
					}).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
				}
			})
		}
	})
}

func greekKey(i int) string { return [5]string{"delta", "gamma", "theta", "vega", "rho"}[i] }
