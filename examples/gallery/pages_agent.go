package main

import (
	"fmt"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/agent"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

const agentCategory = "Agent"

var agentPages = []page{
	{ID: "261", Name: "ToolCallCard", ZhName: "工具调用卡片", Category: agentCategory, Demo: toolCallCardDemo, Code: toolCallCardCode,
		Keys: "Tab 到参数、结果折叠按钮，Enter / Space 展开或折叠。"},
	{ID: "262", Name: "ToolCallGroup", ZhName: "工具调用组", Category: agentCategory, Demo: toolCallGroupDemo, Code: toolCallGroupCode,
		Keys: "Tab 到组标题，Enter / Space 展开或折叠。"},
	{ID: "263", Name: "ToolApprovalDialog", ZhName: "工具审批对话框", Category: agentCategory, Demo: toolApprovalDemo, Code: toolApprovalDialogCode,
		Keys: "打开时焦点在拒绝；Enter 只触发聚焦按钮，Tab 到允许才能批准；Escape 拒绝。"},
	{ID: "264", Name: "PermissionPrompt", ZhName: "权限请求", Category: agentCategory, Demo: permissionDemo, Code: permissionPromptCode,
		Keys: "打开时焦点在拒绝；Tab 到始终允许、允许一次；Escape 拒绝。"},
	{ID: "265", Name: "AgentStepList", ZhName: "执行步骤列表", Category: agentCategory, Demo: agentStepListDemo, Code: agentStepListCode,
		Keys: "↑ ↓ 在步骤与重试间移动；Enter 展开详情或重试。"},
	{ID: "266", Name: "AgentPlan", ZhName: "执行计划", Category: agentCategory, Demo: agentPlanDemo, Code: agentPlanCode,
		Keys: "Space 勾选；Tab 到跳过或恢复；在输入框中按 Enter 新增。"},
	{ID: "267", Name: "AgentStatus", ZhName: "Agent 状态", Category: agentCategory, Demo: agentStatusDemo, Code: agentStatusCode,
		Keys: "不获取焦点；屏幕阅读器读出状态文字。"},
	{ID: "268", Name: "AgentProgress", ZhName: "Agent 进度", Category: agentCategory, Demo: agentProgressDemo, Code: agentProgressCode,
		Keys: "不获取焦点；当前动作以状态读出。"},
	{ID: "269", Name: "SubAgentTree", ZhName: "子 Agent 树", Category: agentCategory, Demo: subAgentTreeDemo, Code: subAgentTreeCode,
		Keys: "↑ ↓ 移动；→ 展开，← 折叠；Enter / Space 切换。"},
	{ID: "270", Name: "FileChangeCard", ZhName: "文件变更卡片", Category: agentCategory, Demo: fileChangeCardDemo, Code: fileChangeCardCode,
		Keys: "Tab 到打开差异、拒绝、接受或撤销，Enter / Space 触发。"},
	{ID: "271", Name: "MultiFileDiffReview", ZhName: "多文件差异审阅", Category: agentCategory, Demo: multiFileDiffDemo, Code: multiFileDiffReviewCode,
		Keys: "文件列表中 ↑ ↓ 移动，Enter 选择；Tab 到接受、拒绝、全部接受。"},
	{ID: "272", Name: "CommandExecutionCard", ZhName: "命令执行卡片", Category: agentCategory, Demo: commandExecutionDemo, Code: commandExecutionCardCode,
		Keys: "Tab 到中止，Enter / Space 请求中止；输出区可滚动。"},
	{ID: "273", Name: "ScreenshotStream", ZhName: "Agent 画面流", Category: agentCategory, Demo: screenshotStreamDemo, Code: screenshotStreamCode,
		Keys: "画面区中 ← → 逐帧，Space 暂停或恢复。"},
	{ID: "274", Name: "ArtifactPanel", ZhName: "产物面板", Category: agentCategory, Demo: artifactPanelDemo, Code: artifactPanelCode,
		Keys: "切换组中 ← → 移动、Enter 选择；Tab 到复制、导出。"},
	{ID: "275", Name: "ArtifactVersionSwitcher", ZhName: "产物版本切换", Category: agentCategory, Demo: artifactVersionDemo, Code: artifactVersionSwitcherCode,
		Keys: "焦点在组件内时 ← → 切换版本；Tab 到比较按钮。"},
	{ID: "276", Name: "SandboxStatus", ZhName: "沙箱状态", Category: agentCategory, Demo: sandboxStatusDemo, Code: sandboxStatusCode,
		Keys: "不获取焦点；剩余时间每秒刷新。"},
	{ID: "277", Name: "MCPServerList", ZhName: "MCP 服务器列表", Category: agentCategory, Demo: mcpServerListDemo, Code: mcpServerListCode,
		Keys: "Tab 到各行的启动、停止、重新连接，Enter / Space 触发。"},
	{ID: "278", Name: "MemoryPanel", ZhName: "记忆面板", Category: agentCategory, Demo: memoryPanelDemo, Code: memoryPanelCode,
		Keys: "Tab 到搜索、编辑、删除；删除确认默认聚焦取消，Escape 取消。"},
	{ID: "279", Name: "CheckpointList", ZhName: "检查点列表", Category: agentCategory, Demo: checkpointListDemo, Code: checkpointListCode,
		Keys: "Tab 到回滚，Enter 打开确认；确认框默认聚焦取消。"},
	{ID: "280", Name: "HumanInputRequest", ZhName: "人工输入请求", Category: agentCategory, Demo: humanInputDemo, Code: humanInputRequestCode,
		Keys: "方向键选择选项；输入框中 Enter 发送；Tab 到发送回答。"},
}

// agentStates are the states a demo can pick from.
var agentStates = []string{"Pending", "Planning", "Running", "Waiting", "Done", "Failed", "Skipped"}

// agentStatePick is a select over agentStates, logging changes.
func agentStatePick(log func(string), v *ui.Signal[string]) func() agent.AgentState {
	ui.Select(v, agentStates).OnChange(func() { log("state = " + v.Peek()) })
	return func() agent.AgentState {
		name := v.Get()
		for i, s := range agentStates {
			if s == name {
				return agent.AgentState(i)
			}
		}
		panic("gallery: unknown state " + name)
	}
}

func toolCallCardDemo(log func(string)) {
	state, failed, still := ui.NewSignal("Done"), ui.NewSignal(false), ui.NewSignal(false)
	var st func() agent.AgentState
	overlayControls(func() {
		st = agentStatePick(log, state)
		overlayCheck(log, failed, "Error")
		overlayCheck(log, still, "Still")
	})
	call := func() agent.ToolCall {
		call := agent.ToolCall{ID: "1", Name: "read_file", Args: `{"path":"court/ledger.md","limit":40}`,
			Result: `{"lines":40,"truncated":false}`, State: st(), Duration: 420 * time.Millisecond}
		if failed.Get() {
			call.Error = "permission denied: court/ledger.md"
		}
		return call
	}
	ui.DynamicOn(still.Get, func(quiet bool) {
		agent.ToolCallCard(call, agent.ToolCallCardOptions{Still: quiet}).
			OnChange(func() { log("folded or unfolded a section") })
	})
}

func toolCallGroupDemo(log func(string)) {
	open := ui.NewSignal(true)
	calls := []agent.ToolCall{
		{ID: "a", Name: "list_dir", Args: `{"path":"court"}`, Result: `["ledger.md","menu.md"]`, State: agent.AgentDone, Duration: 300 * time.Millisecond},
		{ID: "b", Name: "read_file", Args: `{"path":"court/wine.md"}`, Error: "not found", State: agent.AgentFailed, Duration: 1200 * time.Millisecond},
		{ID: "c", Name: "grep", Args: `{"pattern":"Sakiko"}`, Result: `{"matches":3}`, State: agent.AgentDone, Duration: 500 * time.Millisecond},
	}
	agent.ToolCallGroup(open, calls, agent.ToolCallGroupOptions{}).
		OnChange(func() { log(fmt.Sprintf("group open = %v", open.Peek())) })
}

func toolApprovalDemo(log func(string)) {
	open := ui.NewSignal(false)
	input.Button("Run delete_files", func() {
		open.Set(true)
		log("asked for approval")
	}, input.ButtonOptions{})
	agent.ToolApprovalDialog(open, agent.ToolApprovalOptions{Tool: "delete_files",
		Args: `{"glob":"build/*.tmp","dry_run":false}`, Reason: "The agent wants to clean temporary files from the build folder.",
		OnAction: func(id string) {
			switch id {
			case agent.ToolAllow:
				log("allowed")
			case agent.ToolDeny:
				log("denied")
			}
		}})
}

func permissionDemo(log func(string)) {
	open, grant := ui.NewSignal(false), ui.NewSignal("none")
	ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
		input.Button("Ask to write", func() {
			open.Set(true)
			log("asked for permission")
		}, input.ButtonOptions{})
		ui.Text(func() string { return "Grant: " + grant.Get() })
	})
	agent.PermissionPrompt(open, agent.PermissionPromptOptions{Title: "Write to the ledger?",
		Description: "The agent wants to record tonight's guests.", Scope: "Write access to ~/court/ledger and its subfolders",
		OnAction: func(id string) {
			grant.Set(map[string]string{agent.PermissionAllowOnce: "once", agent.PermissionAllowAlways: "always", agent.PermissionDeny: "denied"}[id])
			log("choice = " + grant.Peek())
		}})
}

