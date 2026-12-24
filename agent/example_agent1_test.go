//go:build mujica_old

package agent_test

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/agent"
	"github.com/ELY-Open-Source/MujicaUI/core"
)

func ExamplePermissionPrompt() {
	open := true
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := agent.PermissionPrompt(c, &open, agent.PermissionPromptOptions{
			Title: "Write to the ledger?", Scope: "Write access to ~/court/ledger",
		})
		if r.Choice == agent.PermissionAllowAlways {
			fmt.Println("remember the grant")
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleAgentStepList() {
	steps := []agent.AgentStep{
		{ID: "read", Title: "Read the guest list", State: agent.AgentDone, Duration: time.Second},
		{ID: "seat", Title: "Assign the seats", State: agent.AgentFailed, Detail: "Table 4 is full."},
		{ID: "send", Title: "Send invitations", State: agent.AgentPending},
	}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if r := agent.AgentStepList(c, steps, agent.AgentStepListOptions{}); r.Retry != "" {
			fmt.Println("retry", r.Retry)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleAgentStatus() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		agent.AgentStatus(c, agent.AgentWaiting, agent.AgentStatusOptions{})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleAgentProgress() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		agent.AgentProgress(c, 0.4, agent.AgentProgressOptions{Action: "Reading ledger.md"})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleScreenshotStream() {
	var st agent.ScreenshotStreamState
	var frames []agent.ScreenshotFrame // appended as the agent captures them
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		agent.ScreenshotStream(c, &st, frames, agent.ScreenshotStreamOptions{})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleArtifactVersionSwitcher() {
	current := 1
	versions := []agent.ArtifactVersion{{Label: "v1", Note: "First draft"}, {Label: "v2", Note: "Added music"}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if agent.ArtifactVersionSwitcher(c, &current, versions, agent.ArtifactVersionSwitcherOptions{}).Compare {
			fmt.Println("diff v1 and v2")
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleSandboxStatus() {
	info := agent.SandboxInfo{Name: "sandbox-7", State: agent.SandboxRunning,
		Resources: []agent.SandboxResource{{Name: "CPU", Used: 1.5, Limit: 2, Unit: "cores"}}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		agent.SandboxStatus(c, info, agent.SandboxStatusOptions{})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleMCPServerList() {
	servers := []agent.MCPServer{{ID: "fs", Name: "filesystem", Transport: "stdio", State: agent.MCPConnected, Tools: 12}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if r := agent.MCPServerList(c, servers, agent.MCPServerListOptions{}); r.Action == agent.MCPStop {
			fmt.Println("stop", r.Server)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleMemoryPanel() {
	entries := []agent.MemoryEntry{{ID: "1", Text: "Lady Sakiko prefers the east wing.", Source: "Chat"}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if r := agent.MemoryPanel(c, &entries, agent.MemoryPanelOptions{}); r.Deleted != "" {
			fmt.Println("forget", r.Deleted)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleHumanInputRequest() {
	answer := ""
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := agent.HumanInputRequest(c, &answer, agent.HumanInputRequestOptions{
			Question: "Which hall?", Options: []string{"East wing", "Great hall"}, AllowFree: true,
		})
		if r.Submitted {
			fmt.Println("reply", answer)
		}
	}
	ui.Render(view, 400, 300, 1)
}
