package media

import (
	"log/slog"
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// playbackRates are the default choices, 0.5× to 2×.
var playbackRates = []float64{0.5, 0.75, 1, 1.25, 1.5, 2}

// PlaybackSpeedControlOptions configure a PlaybackSpeedControl.
type PlaybackSpeedControlOptions struct {
	// Rates are the ascending choices; nil means 0.5× to 2×.
	Rates []float64
}

// PlaybackSpeedControl chooses rate from Rates in a drop-down.
func PlaybackSpeedControl(rate *ui.Signal[float64], opts PlaybackSpeedControlOptions) ui.Element {
	rates := opts.Rates
	if rates == nil {
		rates = playbackRates
	}
	if len(rates) == 0 || !slices.IsSorted(rates) || rates[0] <= 0 {
		panic("mujica: PlaybackSpeedControl needs positive Rates in ascending order")
	}
	need(rate, "mujica: PlaybackSpeedControl requires non-nil value signal")
	ui.Effect(func() {
		if !slices.Contains(rates, rate.Get()) {
			panic("mujica: PlaybackSpeedControl rate is not one of Rates")
		}
	})
	options := make([]input.SelectOption[float64], len(rates))
	for i, r := range rates {
		options[i] = input.SelectOption[float64]{Value: r, Label: playbackLabel(r)}
	}
	el := input.Select(rate, options, input.SelectOptions{Label: core.Msg("playback_speed_control.label")})
	el.Style(s.MinWidth(88), s.Width(96))
	el.OnChange(func() { slog.Debug("mujica: playback_speed changed", "rate", rate.Peek()) })
	return el
}

// playbackLabel writes a rate as "1.25×".
func playbackLabel(r float64) string { return strconv.FormatFloat(r, 'f', -1, 64) + "×" }