func agentStepListDemo(log func(string)) {
	steps := ui.NewSignalFunc([]agent.AgentStep{
		{ID: "read", Title: "Read the guest list", State: agent.AgentDone, Duration: 800 * time.Millisecond, Detail: "42 guests, 3 arrive late."},
		{ID: "seat", Title: "Assign the seats", State: agent.AgentFailed, Duration: 2 * time.Second, Detail: "Table 4 is over capacity."},
		{ID: "send", Title: "Send the invitations", State: agent.AgentPending},
	}, nil)
	disabled := ui.NewSignal(false)
	overlayControls(func() { overlayCheck(log, disabled, "Disabled") })
	agent.AgentStepList(steps, agent.AgentStepListOptions{
		OnToggle: func(id string) { log("toggled " + id) },
		OnRetry: func(id string) {
			log("retry " + id)
			next := slices.Clone(steps.Peek())
			for i := range next {
				if next[i].ID == id {
					next[i].State, next[i].Detail = agent.AgentRunning, "Retrying with a larger table."
				}
			}
			steps.Set(next)
		}}).Disabled(disabled)
}

func agentPlanDemo(log func(string)) {
	items := ui.NewSignalFunc([]agent.PlanItem{
		{ID: "a", Text: "Read the guest list", State: agent.AgentDone},
		{ID: "b", Text: "Assign the seats", State: agent.AgentRunning},
		{ID: "c", Text: "Order the flowers"},
	}, nil)
	disabled := ui.NewSignal(false)
	overlayControls(func() {
		overlayCheck(log, disabled, "Disabled")
		input.Button("Agent finishes a step", func() {
			next := slices.Clone(items.Peek())
			for i := range next {
				if next[i].State != agent.AgentDone && next[i].State != agent.AgentSkipped {
					next[i].State = agent.AgentDone
					items.Set(next)
					log("agent checked " + next[i].Text)
					break
				}
			}
		}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
	})
	agent.AgentPlan(items, agent.AgentPlanOptions{}).Disabled(disabled).
		OnChange(func() { log(fmt.Sprintf("plan changed (%d items)", len(items.Peek()))) })
}

func agentStatusDemo(log func(string)) {
	state, still := ui.NewSignal("Running"), ui.NewSignal(false)
	var st func() agent.AgentState
	overlayControls(func() {
		st = agentStatePick(log, state)
		overlayCheck(log, still, "Still")
	})
	ui.DynamicOn(still.Get, func(quiet bool) {
		ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
			agent.AgentStatus(st, agent.AgentStatusOptions{Still: quiet})
			for _, v := range []agent.AgentState{agent.AgentPlanning, agent.AgentRunning, agent.AgentWaiting, agent.AgentDone, agent.AgentFailed} {
				agent.AgentStatus(func() agent.AgentState { return v }, agent.AgentStatusOptions{Still: quiet})
			}
		})
	})
}

