package main

const chatinputCategory = "Chat Input"

var chatinputPages = []page{
	{ID: "221", Name: "PromptComposer", ZhName: "提示编辑器", Category: chatinputCategory, Demo: chatinputDemoPromptComposer,
		Keys: "Enter 发送，Shift+Enter 换行；CmdEnterSends 下使用 Command/Ctrl+Enter；组合保护期间 Enter 留给输入法。",
		Code: `prompt := ui.NewSignal("")
view := func() {
	chat.PromptComposer(prompt, func() {
		fmt.Println("send", prompt.Get())
		prompt.Set("")
	}, chat.PromptComposerOptions{Placeholder: "Ask the herald"})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "222", Name: "AttachmentChip", ZhName: "附件标签", Category: chatinputCategory, Demo: chatinputDemoAttachmentChip,
		Keys: "Tab 到移除与重试；Enter、Space 激活。",
		Code: `view := func() {
	chat.AttachmentChip(func() chat.Attachment {
		return chat.Attachment{Name: "guests.csv", Size: 4096, Uploading: true, Progress: 0.4}
	}, chat.AttachmentChipOptions{OnRemove: func() { fmt.Println("cancel the upload") }})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "223", Name: "PasteImagePreview", ZhName: "图片预览", Category: chatinputCategory, Demo: chatinputDemoPasteImagePreview,
		Keys: "Tab 到移除按钮；Enter、Space 移除。",
		Code: "pic := ui.MustParseSVG([]byte(`<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"4\" height=\"3\"/>`))\nimages := []chat.PastedImage{{ID: \"p1\", Source: pic, Name: \"screenshot\"}}\nview := func() {\n\tchat.PasteImagePreview(images, func(id string) { fmt.Println(\"remove\", id) })\n}\nui.Render(func() { core.Use(nil, view) }, 400, 300, 1)"},
	{ID: "224", Name: "DragDropOverlay", ZhName: "拖放遮罩", Category: chatinputCategory, Demo: chatinputDemoDragDropOverlay,
		Keys: "内容中的操作按其自身键盘规则访问；文件拖入由操作系统驱动。",
		Code: `images := func(path string) bool { return strings.HasSuffix(path, ".png") }
view := func() {
	chat.DragDropOverlay(func(accepted, rejected []string) {
		for _, path := range accepted {
			fmt.Println("attach", path)
		}
	}, chat.DragDropOverlayOptions{Accept: images}, func() {
		ui.Text("Drag images into the chat")
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "225", Name: "VoiceInputButton", ZhName: "语音输入按钮", Category: chatinputCategory, Demo: chatinputDemoVoiceInputButton,
		Keys: "Tab 到按钮；Enter、Space 开始或停止。",
		Code: `recording := ui.NewSignal(false)
started := ui.NewSignal(time.Time{})
view := func() {
	chat.VoiceInputButton(func() {
		if !recording.Peek() {
			started.Set(time.Now())
		}
		recording.Set(!recording.Peek())
	}, chat.VoiceInputOptions{Recording: recording.Get, Started: started.Get})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "226", Name: "VoiceWaveform", ZhName: "输入波形", Category: chatinputCategory, Demo: chatinputDemoVoiceWaveform,
		Keys: "展示组件，沿用外层 Tab 顺序。",
		Code: `levels := []float32{0.2, 0.6, 0.9, 0.4, 0.1}
view := func() {
	chat.VoiceWaveform(levels, chat.VoiceWaveformOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "227", Name: "SlashCommandMenu", ZhName: "斜杠命令菜单", Category: chatinputCategory, Demo: chatinputDemoSlashCommandMenu,
		Keys: "编辑器内 Up/Down 选择，Enter 选中，Tab 补全，Escape 关闭。",
		Code: `prompt := ui.NewSignal("")
commands := []chat.SlashCommand{{Name: "summarize", Description: "Summarize the thread"}}
view := func() {
	composer, in := chat.PromptComposer(prompt, func() {}, chat.PromptComposerOptions{})
	chat.SlashCommandMenu(composer, in, prompt, commands, func(cmd chat.SlashCommand) {
		fmt.Println("run", cmd.Name)
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "228", Name: "ContextMentionMenu", ZhName: "上下文提及菜单", Category: chatinputCategory, Demo: chatinputDemoContextMentionMenu,
		Keys: "编辑器内 Up/Down 选择，Enter 或 Tab 附加，Escape 关闭。",
		Code: `prompt := ui.NewSignal("")
found := ui.NewSignalFunc([]chat.ContextItem(nil), nil)
view := func() {
	composer, in := chat.PromptComposer(prompt, func() {}, chat.PromptComposerOptions{})
	chat.ContextMentionMenu(composer, in, prompt, found, func(item chat.ContextItem) {
		fmt.Println("attach", item.ID)
	}, chat.ContextMentionOptions{OnQuery: func(query string) {
		found.Set([]chat.ContextItem{{ID: "f1", Label: query + ".md", Kind: chat.ContextFile}})
	}})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "229", Name: "ContextChips", ZhName: "上下文标签", Category: chatinputCategory, Demo: chatinputDemoContextChips,
		Keys: "Tab 到移除与展开；Enter、Space 激活。",
		Code: `items := []chat.ContextItem{{ID: "f1", Label: "guests.csv", Kind: chat.ContextFile}}
view := func() {
	chat.ContextChips(items, func(id string) { fmt.Println("detach", id) }, chat.ContextChipsOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "230", Name: "ModelSelector", ZhName: "模型选择器", Category: chatinputCategory, Demo: chatinputDemoModelSelector,
		Keys: "Tab 到选择器；Up/Down、Home/End 选择，Enter/Space 确认，Escape 关闭。",
		Code: `model := ui.NewSignal("herald")
models := []chat.ModelOption{{ID: "herald", Name: "Herald 2", Capabilities: []string{"Vision"}, ContextTokens: 200000}}
view := func() {
	chat.ModelSelector(model, models, chat.ModelSelectorOptions{}).OnChange(func() {
		fmt.Println("model", model.Peek())
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "231", Name: "ModeSelector", ZhName: "模式选择器", Category: chatinputCategory, Demo: chatinputDemoModeSelector,
		Keys: "Tab 进入模式组；Left/Right 切换模式。",
		Code: `mode := ui.NewSignal(chat.ModeChat)
view := func() {
	chat.ModeSelector(mode, chat.ModeSelectorOptions{}).OnChange(func() {
		fmt.Println("mode", mode.Peek())
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "232", Name: "ToolToggleMenu", ZhName: "工具开关菜单", Category: chatinputCategory, Demo: chatinputDemoToolToggleMenu,
		Keys: "Tab 到菜单按钮；Enter/Space 打开；Tab 到开关与授权；Escape 关闭。",
		Code: `web := ui.NewSignal(true)
view := func() {
	tools := []chat.ToolItem{{ID: "web", Label: "Web search", On: web}}
	chat.ToolToggleMenu(tools, chat.ToolToggleMenuOptions{}).OnChange(func() {
		fmt.Println("toggled web", web.Peek())
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "233", Name: "ParameterPanel", ZhName: "参数面板", Category: chatinputCategory, Demo: chatinputDemoParameterPanel,
		Keys: "Tab 到滑块与重置；方向键按 Step 调整，Home/End 到范围端点；Enter/Space 重置。",
		Code: `temperature := ui.NewSignal(1.0)
params := []chat.ModelParam{{Label: "Temperature", Value: temperature, Min: 0, Max: 2, Step: 0.1, Default: 1}}
view := func() {
	chat.ParameterPanel(params)
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "234", Name: "TokenCounter", ZhName: "Token计数", Category: chatinputCategory, Demo: chatinputDemoTokenCounter,
		Keys: "展示组件，沿用外层 Tab 顺序。",
		Code: `view := func() {
	chat.TokenCounter(func() int { return 1234 }, func() int { return 8000 })
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "235", Name: "ContextWindowMeter", ZhName: "上下文容量", Category: chatinputCategory, Demo: chatinputDemoContextWindowMeter,
		Keys: "展示组件，沿用外层 Tab 顺序。",
		Code: `segments := []chat.ContextSegment{{ID: "system", Label: "System", Tokens: 1200}, {ID: "history", Label: "History", Tokens: 58000}}
view := func() {
	chat.ContextWindowMeter(segments, 128000, chat.ContextWindowMeterOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "236", Name: "SendButton", ZhName: "发送按钮", Category: chatinputCategory, Demo: chatinputDemoSendButton,
		Keys: "Tab 到按钮；Enter、Space 激活；快捷键提示由调用方绑定。",
		Code: `streaming := ui.NewSignal(false)
view := func() {
	chat.SendButton(func() { streaming.Set(true) }, chat.SendButtonOptions{
		Streaming: streaming.Get, Shortcut: "Enter", OnStop: func() { streaming.Set(false) }})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "237", Name: "CitationBadge", ZhName: "引用编号", Category: chatinputCategory, Demo: chatinputDemoCitationBadge,
		Keys: "Tab 到引用；Enter、Space 定位；悬停或键盘焦点 500 毫秒后预览；Escape 关闭预览。",
		Code: `var cites chat.CitationState
src := chat.Source{Title: "The Palace of Versailles", URL: "https://example.com/versailles"}
view := func() {
	chat.CitationBadge(1, src, &cites).OnChange(func() {
		fmt.Println("show source", cites.Active.Peek())
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "238", Name: "SourceCard", ZhName: "来源卡片", Category: chatinputCategory, Demo: chatinputDemoSourceCard,
		Keys: "Tab 到卡片；Enter、Space 请求打开。",
		Code: `var cites chat.CitationState
src := chat.Source{Title: "Hall of Mirrors", URL: "https://example.org/hall", Snippet: "Seventeen arches."}
view := func() {
	chat.SourceCard(1, src, &cites, func() { fmt.Println("open", src.URL) })
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "239", Name: "SourcesPanel", ZhName: "来源面板", Category: chatinputCategory, Demo: chatinputDemoSourcesPanel,
		Keys: "Tab 到可见来源；Enter、Space 请求打开；滚轮滚动；Active 变化定位来源。",
		Code: `var cites chat.CitationState
sources := []chat.Source{{Title: "Hall of Mirrors", URL: "https://example.org/hall"}}
view := func() {
	chat.SourcesPanel(sources, &cites, func(n int) { fmt.Println("open", sources[n-1].URL) })
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "240", Name: "SearchProgress", ZhName: "搜索进度", Category: chatinputCategory, Demo: chatinputDemoSearchProgress,
		Keys: "Tab 到折叠标题；Enter、Space 展开或收起。",
		Code: `stages := []chat.SearchStage{{ID: "web", Label: "Searching the web", Done: true}, {ID: "read", Label: "Reading sources"}}
view := func() {
	chat.SearchProgress(chat.SearchProgressOptions{
		Query:  func() string { return "Versailles" },
		Read:   func() int { return 3 },
		Total:  func() int { return 8 },
		Stages: func() []chat.SearchStage { return stages },
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
}
