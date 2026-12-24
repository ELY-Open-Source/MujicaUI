package git

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// DiffStatOptions configure a DiffStat.
type DiffStatOptions struct {
	// Blocks is the ratio bar length; zero means 5.
	Blocks int
}

// DiffStat shows added and deleted counts with a ratio bar.
func DiffStat(added, deleted func() int, opts DiffStatOptions) ui.Element {
	if added == nil || deleted == nil {
		panic("mujica: DiffStat requires non-nil counts")
	}
	n := opts.Blocks
	if n == 0 {
		n = 5
	}
	if n < 0 {
		panic("mujica: DiffStat Blocks is negative")
	}
	counts := func() [2]int {
		v := [2]int{added(), deleted()}
		if v[0] < 0 || v[1] < 0 {
			panic("mujica: DiffStat counts must not be negative")
		}
		return v
	}
	ui.Untrack(counts)
	k := core.Tokens()
	u := core.Density().Unit()
	label := core.Msg("diff_stat.label")
	row := ui.Row().Style(s.Align(s.Center), s.Gap(u*2), s.NoShrink(true)).
		Label(func() string { v := counts(); return fmt.Sprintf(label, v[0], v[1]) })
	return row.Children(func() {
		ui.DynamicOn(counts, func(v [2]int) {
			plus, minus := diffStatBlocks(v[0], v[1], n)
			mono := func(text string, col s.Color) {
				ui.Text(text).Style(s.Font(theme.MonoFont), s.FontFeatures("tnum"), s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(col), s.SingleLine(true))
			}
			mono(fmt.Sprintf("+%d", v[0]), k.Success)
			mono(fmt.Sprintf("−%d", v[1]), k.Danger)
			ui.Row().Style(s.Gap(2), s.NoShrink(true)).Role(ui.RoleNone).Children(func() {
				for i := range n {
					col := k.Border
					switch {
					case i < plus:
						col = k.Success
					case i < plus+minus:
						col = k.Danger
					}
					ui.Box().Style(s.Size(8, 8), s.Radius(1), s.Background(col))
				}
			})
		})
	})
}

// diffStatBlocks splits n blocks, one at least per nonzero side.
func diffStatBlocks(added, deleted, n int) (plus, minus int) {
	total := added + deleted
	if total == 0 {
		return 0, 0
	}
	plus = int(math.Round(float64(added) / float64(total) * float64(n)))
	minus = n - plus
	if added > 0 && plus == 0 {
		plus, minus = 1, n-1
	}
	if deleted > 0 && minus == 0 && n > 1 {
		plus, minus = n-1, 1
	}
	return plus, minus
}