func agentProgressDemo(log func(string)) {
	value, indeterminate := ui.NewSignal(0.4), ui.NewSignal(false)
	overlayControls(func() {
		ui.Slider(value, 0, 1).Style(s.Width(200)).OnChange(func() { log(fmt.Sprintf("value = %.2f", value.Peek())) })
		overlayCheck(log, indeterminate, "Indeterminate")
	})
	agent.AgentProgress(value, agent.AgentProgressOptions{Label: "Preparing the ball", Indeterminate: indeterminate.Get,
		Action: func() string {
			if value.Get() > 0.5 {
				return "Writing the seating chart"
			}
			return "Reading ledger.md"
		}})
}

func subAgentTreeDemo(log func(string)) {
	disabled := ui.NewSignal(false)
	overlayControls(func() { overlayCheck(log, disabled, "Disabled") })
	agents := []agent.SubAgent{{ID: "lead", Name: "Steward", Task: "Prepare the ball", State: agent.AgentRunning, Children: []agent.SubAgent{
		{ID: "music", Name: "Musician", Task: "Hire the quartet", State: agent.AgentDone},
		{ID: "kitchen", Name: "Cook", Task: "Plan the menu", State: agent.AgentWaiting, Children: []agent.SubAgent{
			{ID: "wine", Name: "Sommelier", Task: "Choose the wine", State: agent.AgentFailed},
		}},
	}}}
	agent.SubAgentTree(agents, agent.SubAgentTreeOptions{}).Disabled(disabled).
		OnChange(func() { log("expanded or collapsed an agent") })
}

func fileChangeCardDemo(log func(string)) {
	decision := ui.NewSignal(agent.FilePending)
	disabled, preview := ui.NewSignal(false), ui.NewSignal(8.0)
	overlayControls(func() {
		overlayCheck(log, disabled, "Disabled")
		overlaySlider(log, preview, "Preview", "lines", 2, 12, 1)
	})
	ui.DynamicOn(preview.Get, func(lines float64) {
		agent.FileChangeCard(decision, func() agent.FileChange { return agentDemoChange }, agent.FileChangeCardOptions{Preview: int(lines),
			OnOpenDiff: func() { log("open the full diff") }}).Disabled(disabled).
			OnChange(func() { log(fmt.Sprintf("decision = %d", decision.Peek())) })
	})
}

var agentDemoChange = agent.FileChange{Path: "court/ledger.md",
	Old: "# Ledger\nGuests: 40\nWine: claret\nMusic: none\nHall: east wing\n",
	New: "# Ledger\nGuests: 42\nWine: claret\nMusic: quartet\nFlowers: lilies\nHall: east wing\n"}
