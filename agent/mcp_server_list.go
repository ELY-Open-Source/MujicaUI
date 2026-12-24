package agent

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// MCPState is a server connection; zero is stopped.
type MCPState int

const (
	MCPStopped MCPState = iota
	MCPConnecting
	MCPConnected
	MCPError
)

// MCPServer is one configured MCP server; the caller owns it.
type MCPServer struct {
	ID        string
	Name      string
	Transport string
	State     MCPState
	Tools     int
	// Error explains MCPError.
	Error string
}

// MCPAction is a list request; zero is none.
type MCPAction int

const (
	MCPNone MCPAction = iota
	MCPStart
	MCPStop
	MCPReconnect
)

// MCPServerListOptions configure an MCPServerList.
type MCPServerListOptions struct {
	// MaxHeight caps the scrolling list; zero means 360.
	MaxHeight float32
	Still     bool
}

// MCPServerList lists MCP servers with start, stop and reconnect.
func MCPServerList[V ui.ListValue[MCPServer]](servers V, onAction func(server string, action MCPAction), opts MCPServerListOptions) ui.Element {
	read := core.List[MCPServer](servers)
	if read == nil {
		panic("mujica: MCPServerList requires non-nil servers")
	}
	if onAction == nil {
		panic("mujica: MCPServerList requires non-nil onAction")
	}
	if opts.MaxHeight < 0 {
		panic("mujica: MCPServerList MaxHeight is negative")
	}
	maxH := opts.MaxHeight
	if maxH == 0 {
		maxH = 360
	}
	checked := ui.NewMemoFunc(func() []MCPServer {
		v := read()
		seen := map[string]bool{}
		for i, m := range v {
			if m.ID == "" || m.Name == "" || seen[m.ID] || m.Tools < 0 || m.State < MCPStopped || m.State > MCPError {
				panic(fmt.Sprintf("mujica: MCPServerList server %d needs a unique ID, a Name, a known State and Tools >= 0", i))
			}
			seen[m.ID] = true
		}
		return v
	}, nil)
	ids, at := agentByID(checked.Get, func(m MCPServer) string { return m.ID })
	k := core.Tokens()
	root := ui.Column().Style(s.NoShrink(true)).Label(core.Msg("mcp_server_list.label"))
	return root.Children(func() {
		ui.Show(func() bool { return len(checked.Get()) == 0 }, func() {
			AgentCaption(core.Msg("mcp_server_list.empty"))
		}, func() {
			AgentRows(ids, agentSame, func(id string) {
				mcpServerRow(at(id), opts.Still, func(a MCPAction) {
					slog.Debug("mujica: mcp_server_list action", "server", id, "action", int(a))
					onAction(id, a)
				})
			}).Style(s.Shrink(1), s.MaxHeight(maxH), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border),
				s.Radius(theme.CardRadius)).Dividers(s.Rule{Width: theme.BorderWidth, Color: k.Border})
		})
	})
}

// mcpServerRow builds one server; act takes its pressed action.
func mcpServerRow(server func() MCPServer, still bool, act func(MCPAction)) {
	k := core.Tokens()
	d := core.Density()
	u := d.Unit()
	words := [...]string{core.Msg("mcp_server_list.stopped"), core.Msg("mcp_server_list.connecting"),
		core.Msg("mcp_server_list.connected"), core.Msg("mcp_server_list.error")}
	tools := core.Msg("mcp_server_list.tools")
	state := func() MCPState { return server().State }
	name := func() string { return server().Name }
	ui.Row().Style(s.Gap(u*3), s.Align(s.Center), s.MinHeight(d.ControlHeight()+u*2), s.Padding(u*2, u*3)).
		Label(func() string { return name() + ", " + words[state()] }).Children(func() {
		ui.DynamicOn(state, func(v MCPState) {
			switch v {
			case MCPConnecting:
				agentFixed(AgentRunning, 16, still)
			case MCPConnected:
				agentFixed(AgentDone, 16, still)
			case MCPError:
				agentFixed(AgentFailed, 16, still)
			default:
				ui.Icon(icons.Must("wifi-off")).Style(s.Size(16, 16), s.TextColor(k.TextMuted))
			}
		})
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(u/2)).Children(func() {
			ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
				ui.Text(name).Style(s.FontWeight(600), s.SingleLine(true))
				AgentCaption(func() string { return server().Transport }).Style(s.Font(theme.MonoFont))
			})
			AgentCaption(func() string {
				line := words[state()]
				if state() == MCPConnected {
					line += " · " + fmt.Sprintf(tools, server().Tools)
				}
				return line
			})
			ui.Show(func() bool { return state() == MCPError && server().Error != "" }, func() {
				ui.Text(func() string { return server().Error }).
					Style(s.TextColor(k.Danger), s.FontSize(core.FontSize(theme.CaptionSize))).Selectable()
			})
		})
		ui.Show(func() bool { return state() == MCPError }, func() {
			input.Button(core.Msg("mcp_server_list.reconnect"), func() { act(MCPReconnect) },
				input.ButtonOptions{Variant: agentVariant(input.Outline)})
		})
		start, stop := core.Msg("mcp_server_list.start"), core.Msg("mcp_server_list.stop")
		input.Button(func() string {
			if state() == MCPStopped {
				return start
			}
			return stop
		}, func() {
			if server().State == MCPStopped {
				act(MCPStart)
				return
			}
			act(MCPStop)
		}, input.ButtonOptions{Variant: agentVariant(input.Secondary)})
	})
}
