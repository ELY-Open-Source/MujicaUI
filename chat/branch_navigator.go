package chat

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// BranchNavigator switches among count branches of a message, showing "< 2 / 3 >"; Left and Right step.
func BranchNavigator(index *ui.Signal[int], count func() int) ui.Element {
	if index == nil {
		panic("mujica: BranchNavigator requires non-nil index")
	}
	if count == nil {
		panic("mujica: BranchNavigator requires non-nil count")
	}
	n := ui.NewMemo(func() int {
		n, i := count(), index.Get()
		if n < 1 || i < 0 || i >= n {
			panic("mujica: BranchNavigator needs 0 <= index < count")
		}
		return n
	})
	c, k := ui.Current(), core.Tokens()
	label := func() string { return fmt.Sprintf(core.Msg("branch_navigator.label"), index.Get()+1, n.Get()) }
	root := ui.Row().Focusable().Style(s.Align(s.Center), s.Radius(theme.ControlRadius)).Role(ui.RoleGroup).Label(label)
	step := func(d int) {
		if i := index.Peek() + d; i >= 0 && i < n.Peek() && i != index.Peek() {
			index.Set(i)
			root.SetChanged()
			c.Announce(fmt.Sprintf(core.Msg("branch_navigator.label"), i+1, n.Peek()))
			slog.Debug("mujica: branch_navigator change", "index", i)
		}
	}
	root.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 {
			return false
		}
		switch ev.Key {
		case ui.KeyLeft:
			step(-1)
		case ui.KeyRight:
			step(1)
		case ui.KeyHome:
			step(-index.Peek())
		case ui.KeyEnd:
			step(n.Peek() - 1 - index.Peek())
		default:
			return false
		}
		return true
	})
	return root.Children(func() {
		input.NumberInputButton("chevron-left", core.Msg("branch_navigator.previous"), func() bool { return index.Get() > 0 }, func() { step(-1) })
		ui.Text(func() string { return fmt.Sprintf("%d / %d", index.Get()+1, n.Get()) }).
			Style(s.FontFeatures("tnum"), s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.SingleLine(true))
		input.NumberInputButton("chevron-right", core.Msg("branch_navigator.next"), func() bool { return index.Get() < n.Get()-1 }, func() { step(1) })
	})
}
