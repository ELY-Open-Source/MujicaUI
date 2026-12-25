package agent

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
)

// ArtifactVersion is one saved version of an artifact.
type ArtifactVersion struct {
	Label string
	Note  string
}

// ArtifactVersionSwitcherOptions configure an ArtifactVersionSwitcher.
type ArtifactVersionSwitcherOptions struct {
	// OnCompare asks to diff current against the previous version.
	OnCompare func()
}

// ArtifactVersionSwitcher steps between artifact versions.
func ArtifactVersionSwitcher[V ui.ListValue[ArtifactVersion]](current *ui.Signal[int], versions V, opts ArtifactVersionSwitcherOptions) ui.Element {
	const need = "mujica: ArtifactVersionSwitcher needs versions and a current index inside them"
	read := core.List[ArtifactVersion](versions)
	if current == nil || read == nil {
		panic(need)
	}
	type shown struct {
		i, n     int
		v        ArtifactVersion
		previous string
	}
	at := ui.NewMemo(func() shown {
		all, i := read(), current.Get()
		if len(all) == 0 || i < 0 || i >= len(all) {
			panic(need)
		}
		for j, v := range all {
			if v.Label == "" {
				panic(fmt.Sprintf("mujica: ArtifactVersionSwitcher version %d needs a Label", j))
			}
		}
		out := shown{i: i, n: len(all), v: all[i]}
		if i > 0 {
			out.previous = all[i-1].Label
		}
		return out
	})
	u := core.Density().Unit()
	count, compare := core.Msg("artifact_version_switcher.count"), core.Msg("artifact_version_switcher.compare")
	root := ui.Row().Style(s.NoShrink(true), s.Gap(u*2), s.Align(s.Center)).Label(core.Msg("artifact_version_switcher.label"))
	var older, diff ui.Element
	move := func(d int) {
		if to := current.Peek() + d; to >= 0 && to < at.Peek().n {
			// Compare goes at the first, dropping focus and arrows.
			if to == 0 && diff.Focused() {
				older.Focus()
			}
			current.Set(to)
			slog.Debug("mujica: artifact_version_switcher event", "current", to)
			root.SetChanged()
		}
	}
	root.OnShortcut(0, ui.KeyLeft, func() { move(-1) })
	root.OnShortcut(0, ui.KeyRight, func() { move(1) })
	// A focused button only looks off: Disabled drops focus.
	stay := func(b ui.Element, off func() bool) {
		held := func() bool { return off() && b.Focused() }
		clear := s.Background(s.Palette.Surface.Alpha(0))
		b.Disabled(func() bool { return off() && !b.Focused() }).AccessDisabled(off).
			Style(s.When(held, s.Opacity(0.5), s.Hover(clear, s.TextColor(s.Palette.TextMuted)), s.Pressed(clear, s.TextColor(s.Palette.TextMuted))))
	}
	return root.Children(func() {
		older = core.IconAction(icons.Must("chevron-left"), core.Msg("artifact_version_switcher.older"), func() { move(-1) })
		stay(older, func() bool { return at.Get().i == 0 })
		label := func() string { return at.Get().v.Label }
		ui.Column().Style(s.Shrink(1)).Role(ui.RoleStatus).Label(label).Children(func() {
			ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
				ui.Text(label).Style(s.FontWeight(600), s.SingleLine(true))
				AgentCaption(func() string { return fmt.Sprintf(count, at.Get().i+1, at.Get().n) })
			})
			ui.Show(func() bool { return at.Get().v.Note != "" }, func() {
				AgentCaption(func() string { return at.Get().v.Note }).Style(s.SingleLine(true))
			})
		})
		newer := core.IconAction(icons.Must("chevron-right"), core.Msg("artifact_version_switcher.newer"), func() { move(1) })
		stay(newer, func() bool { return at.Get().i == at.Get().n-1 })
		ui.Show(func() bool { return at.Get().i > 0 }, func() {
			diff = AgentToggle(func() string { return fmt.Sprintf(compare, at.Get().previous) }, "arrow-up-down", func() {
				slog.Debug("mujica: artifact_version_switcher event", "current", current.Peek(), "compare", true)
				if opts.OnCompare != nil {
					opts.OnCompare()
				}
			})
		})
	})
}
