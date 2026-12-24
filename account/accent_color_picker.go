package account

import (
	"fmt"
	"log/slog"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// AccentColorPickerOptions configure an AccentColorPicker.
type AccentColorPickerOptions struct {
	// Candidates defaults to the built-in court palette; read once.
	Candidates []s.Color
}

// accentPickerColors offers readable accents and marked low-contrast examples.
var accentPickerColors = []s.Color{
	s.Hex("#7D2034"), s.Hex("#355E80"), s.Hex("#326247"), s.Hex("#4B3A5A"),
	s.Hex("#805714"), s.Hex("#211C1D"), s.Hex("#AD9164"), s.Hex("#D9A5B3"),
}

// accentPickerReadable reports whether accent carries OnAccent text at 4.5:1.
func accentPickerReadable(k theme.Tokens, accent s.Color) bool {
	return theme.Contrast(k.OnAccent, accent) >= 4.5
}

// AccentColorPicker selects an accent and marks insufficient contrast.
func AccentColorPicker(color *ui.Signal[s.Color], opts AccentColorPickerOptions) ui.Element {
	if color == nil {
		panic(fmt.Sprintf("mujica: %s requires non-nil %s", "AccentColorPicker", "color signal"))
	}
	cands := opts.Candidates
	if cands == nil {
		cands = accentPickerColors
	}
	if len(cands) == 0 {
		panic("mujica: AccentColorPicker needs candidates")
	}
	k, d := core.Tokens(), core.Density()
	root := ui.Column().Style(s.Gap(d.Unit() * 2))
	return root.Children(func() {
		ui.Row().Style(s.Gap(d.Unit()*2), s.Wrap(true)).Role(ui.RoleRadioGroup).Label(core.Msg("accent_color_picker.label")).
			FocusGroup(ui.Horizontal).Children(func() {
			for _, col := range cands {
				accentPickerSwatch(root, color, col)
			}
		})
		ui.Show(func() bool {
			for _, col := range cands {
				if !accentPickerReadable(core.Resolved(), col) {
					return true
				}
			}
			return false
		}, func() {
			ui.Row().Style(s.Gap(d.Unit()), s.Align(s.Center), s.TextColor(k.TextMuted)).Children(func() {
				ui.Icon(icons.Must("triangle-alert")).Style(s.Size(12, 12))
				ui.Text(core.Msg("accent_color_picker.low_note")).Style(s.FontSize(core.FontSize(theme.CaptionSize)))
			})
		})
		ui.Show(func() bool { return !accentPickerReadable(core.Resolved(), color.Get()) }, func() {
			note := core.Msg("accent_color_picker.chosen_low")
			ui.Text(func() string { return fmt.Sprintf(note, strings.ToUpper(input.ColorPickerHex(color.Get()))) }).
				Style(s.TextColor(k.Warning), s.FontSize(core.FontSize(theme.CaptionSize))).Role(ui.RoleStatus)
		})
	})
}

func accentPickerSwatch(root ui.Element, color *ui.Signal[s.Color], col s.Color) {
	k := core.Tokens()
	low := func() bool { return !accentPickerReadable(core.Resolved(), col) }
	on := func() bool { return color.Get() == col }
	hex := strings.ToUpper(input.ColorPickerHex(col))
	note := core.Msg("accent_color_picker.low")
	sw := ui.RadioBase(color, col).Style(s.Size(36, 36), s.Align(s.Center), s.Justify(s.Center), s.Radius(theme.CardRadius)).Label(hex).
		Description(func() string {
			if low() {
				return note
			}
			return ""
		})
	sw.OnChange(func() {
		root.SetChanged()
		slog.Debug("mujica: accent_color_picker chose", "color", hex)
	})
	sw.Draw(func(p *ui.Painter, rect ui.Rect) {
		p.Fill(rect, col, theme.CardRadius)
		p.Border(rect, k.Border, 1, theme.CardRadius)
		if color.Peek() == col {
			p.Border(ui.Rect{X: rect.X - 3, Y: rect.Y - 3, W: rect.W + 6, H: rect.H + 6}, k.Text, 1.5, theme.CardRadius+3)
		}
	})
	ui.Effect(func() { color.Get(); sw.Repaint() })
	sw.Children(func() {
		mark := accentPickerMark(col)
		ui.Show(on, func() {
			ui.Icon(icons.Must("check")).Style(s.Size(16, 16), s.TextColor(mark))
		}, func() {
			ui.Show(low, func() { ui.Icon(icons.Must("triangle-alert")).Style(s.Size(14, 14), s.TextColor(mark)) })
		})
	})
}

// accentPickerMark is black or white, whichever reads on col.
func accentPickerMark(col s.Color) s.Color {
	if theme.Contrast(col, s.RGB(255, 255, 255)) >= theme.Contrast(col, s.RGB(0, 0, 0)) {
		return s.RGB(255, 255, 255)
	}
	return s.RGB(0, 0, 0)
}
