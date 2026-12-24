package agent_test

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/agent"
	"github.com/ELY-Open-Source/MujicaUI/core"
)

func ExamplePermissionPrompt() {
	open := ui.NewSignal(true)
	view := func() {
		agent.PermissionPrompt(open, agent.PermissionPromptOptions{
			Title: "Write to the ledger?", Scope: "Write access to ~/court/ledger",
			OnAction: func(id string) {
				if id == agent.PermissionAllowAlways {
					fmt.Println("remember the grant")
				}
			},
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleAgentStepList() {
	steps := []agent.AgentStep{
		{ID: "read", Title: "Read the guest list", State: agent.AgentDone, Duration: time.Second},
		{ID: "seat", Title: "Assign the seats", State: agent.AgentFailed, Detail: "Table 4 is full."},
		{ID: "send", Title: "Send invitations", State: agent.AgentPending},
	}
	view := func() {
		agent.AgentStepList(steps, agent.AgentStepListOptions{
			OnRetry: func(id string) { fmt.Println("retry", id) },
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleAgentStatus() {
	state := ui.NewSignal(agent.AgentWaiting)
	view := func() {
		agent.AgentStatus(state.Get, agent.AgentStatusOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleAgentProgress() {
	done := ui.NewSignal(0.4)
	view := func() {
		agent.AgentProgress(done, agent.AgentProgressOptions{
			Action: func() string { return "Reading ledger.md" },
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleScreenshotStream() {
	st := ui.NewSignal(agent.ScreenshotStreamState{})
	frames := ui.NewSignalFunc([]agent.ScreenshotFrame(nil), nil) // appended as the agent captures them
	view := func() {
		agent.ScreenshotStream(st, frames, agent.ScreenshotStreamOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleArtifactVersionSwitcher() {
	current := ui.NewSignal(1)
	versions := []agent.ArtifactVersion{{Label: "v1", Note: "First draft"}, {Label: "v2", Note: "Added music"}}
	view := func() {
		agent.ArtifactVersionSwitcher(current, versions, agent.ArtifactVersionSwitcherOptions{
			OnCompare: func() { fmt.Println("diff v1 and v2") },
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleSandboxStatus() {
	info := agent.SandboxInfo{Name: "sandbox-7", State: agent.SandboxRunning,
		Resources: []agent.SandboxResource{{Name: "CPU", Used: 1.5, Limit: 2, Unit: "cores"}}}
	view := func() {
		agent.SandboxStatus(func() agent.SandboxInfo { return info }, agent.SandboxStatusOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleMCPServerList() {
	servers := []agent.MCPServer{{ID: "fs", Name: "filesystem", Transport: "stdio", State: agent.MCPConnected, Tools: 12}}
	view := func() {
		agent.MCPServerList(servers, func(server string, action agent.MCPAction) {
			if action == agent.MCPStop {
				fmt.Println("stop", server)
			}
		}, agent.MCPServerListOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleMemoryPanel() {
	entries := ui.NewSignalFunc([]agent.MemoryEntry{{ID: "1", Text: "Lady Sakiko prefers the east wing.", Source: "Chat"}}, nil)
	view := func() {
		agent.MemoryPanel(entries, agent.MemoryPanelOptions{
			OnDelete: func(id string) { fmt.Println("forget", id) },
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleHumanInputRequest() {
	answer := ui.NewSignal("")
	view := func() {
		agent.HumanInputRequest(answer, func() { fmt.Println("reply", answer.Peek()) }, agent.HumanInputRequestOptions{
			Question: "Which hall?", Options: []string{"East wing", "Great hall"}, AllowFree: true,
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}
