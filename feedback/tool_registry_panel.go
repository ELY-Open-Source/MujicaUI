package feedback

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ToolParam is a parameter in a tool's input schema.
type ToolParam struct {
	Name        string
	Type        string
	Required    bool
	Description string
}

// AgentTool is a callable tool; the caller keeps Enabled.
type AgentTool struct {
	Name        string
	Description string
	Enabled     bool
	Params      []ToolParam
}

// ToolRegistryPanelOptions configure a ToolRegistryPanel.
type ToolRegistryPanelOptions struct {
	// Version follows and changes when tools are edited in place.
	Version func() int
	// OnToggle runs as a tool is switched; the caller applies it.
	OnToggle func(name string, on bool)
	// OnSubmit runs on Enter or a double click on an item.
	OnSubmit func(item AgentTool)
}

// ToolRegistryPanel lists tools with switches and a schema preview; selected is the chosen tool's name.
func ToolRegistryPanel[V ui.ListValue[AgentTool]](selected *ui.Signal[string], tools V, opts ToolRegistryPanelOptions) ui.Element {
	if selected == nil {
		panic("mujica: ToolRegistryPanel requires non-nil selected")
	}
	if core.IsNil(tools) {
		panic("mujica: ToolRegistryPanel requires non-nil tools")
	}
	read, version := core.List[AgentTool](tools), option(opts.Version)
	type registry struct {
		all    []AgentTool
		byName map[string]AgentTool
	}
	index := ui.NewMemoFunc(func() *registry {
		version()
		all := read()
		byName := make(map[string]AgentTool, len(all))
		for _, t := range all {
			if _, exists := byName[t.Name]; t.Name == "" || exists {
				panic("mujica: AgentTool needs a unique Name")
			}
			byName[t.Name] = t
		}
		return &registry{all, byName}
	}, nil)
	k := core.Tokens()
	u := core.Density().Unit()
	empty, enable, choose := core.Msg("tool_registry_panel.empty"), core.Msg("tool_registry_panel.enable"), core.Msg("tool_registry_panel.choose")
	row := ui.Row().Style(s.Align(s.Stretch), s.Gap(u*3))
	name := func(t AgentTool) string { return t.Name }
	return row.Children(func() {
		ui.Column().Style(s.Width(300), s.Shrink(0), s.Align(s.Stretch)).Children(func() {
			list := data.List(selected, func() []AgentTool { return index.Get().all }, data.ListOptions[AgentTool, string]{
				Key: name, Label: name, Empty: func() string { return empty }, OnSubmit: opts.OnSubmit,
			}, func(first AgentTool) {
				now := func() AgentTool {
					if t, ok := index.Get().byName[first.Name]; ok {
						return t
					}
					return first
				}
				ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					ui.Text(first.Name).Style(s.Font(theme.MonoFont), s.FontWeight(600), s.SingleLine(true))
					ui.Text(func() string { return now().Description }).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.SingleLine(true))
				})
				on := ui.NewSignal(ui.Untrack(now).Enabled)
				ui.Watch(func() bool { return now().Enabled }, func(v, _ bool) { on.Set(v) })
				sw := input.Switch(on, "", input.SwitchOptions{}).Label(fmt.Sprintf(enable, first.Name))
				sw.OnChange(func() {
					v := on.Peek()
					slog.Debug("mujica: tool registry toggle", "tool", first.Name, "on", v)
					if opts.OnToggle != nil {
						opts.OnToggle(first.Name, v)
					}
					// The caller owns Enabled.
					on.Set(ui.Untrack(now).Enabled)
				})
			})
			list.Style(s.Grow(1))
			list.OnChange(func() { row.SetChanged() })
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(u*2), s.Padding(u*3, u*4), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border),
			s.Radius(theme.CardRadius)).Children(func() {
			chosen := ui.NewMemo(func() string {
				if _, ok := index.Get().byName[selected.Get()]; ok {
					return selected.Get()
				}
				return ""
			})
			ui.DynamicOn(chosen.Get, func(n string) {
				if n == "" {
					ui.Text(choose).Style(s.TextColor(k.TextMuted))
					return
				}
				toolSchema(func() AgentTool { return index.Get().byName[n] })
			})
		})
	})
}

// toolSchema previews a tool's parameters as a typed list.
func toolSchema(tool func() AgentTool) {
	k := core.Tokens()
	u := core.Density().Unit()
	small := core.FontSize(theme.CaptionSize)
	none, required := core.Msg("tool_registry_panel.no_params"), core.Msg("tool_registry_panel.required")
	ui.Text(func() string { return tool().Name }).Style(s.Font(theme.SerifFont), s.FontWeight(600), s.FontSize(core.FontSize(theme.H3Size)))
	ui.Show(func() bool { return tool().Description != "" }, func() {
		ui.Text(func() string { return tool().Description }).Style(s.TextColor(k.TextMuted))
	})
	ui.Box().Style(s.Height(1), s.Background(k.Ornament)).Role(ui.RoleNone)
	ui.Show(func() bool { return len(tool().Params) == 0 }, func() {
		ui.Text(none).Style(s.TextColor(k.TextMuted))
	}, func() {
		ui.Column().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.List(func() []ToolParam { return tool().Params }, func(p ToolParam) string { return p.Name }, func(p ToolParam, _ ui.ListRow) {
				ui.Column().Style(s.Gap(2), s.MinHeight(core.Density().ControlHeight())).Children(func() {
					ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
						ui.Text(p.Name).Style(s.Font(theme.MonoFont), s.FontWeight(600))
						ui.Text(p.Type).Style(s.Font(theme.MonoFont), s.FontSize(small), s.TextColor(k.Info))
						if p.Required {
							ui.Text(required).Style(s.FontSize(small), s.TextColor(k.AccentText), s.PaddingX(u), s.BorderWidth(theme.BorderWidth),
								s.BorderColor(k.AccentText), s.Radius(theme.ControlRadius))
						}
					})
					if p.Description != "" {
						ui.Text(p.Description).Style(s.FontSize(small), s.TextColor(k.TextMuted))
					}
				})
			}).Style(s.Grow(1), s.MinHeight(0))
		})
	})
}
