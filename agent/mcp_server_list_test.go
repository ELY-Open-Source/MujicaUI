package agent

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var mcpServersSample = []MCPServer{
	{ID: "fs", Name: "filesystem", Transport: "stdio", State: MCPConnected, Tools: 12},
	{ID: "gh", Name: "github", Transport: "http", State: MCPError, Error: "401 Unauthorized"},
	{ID: "db", Name: "postgres", Transport: "stdio", State: MCPStopped},
	{ID: "web", Name: "browser", Transport: "sse", State: MCPConnecting},
}

type mcpEvent struct {
	Server string
	Action MCPAction
}

func mcpTester(servers []MCPServer, got *[]mcpEvent, disabled bool) *ui.Tester {
	return ui.NewTester(view(func() {
		MCPServerList(func() []MCPServer { return servers }, func(id string, a MCPAction) {
			*got = append(*got, mcpEvent{id, a})
		}, MCPServerListOptions{Still: true}).Disabled(disabled)
	}), 600, 460)
}

func TestMCPServerListStatesAndActions(t *testing.T) {
	var got []mcpEvent
	tt := mcpTester(mcpServersSample, &got, false)
	for _, s := range []string{"Connected · 12 tools", "Connection failed", "401 Unauthorized", "Stopped", "Connecting"} {
		if !tt.HasText(s) {
			t.Fatalf("missing %q in %q", s, tt.Texts())
		}
	}
	_ = tt.Click("Reconnect")
	_ = tt.Click("Start")
	if len(got) != 2 || got[0].Action != MCPReconnect || got[0].Server != "gh" || got[1].Action != MCPStart || got[1].Server != "db" {
		t.Fatalf("actions %+v", got)
	}
	tt = mcpTester(mcpServersSample, &got, false)
	tt.Key(0, ui.KeyTab) // filesystem's Stop
	tt.Key(0, ui.KeyEnter)
	if len(got) != 3 || got[2].Action != MCPStop || got[2].Server != "fs" {
		t.Fatalf("keyboard stop: %+v", got)
	}
}

func TestMCPServerListDisabledAndEmpty(t *testing.T) {
	var got []mcpEvent
	tt := mcpTester(mcpServersSample, &got, true)
	_ = tt.Click("Reconnect")
	_ = tt.Click("Start")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if len(got) != 0 {
		t.Fatalf("disabled list acted: %+v", got)
	}
	tt = mcpTester(nil, &got, false)
	if !tt.HasText("No MCP servers") {
		t.Fatalf("empty: %q", tt.Texts())
	}
}

func TestMCPServerListManyServersVirtualized(t *testing.T) {
	servers := make([]MCPServer, 100000)
	for i := range servers {
		servers[i] = MCPServer{ID: fmt.Sprint(i), Name: fmt.Sprintf("server-%d", i), State: MCPConnected, Tools: i % 30}
	}
	var got []mcpEvent
	tt := mcpTester(servers, &got, false)
	if n := len(tt.Texts()); n > 300 {
		t.Fatalf("%d texts built for 100000 servers", n)
	}
}

func TestMCPServerListRejectsDuplicateIDs(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("no panic")
		}
	}()
	var got []mcpEvent
	mcpTester([]MCPServer{{ID: "a", Name: "x"}, {ID: "a", Name: "y"}}, &got, false)
}

func TestMCPServerListSnapshot(t *testing.T) {
	snapshot(t, "mcp_server_list", 560, 330, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			MCPServerList(func() []MCPServer { return mcpServersSample }, func(string, MCPAction) {}, MCPServerListOptions{Still: true})
		})
	})
}
