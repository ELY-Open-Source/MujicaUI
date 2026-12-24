package main

// Code snippets of the Agent pages, the same as their compiled Examples.

const toolCallCardCode = `call := agent.ToolCall{ID: "1", Name: "read_file", Args: "{\"path\":\"ledger.md\"}",
	Result: "{\"lines\":40}", State: agent.AgentDone, Duration: 420 * time.Millisecond}
view := func() {
	agent.ToolCallCard(func() agent.ToolCall { return call }, agent.ToolCallCardOptions{OpenArgs: true})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const toolCallGroupCode = `open := ui.NewSignal(false)
calls := []agent.ToolCall{
	{ID: "a", Name: "list_dir", State: agent.AgentDone, Duration: 300 * time.Millisecond},
	{ID: "b", Name: "read_file", State: agent.AgentFailed, Error: "not found"},
}
view := func() {
	agent.ToolCallGroup(open, calls, agent.ToolCallGroupOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const toolApprovalDialogCode = `open := ui.NewSignal(true)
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
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const permissionPromptCode = `open := ui.NewSignal(true)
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
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const agentStepListCode = `steps := []agent.AgentStep{
	{ID: "read", Title: "Read the guest list", State: agent.AgentDone, Duration: time.Second},
	{ID: "seat", Title: "Assign the seats", State: agent.AgentFailed, Detail: "Table 4 is full."},
	{ID: "send", Title: "Send invitations", State: agent.AgentPending},
}
view := func() {
	agent.AgentStepList(steps, agent.AgentStepListOptions{
		OnRetry: func(id string) { fmt.Println("retry", id) },
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const agentPlanCode = `items := ui.NewSignalFunc([]agent.PlanItem{
	{ID: "a", Text: "Read the guest list", State: agent.AgentDone},
	{ID: "b", Text: "Assign the seats", State: agent.AgentRunning},
	{ID: "c", Text: "Order the flowers"},
}, nil)
view := func() {
	agent.AgentPlan(items, agent.AgentPlanOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const agentStatusCode = `state := ui.NewSignal(agent.AgentWaiting)
view := func() {
	agent.AgentStatus(state.Get, agent.AgentStatusOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const agentProgressCode = `done := ui.NewSignal(0.4)
view := func() {
	agent.AgentProgress(done, agent.AgentProgressOptions{
		Action: func() string { return "Reading ledger.md" },
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const subAgentTreeCode = `agents := []agent.SubAgent{{ID: "lead", Name: "Steward", State: agent.AgentRunning, Children: []agent.SubAgent{
	{ID: "cook", Name: "Cook", Task: "Plan the menu", State: agent.AgentWaiting},
}}}
view := func() {
	agent.SubAgentTree(agents, agent.SubAgentTreeOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const fileChangeCardCode = `decision := ui.NewSignal(agent.FilePending)
change := agent.FileChange{Path: "ledger.md", Old: "Guests: 40\n", New: "Guests: 42\n"}
view := func() {
	agent.FileChangeCard(decision, func() agent.FileChange { return change }, agent.FileChangeCardOptions{
		OnOpenDiff: func() { fmt.Println("open the full diff") },
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const multiFileDiffReviewCode = `files := []agent.FileChange{
	{Path: "ledger.md", Old: "Guests: 40\n", New: "Guests: 42\n"},
	{Path: "menu.md", Old: "soup\n", New: "soup\ntart\n"},
}
decisions := ui.NewSignalFunc(make([]agent.FileDecision, len(files)), nil)
view := func() {
	agent.MultiFileDiffReview(decisions, files, agent.MultiFileDiffReviewOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const commandExecutionCardCode = `run := agent.CommandRun{Command: "go test ./...", Dir: "~/court", Running: true, Output: "\x1b[32mok\x1b[0m court\n"}
view := func() {
	agent.CommandExecutionCard(func() agent.CommandRun { return run }, agent.CommandExecutionCardOptions{
		OnAbort: func() { fmt.Println("abort the process") },
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const screenshotStreamCode = `st := ui.NewSignal(agent.ScreenshotStreamState{})
frames := ui.NewSignalFunc([]agent.ScreenshotFrame(nil), nil) // appended as the agent captures them
view := func() {
	agent.ScreenshotStream(st, frames, agent.ScreenshotStreamOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const artifactPanelCode = `art := agent.Artifact{Title: "seating.go", Language: "go", Content: "package court\n"}
view := func() {
	agent.ArtifactPanel(func() agent.Artifact { return art }, agent.ArtifactPanelOptions{
		OnExport: func() { fmt.Println("save the file") },
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const artifactVersionSwitcherCode = `current := ui.NewSignal(1)
versions := []agent.ArtifactVersion{{Label: "v1", Note: "First draft"}, {Label: "v2", Note: "Added music"}}
view := func() {
	agent.ArtifactVersionSwitcher(current, versions, agent.ArtifactVersionSwitcherOptions{
		OnCompare: func() { fmt.Println("diff v1 and v2") },
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const sandboxStatusCode = `info := agent.SandboxInfo{Name: "sandbox-7", State: agent.SandboxRunning,
	Resources: []agent.SandboxResource{{Name: "CPU", Used: 1.5, Limit: 2, Unit: "cores"}}}
view := func() {
	agent.SandboxStatus(func() agent.SandboxInfo { return info }, agent.SandboxStatusOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const mcpServerListCode = `servers := []agent.MCPServer{{ID: "fs", Name: "filesystem", Transport: "stdio", State: agent.MCPConnected, Tools: 12}}
view := func() {
	agent.MCPServerList(servers, func(server string, action agent.MCPAction) {
		if action == agent.MCPStop {
			fmt.Println("stop", server)
		}
	}, agent.MCPServerListOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const memoryPanelCode = `entries := ui.NewSignalFunc([]agent.MemoryEntry{{ID: "1", Text: "Lady Sakiko prefers the east wing.", Source: "Chat"}}, nil)
view := func() {
	agent.MemoryPanel(entries, agent.MemoryPanelOptions{
		OnDelete: func(id string) { fmt.Println("forget", id) },
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const checkpointListCode = `current := ui.NewSignal("c2")
points := []agent.Checkpoint{{ID: "c2", Label: "Menu drafted"}, {ID: "c1", Label: "Start"}}
view := func() {
	list := agent.CheckpointList(current, points, agent.CheckpointListOptions{})
	list.OnChange(func() { fmt.Println("restore", current.Peek()) })
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const humanInputRequestCode = `answer := ui.NewSignal("")
view := func() {
	agent.HumanInputRequest(answer, func() { fmt.Println("reply", answer.Peek()) }, agent.HumanInputRequestOptions{
		Question: "Which hall?", Options: []string{"East wing", "Great hall"}, AllowFree: true,
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
