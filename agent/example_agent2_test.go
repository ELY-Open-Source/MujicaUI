package agent_test

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/agent"
	"github.com/ELY-Open-Source/MujicaUI/core"
)

func ExampleToolCallCard() {
	call := agent.ToolCall{ID: "1", Name: "read_file", Args: "{\"path\":\"ledger.md\"}",
		Result: "{\"lines\":40}", State: agent.AgentDone, Duration: 420 * time.Millisecond}
	view := func() {
		agent.ToolCallCard(func() agent.ToolCall { return call }, agent.ToolCallCardOptions{OpenArgs: true})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleToolCallGroup() {
	open := ui.NewSignal(false)
	calls := []agent.ToolCall{
		{ID: "a", Name: "list_dir", State: agent.AgentDone, Duration: 300 * time.Millisecond},
		{ID: "b", Name: "read_file", State: agent.AgentFailed, Error: "not found"},
	}
	view := func() {
		agent.ToolCallGroup(open, calls, agent.ToolCallGroupOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleToolApprovalDialog() {
	open := ui.NewSignal(true)
	view := func() {
		agent.ToolApprovalDialog(open, agent.ToolApprovalOptions{
			Tool: "delete_files", Args: "{\"glob\":\"*.tmp\"}", Reason: "Clean the build folder.",
			OnAction: func(id string) {
				if id == agent.ToolAllow {
					fmt.Println("run the tool")
				}
			},
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleAgentPlan() {
	items := ui.NewSignalFunc([]agent.PlanItem{
		{ID: "a", Text: "Read the guest list", State: agent.AgentDone},
		{ID: "b", Text: "Assign the seats", State: agent.AgentRunning},
		{ID: "c", Text: "Order the flowers"},
	}, nil)
	view := func() {
		agent.AgentPlan(items, agent.AgentPlanOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleSubAgentTree() {
	agents := []agent.SubAgent{{ID: "lead", Name: "Steward", State: agent.AgentRunning, Children: []agent.SubAgent{
		{ID: "cook", Name: "Cook", Task: "Plan the menu", State: agent.AgentWaiting},
	}}}
	view := func() {
		agent.SubAgentTree(agents, agent.SubAgentTreeOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleFileChangeCard() {
	decision := ui.NewSignal(agent.FilePending)
	change := agent.FileChange{Path: "ledger.md", Old: "Guests: 40\n", New: "Guests: 42\n"}
	view := func() {
		agent.FileChangeCard(decision, func() agent.FileChange { return change }, agent.FileChangeCardOptions{
			OnOpenDiff: func() { fmt.Println("open the full diff") },
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleMultiFileDiffReview() {
	files := []agent.FileChange{
		{Path: "ledger.md", Old: "Guests: 40\n", New: "Guests: 42\n"},
		{Path: "menu.md", Old: "soup\n", New: "soup\ntart\n"},
	}
	decisions := ui.NewSignalFunc(make([]agent.FileDecision, len(files)), nil)
	view := func() {
		agent.MultiFileDiffReview(decisions, files, agent.MultiFileDiffReviewOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleCommandExecutionCard() {
	run := agent.CommandRun{Command: "go test ./...", Dir: "~/court", Running: true, Output: "\x1b[32mok\x1b[0m court\n"}
	view := func() {
		agent.CommandExecutionCard(func() agent.CommandRun { return run }, agent.CommandExecutionCardOptions{
			OnAbort: func() { fmt.Println("abort the process") },
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleArtifactPanel() {
	art := agent.Artifact{Title: "seating.go", Language: "go", Content: "package court\n"}
	view := func() {
		agent.ArtifactPanel(func() agent.Artifact { return art }, agent.ArtifactPanelOptions{
			OnExport: func() { fmt.Println("save the file") },
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleCheckpointList() {
	current := ui.NewSignal("c2")
	points := []agent.Checkpoint{{ID: "c2", Label: "Menu drafted"}, {ID: "c1", Label: "Start"}}
	view := func() {
		list := agent.CheckpointList(current, points, agent.CheckpointListOptions{})
		list.OnChange(func() { fmt.Println("restore", current.Peek()) })
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}
