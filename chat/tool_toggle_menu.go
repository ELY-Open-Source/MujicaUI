package chat

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ToolItem is one tool a ToolToggleMenu turns on or off.
type ToolItem struct {
	// ID and On are required.
	ID          string
	Label       string
	Description string
	On          *ui.Signal[bool]
	// NeedsAuth marks tools requiring caller-owned authorization.
	NeedsAuth, Authorized bool
}

// ToolToggleMenuOptions configure a ToolToggleMenu.
type ToolToggleMenuOptions struct {
	// OnAuthorize takes the ID of a tool requesting authorization.
	OnAuthorize func(id string)
}

// ToolToggleMenu displays tool switches and authorization actions; it returns the trigger, which reports each switch through OnChange.
func ToolToggleMenu[V ui.ListValue[ToolItem]](tools V, opts ToolToggleMenuOptions) ui.Element {
	if core.IsNil(tools) {
		panic("mujica: ToolToggleMenu requires non-nil tools")
	}
	read := core.List[ToolItem](tools)
	key := func(t ToolItem) string { return t.ID }
	shown := func() []ToolItem {
		all := read()
		for _, t := range all {
			if t.ID == "" || t.On == nil {
				panic("mujica: ToolItem needs ID and On")
			}
		}
		core.Unique(all, key, "mujica: ToolToggleMenu")
		return all
	}
	on := ui.NewMemo(func() int {
		n := 0
		for _, t := range shown() {
			if t.On.Get() {
				n++
			}
		}
		return n
	})
	k := core.Tokens()
	u := core.Density().Unit()
	open := ui.NewSignal(false)
	b := ui.ButtonBase()
	b.Label(func() string { return fmt.Sprintf(core.Msg("tool_toggle_menu.count"), on.Get()) })
	b.Style(s.MinHeight(theme.MinHitSize), s.Padding(0, u*2), s.Gap(u), s.Radius(theme.ControlRadius), s.TextColor(k.TextMuted),
		s.Hover(s.Background(k.SurfaceHover), s.TextColor(k.Text)),
		s.When(open.Get, s.Background(k.Selection), s.TextColor(k.Text), s.Hover(s.Background(k.Selection))))
	b.OnClick(func() {
		open.Set(!open.Peek())
		slog.Debug("mujica: tool_toggle_menu fold", "open", open.Peek())
	})
	b.Children(func() {
		ui.Icon(icons.Must("sliders-horizontal")).Style(s.Size(16, 16))
		ui.Show(func() bool { return on.Get() > 0 }, func() {
			ui.Text(func() string { return fmt.Sprint(on.Get()) }).Style(s.FontFeatures("tnum"), s.FontWeight(600), s.TextColor(k.AccentText), s.SingleLine(true))
		})
	})
	core.CloseBlocked(b, open, nil, func() {
		overlay.Popover(b, open, overlay.PopoverOptions{Title: func() string { return core.Msg("tool_toggle_menu.label") }, Width: 320}, func() {
			ui.For(shown, key, func(t ToolItem) { toolToggleRow(b, t, opts) })
		})
	})
	return b
}

// toolToggleRow displays a switch or authorization action.
func toolToggleRow(root ui.Element, t ToolItem, opts ToolToggleMenuOptions) {
	k := core.Tokens()
	u := core.Density().Unit()
	small := core.FontSize(theme.CaptionSize)
	locked := t.NeedsAuth && !t.Authorized
	ui.Row().Style(s.Gap(u*3), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Row().Style(s.Gap(u), s.Align(s.Center), s.MinHeight(core.Density().ControlHeight())).Children(func() {
				if locked {
					ui.Text(t.Label).Style(s.FontWeight(600), s.SingleLine(true))
				} else {
					input.Switch(t.On, t.Label, input.SwitchOptions{}).OnChange(func() {
						slog.Debug("mujica: tool_toggle_menu", "changed", t.ID)
						root.SetChanged()
					})
				}
				if t.NeedsAuth {
					icon := "key-round"
					if t.Authorized {
						icon = "shield-check"
					}
					ui.Icon(icons.Must(icon)).Style(s.Size(14, 14), s.TextColor(k.Warning)).Label(core.Msg("tool_toggle_menu.needs_auth"))
				}
			})
			if t.Description != "" {
				ui.Text(t.Description).Style(s.FontSize(small), s.TextColor(k.TextMuted))
			}
			if locked {
				ui.Text(core.Msg("tool_toggle_menu.needs_auth")).Style(s.FontSize(small), s.TextColor(k.Warning))
			}
		})
		if locked {
			full := fmt.Sprintf(core.Msg("tool_toggle_menu.authorize"), t.Label)
			input.Button(core.Msg("tool_toggle_menu.authorize_short"), func() {
				slog.Debug("mujica: tool_toggle_menu", "authorize", t.ID)
				if opts.OnAuthorize != nil {
					opts.OnAuthorize(t.ID)
				}
			}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Outline }, Label: full})
		}
	})
}
