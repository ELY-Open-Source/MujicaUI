package main

import (
	"fmt"
	"image"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/agent"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

var agentDemoFiles = []agent.FileChange{
	agentDemoChange,
	{Path: "court/menu.md", Old: "soup\nroast\n", New: "soup\nroast\ntart\n"},
	{Path: "court/old-plan.md", Old: "Hold the ball in the cellar.\n"},
}

// agentSecondary is the variant of the demos' second actions.
func agentSecondary() input.ButtonVariant { return input.Secondary }

func multiFileDiffDemo(log func(string)) {
	decisions := ui.NewSignalFunc(make([]agent.FileDecision, len(agentDemoFiles)), nil)
	disabled := ui.NewSignal(false)
	overlayControls(func() {
		overlayCheck(log, disabled, "Disabled")
		input.Button("Reset", func() {
			decisions.Set(make([]agent.FileDecision, len(agentDemoFiles)))
			log("reset")
		}, input.ButtonOptions{Variant: agentSecondary})
	})
	agent.MultiFileDiffReview(decisions, agentDemoFiles, agent.MultiFileDiffReviewOptions{}).Disabled(disabled).
		OnChange(func() { log(fmt.Sprintf("decisions = %v", decisions.Peek())) })
}

func commandExecutionDemo(log func(string)) {
	run := ui.NewSignal(agent.CommandRun{Command: "go test ./court/...", Dir: "~/projects/court", Running: true})
	disabled := ui.NewSignal(false)
	lines := 0
	overlayControls(func() {
		overlayCheck(log, disabled, "Disabled")
		input.Button("Print a line", func() {
			lines++
			color := []string{"32mok  ", "33mwarn", "31mFAIL"}[lines%3]
			r := run.Peek()
			r.Output += fmt.Sprintf("\x1b[%s\x1b[0m court/case%d  0.%02ds\n", color, lines, lines)
			run.Set(r)
			log("printed a line")
		}, input.ButtonOptions{Variant: agentSecondary})
		input.Button("Restart", func() {
			r := run.Peek()
			r.Running, r.Output, lines = true, "", 0
			run.Set(r)
			log("restarted")
		}, input.ButtonOptions{Variant: agentSecondary})
	})
	agent.CommandExecutionCard(run.Get, agent.CommandExecutionCardOptions{OnAbort: func() {
		r := run.Peek()
		r.Running, r.ExitCode, r.Duration = false, 130, time.Duration(lines)*time.Second
		r.Output += "\x1b[31maborted by user\x1b[0m\n"
		run.Set(r)
		log("abort requested")
	}}).Disabled(disabled)
}

// agentDemoFrame paints a frame with a moving block.
func agentDemoFrame(i int) agent.ScreenshotFrame {
	img := image.NewRGBA(image.Rect(0, 0, 320, 180))
	for y := range 180 {
		for x := range 320 {
			o := img.PixOffset(x, y)
			v := uint8(235)
			if x >= 20+i*24%260 && x < 60+i*24%260 && y > 60 && y < 120 {
				v = 120
			}
			img.Pix[o], img.Pix[o+1], img.Pix[o+2], img.Pix[o+3] = v, v-10, v-20, 255
		}
	}
	return agent.ScreenshotFrame{Image: ui.NewBitmap(img), Caption: fmt.Sprintf("Clicked button %d", i+1), At: time.Duration(i) * 2 * time.Second}
}

func screenshotStreamDemo(log func(string)) {
	st := ui.NewSignal(agent.ScreenshotStreamState{})
	frames := ui.NewSignalFunc([]agent.ScreenshotFrame{agentDemoFrame(0), agentDemoFrame(1)}, nil)
	disabled := ui.NewSignal(false)
	overlayControls(func() {
		overlayCheck(log, disabled, "Disabled")
		input.Button("Capture a frame", func() {
			next := append(slices.Clone(frames.Peek()), agentDemoFrame(len(frames.Peek())))
			frames.Set(next)
			log(fmt.Sprintf("frame %d arrived", len(next)))
		}, input.ButtonOptions{Variant: agentSecondary})
	})
	agent.ScreenshotStream(st, frames, agent.ScreenshotStreamOptions{Height: 220}).Disabled(disabled).
		OnChange(func() { log(fmt.Sprintf("frame %d, paused = %v", st.Peek().Index+1, st.Peek().Paused)) })
}

func artifactPanelDemo(log func(string)) {
	kind, disabled := ui.NewSignal("Code"), ui.NewSignal(false)
	overlayControls(func() {
		ui.Select(kind, []string{"Code", "Document"}).OnChange(func() { log("kind = " + kind.Peek()) })
		overlayCheck(log, disabled, "Disabled")
	})
	ui.DynamicOn(kind.Get, func(picked string) {
		art := agent.Artifact{Title: "seating.go", Language: "go",
			Content: "package court\n\n// Seats maps guests to tables.\nfunc Seats() map[string]int {\n\treturn map[string]int{\"Sakiko\": 1, \"Uika\": 2}\n}\n"}
		opts := agent.ArtifactPanelOptions{Height: 200,
			OnCopy:   func() { log("copied to the clipboard") },
			OnExport: func() { log("export requested") }}
		if picked == "Document" {
			art = agent.Artifact{Title: "Invitation", Kind: agent.ArtifactDocument, Content: "# You are invited\n\nThe masquerade begins at nine.\n"}
			opts.Preview = func() {
				display.Heading("You are invited", display.HeadingOptions{})
				ui.Text("The masquerade begins at nine.")
			}
		}
		agent.ArtifactPanel(func() agent.Artifact { return art }, opts).Disabled(disabled)
	})
}

func artifactVersionDemo(log func(string)) {
	current, disabled := ui.NewSignal(2), ui.NewSignal(false)
	overlayControls(func() { overlayCheck(log, disabled, "Disabled") })
	versions := []agent.ArtifactVersion{{Label: "v1", Note: "First draft"}, {Label: "v2", Note: "Added the quartet"}, {Label: "v3", Note: "Moved the wine table"}}
	agent.ArtifactVersionSwitcher(current, versions, agent.ArtifactVersionSwitcherOptions{OnCompare: func() {
		log("compare " + versions[current.Peek()-1].Label + " and " + versions[current.Peek()].Label)
	}}).Disabled(disabled).OnChange(func() { log("version = " + versions[current.Peek()].Label) })
}

func sandboxStatusDemo(log func(string)) {
	picked, cpu := ui.NewSignal("Running"), ui.NewSignal(1.2)
	expires := ui.NewSignal(ui.Current().Now().Add(10 * time.Minute))
	names := []string{"Starting", "Running", "Stopped", "Failed"}
	overlayControls(func() {
		ui.Select(picked, names).OnChange(func() { log("state = " + picked.Peek()) })
		overlaySlider(log, cpu, "CPU", "cores", 0, 2, 0.1)
		input.Button("Extend 5 min", func() {
			expires.Set(expires.Peek().Add(5 * time.Minute))
			log("extended")
		}, input.ButtonOptions{Variant: agentSecondary})
	})
	agent.SandboxStatus(func() agent.SandboxInfo {
		state, name := agent.SandboxStarting, picked.Get()
		for i, n := range names {
			if n == name {
				state = agent.SandboxState(i)
			}
		}
		return agent.SandboxInfo{Name: "sandbox-7", State: state, Expires: expires.Get(), Resources: []agent.SandboxResource{
			{Name: "CPU", Used: cpu.Get(), Limit: 2, Unit: "cores"}, {Name: "Memory", Used: 3.1, Limit: 4, Unit: "GB"},
		}}
	}, agent.SandboxStatusOptions{})
}

func mcpServerListDemo(log func(string)) {
	servers := ui.NewSignalFunc([]agent.MCPServer{
		{ID: "fs", Name: "filesystem", Transport: "stdio", State: agent.MCPConnected, Tools: 12},
		{ID: "gh", Name: "github", Transport: "http", State: agent.MCPError, Error: "401 Unauthorized"},
		{ID: "db", Name: "postgres", Transport: "stdio", State: agent.MCPStopped},
	}, nil)
	disabled := ui.NewSignal(false)
	overlayControls(func() { overlayCheck(log, disabled, "Disabled") })
	agent.MCPServerList(servers, func(server string, action agent.MCPAction) {
		log(fmt.Sprintf("%s: %s", server, [...]string{"", "start", "stop", "reconnect"}[action]))
		next := slices.Clone(servers.Peek())
		for i := range next {
			if next[i].ID != server {
				continue
			}
			switch action {
			case agent.MCPStop:
				next[i].State = agent.MCPStopped
			default:
				next[i].State, next[i].Tools, next[i].Error = agent.MCPConnected, 5, ""
			}
		}
		servers.Set(next)
	}, agent.MCPServerListOptions{}).Disabled(disabled)
}

func memoryPanelDemo(log func(string)) {
	entries := ui.NewSignalFunc([]agent.MemoryEntry{
		{ID: "1", Text: "Lady Sakiko prefers the east wing.", Source: "Chat, 3 Oct"},
		{ID: "2", Text: "The quartet needs two days' notice.", Source: "Plan, 1 Oct"},
		{ID: "3", Text: "Claret is served after nine.", Source: "Ledger"},
	}, nil)
	disabled := ui.NewSignal(false)
	overlayControls(func() { overlayCheck(log, disabled, "Disabled") })
	agent.MemoryPanel(entries, agent.MemoryPanelOptions{
		OnEdit:   func(id string) { log("edited " + id) },
		OnDelete: func(id string) { log("deleted " + id) },
	}).Disabled(disabled)
}

func checkpointListDemo(log func(string)) {
	current, disabled := ui.NewSignal("c3"), ui.NewSignal(false)
	overlayControls(func() { overlayCheck(log, disabled, "Disabled") })
	points := []agent.Checkpoint{{ID: "c3", Label: "Seats assigned", Note: "12 files changed"},
		{ID: "c2", Label: "Menu drafted", Note: "3 files changed"}, {ID: "c1", Label: "Start"}}
	agent.CheckpointList(current, points, agent.CheckpointListOptions{}).Disabled(disabled).
		OnChange(func() { log("rolled back to " + current.Peek()) })
}

type agentInputKey struct {
	free     bool
	deadline time.Time
}

func humanInputDemo(log func(string)) {
	answer, free, disabled := ui.NewSignal(""), ui.NewSignal(true), ui.NewSignal(false)
	deadline := ui.NewSignal(time.Time{})
	c := ui.Current()
	overlayControls(func() {
		overlayCheck(log, free, "AllowFree")
		overlayCheck(log, disabled, "Disabled")
		input.Button("Start a 30 s timer", func() {
			deadline.Set(c.Now().Add(30 * time.Second))
			log("timer started")
		}, input.ButtonOptions{Variant: agentSecondary})
	})
	ui.DynamicOn(func() agentInputKey { return agentInputKey{free.Get(), deadline.Get()} }, func(k agentInputKey) {
		agent.HumanInputRequest(answer, func() { log("answer sent: " + answer.Peek()) }, agent.HumanInputRequestOptions{
			Question: "Which hall should host the masquerade?", Options: []string{"East wing", "Great hall"},
			AllowFree: k.free, Deadline: k.deadline, OnTimeout: func() { log("timed out") }}).Disabled(disabled)
	})
}
