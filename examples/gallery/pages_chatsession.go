package main

const chatsessionCategory = "Chat Sessions"

var chatsessionPages = []page{
	{ID: "241", Name: "ConversationList", ZhName: "会话列表", Category: chatsessionCategory, Demo: chatDemoConversationList,
		Keys: "Up/Down choose a conversation, skipping group headers; typing jumps; Enter opens.", Code: `selected := ui.NewSignal("")
convs := []chat.ChatConversation{
	{ID: "1", Title: "Court etiquette", Updated: time.Now()},
	{ID: "2", Title: "Royal letters", Updated: time.Now().AddDate(0, 0, -30), Pinned: true},
}
view := func() {
	chat.ConversationList(selected, convs, chat.ConversationListOptions{Label: "History"}, nil).OnChange(func() {
		log.Println("open", selected.Peek())
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "242", Name: "ConversationItem", ZhName: "会话条目", Category: chatsessionCategory, Demo: chatDemoConversationItem,
		Keys: "Enter opens; F2 renames in place (Enter keeps, Escape cancels); Delete asks to delete; the ellipsis opens the menu.", Code: `conv := ui.NewSignal(chat.ChatConversation{ID: "1", Title: "Court etiquette", Updated: time.Now()})
view := func() {
	chat.ConversationItem(conv, chat.ConversationItemOptions{OnDelete: func() {
		log.Println("delete", conv.Peek().ID)
	}})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "243", Name: "ConversationSearch", ZhName: "会话搜索", Category: chatsessionCategory, Demo: chatDemoConversationSearch,
		Keys: "Type to search; Down moves into the results; Up/Down move; Enter opens; Escape clears.", Code: `query := ui.NewSignal("seat")
hits := []chat.ConversationSearchHit{{ID: "1", Title: "Ballroom seating plan"}}
view := func() {
	chat.ConversationSearch(query, hits, func(id string) {
		log.Println("open", id)
	}, chat.ConversationSearchOptions{}).OnChange(func() {
		log.Println("search", query.Peek())
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "244", Name: "ProjectList", ZhName: "项目列表", Category: chatsessionCategory, Demo: chatDemoProjectList,
		Keys: "Up/Down move through folders, projects and conversations; Right/Left show or hide a project's conversations; the ellipsis menu moves a conversation.", Code: `var state chat.ProjectListState
projects := []chat.ChatProject{{ID: "p1", Name: "Coronation", Folder: "Court"}}
convs := func(id string) []chat.ChatConversation {
	return []chat.ChatConversation{{ID: "1", Title: "Menu"}}
}
view := func() {
	chat.ProjectList(&state, projects, convs, chat.ProjectListOptions{OnMove: func(conversation, project string) {
		log.Println("move", conversation, "to", project)
	}})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "245", Name: "ProjectKnowledgePanel", ZhName: "项目知识面板", Category: chatsessionCategory, Demo: chatDemoProjectKnowledgePanel,
		Keys: "Tab reaches Add files and the file list; Up/Down move between remove buttons; Enter removes.", Code: `files := []chat.KnowledgeFile{{ID: "1", Name: "etiquette.pdf", Tokens: 12000}}
view := func() {
	chat.ProjectKnowledgePanel(files, func() {
		log.Println("pick files")
	}, func(id string) {
		log.Println("remove", id)
	}, chat.ProjectKnowledgePanelOptions{Capacity: 200000})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "246", Name: "WelcomeScreen", ZhName: "欢迎页", Category: chatsessionCategory, Demo: chatDemoWelcomeScreen,
		Keys: "Tab moves through the cards' examples and the prompt slot; Enter picks.", Code: `cards := []chat.CapabilityCard{{ID: "write", Title: "Write", Examples: []string{"Draft a decree"}}}
view := func() {
	chat.WelcomeScreen(chat.WelcomeScreenOptions{Greeting: "Good evening", Cards: cards, OnExample: func(text string) {
		log.Println("ask", text)
	}})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "247", Name: "SuggestionChips", ZhName: "建议标签", Category: chatsessionCategory, Demo: chatDemoSuggestionChips,
		Keys: "Tab enters the chips; Left/Right move; Enter or Space picks.", Code: `input := ui.NewSignal("")
ideas := []chat.Suggestion{{ID: "ball", Text: "Plan a ball"}, {ID: "sonnet", Text: "Write a sonnet"}}
view := func() {
	chat.SuggestionChips(input, ideas, chat.SuggestionChipsOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "248", Name: "PromptLibrary", ZhName: "提示模板库", Category: chatsessionCategory, Demo: chatDemoPromptLibrary,
		Keys: "Tab moves between categories, search, templates and fields; Up/Down move in a column; Enter picks.", Code: `var state chat.PromptLibraryState
templates := []chat.PromptTemplate{{ID: "1", Category: "Letters", Title: "Invitation", Body: "Invite {{guest}}."}}
view := func() {
	chat.PromptLibrary(&state, templates, func(text string) {
		log.Println("insert", text)
	}, chat.PromptLibraryOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "249", Name: "CapabilityCards", ZhName: "能力卡片", Category: chatsessionCategory, Demo: chatDemoCapabilityCards,
		Keys: "Tab moves between cards; Up/Down move among a card's examples; Enter picks.", Code: `cards := []chat.CapabilityCard{{ID: "plan", Title: "Plan", Icon: icons.Must("calendar"), Examples: []string{"Plan a ball"}}}
view := func() {
	chat.CapabilityCards(cards, func(text string) {
		log.Println("ask", text)
	}, chat.CapabilityCardsOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "250", Name: "FeedbackForm", ZhName: "反馈表单", Category: chatsessionCategory, Demo: chatDemoFeedbackForm,
		Keys: "Left/Right move among reasons, Space toggles; Escape cancels.", Code: `value := ui.NewSignalFunc(chat.FeedbackValue{}, nil)
view := func() {
	chat.FeedbackForm(value, func() {
		log.Println("reasons", value.Peek().Reasons)
	}, chat.FeedbackFormOptions{Rating: func() chat.FeedbackRating { return chat.FeedbackDown }})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "251", Name: "DateSeparator", ZhName: "日期分隔", Category: chatsessionCategory, Demo: chatDemoDateSeparator,
		Keys: "Not focusable; read as the date.", Code: `view := func() {
	chat.DateSeparator(core.DateOf(time.Now()), chat.DateSeparatorOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "252", Name: "ThinkingIndicator", ZhName: "思考指示", Category: chatsessionCategory, Demo: chatDemoThinkingIndicator,
		Keys: "Not focusable; read as a status.", Code: `view := func() {
	chat.ThinkingIndicator(chat.ThinkingIndicatorOptions{Phase: func() string { return "Searching the archives" }})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "253", Name: "StopGeneratingButton", ZhName: "停止生成按钮", Category: chatsessionCategory, Demo: chatDemoStopGeneratingButton,
		Keys: "Enter or Space stops; Cmd+. (Ctrl+. elsewhere) stops from anywhere.", Code: `generating := ui.NewSignal(true)
view := func() {
	chat.StopGeneratingButton(func() {
		generating.Set(false)
	}, chat.StopGeneratingButtonOptions{Generating: generating.Get})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "254", Name: "SystemPromptEditor", ZhName: "系统提示编辑器", Category: chatsessionCategory, Demo: chatDemoSystemPromptEditor,
		Keys: "Cmd+S (Ctrl+S elsewhere) saves.", Code: `prompt, saved := ui.NewSignal("You are helpful."), ui.NewSignal("You are helpful.")
view := func() {
	chat.SystemPromptEditor(prompt, chat.SystemPromptEditorOptions{Default: "You are helpful.", Saved: saved.Get, OnSave: func() {
		saved.Set(prompt.Peek())
	}})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "255", Name: "CostEstimator", ZhName: "费用估算", Category: chatsessionCategory, Demo: chatDemoCostEstimator,
		Keys: "Not focusable; read as the estimated cost.", Code: `view := func() {
	chat.CostEstimator(chat.CostEstimatorOptions{
		InputTokens: func() int { return 12000 }, OutputTokens: func() int { return 3400 },
		InputPrice: 3, OutputPrice: 15,
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "256", Name: "SharedConversationView", ZhName: "分享会话视图", Category: chatsessionCategory, Demo: chatDemoSharedConversationView,
		Keys: "Tab reaches Copy link and the messages; message text is selectable.", Code: `msgs := []chat.SessionMessage{{Role: chat.SessionUser, Text: "Hello"}, {Role: chat.SessionAssistant, Text: "Good day."}}
view := func() {
	chat.SharedConversationView(msgs, func() {
		ui.Current().WriteClipboard("https://example.com/share/1")
	}, chat.SharedConversationViewOptions{Title: "Greeting", SharedBy: "Ann"})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "257", Name: "ConversationExport", ZhName: "会话导出", Category: chatsessionCategory, Demo: chatDemoConversationExport,
		Keys: "Arrows choose a format and range; Tab reaches Export.", Code: `var state chat.ConversationExportState
msgs := []chat.SessionMessage{{Role: chat.SessionUser, Text: "Hello"}}
view := func() {
	chat.ConversationExport(&state, msgs, func(content string, format chat.ExportFormat) {
		log.Println(len(content), "bytes to save")
	}, chat.ConversationExportOptions{Title: "Greeting"})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "258", Name: "RegenerateMenu", ZhName: "重新生成菜单", Category: chatsessionCategory, Demo: chatDemoRegenerateMenu,
		Keys: "Enter, Space or Down open; Up/Down move; Right opens the model list; Escape closes.", Code: `view := func() {
	chat.RegenerateMenu(func(choice chat.RegenerateChoice) {
		log.Println("retry", choice.Kind, choice.Model, choice.Variant)
	}, chat.RegenerateMenuOptions{Models: []string{"Opus", "Sonnet"}, Current: "Opus"})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "259", Name: "ArtifactCard", ZhName: "产物卡片", Category: chatsessionCategory, Demo: chatDemoArtifactCard,
		Keys: "Enter or Space opens the artifact panel.", Code: `view := func() {
	chat.ArtifactCard(func() {
		log.Println("open artifact panel")
	}, chat.ArtifactCardOptions{Title: "seating.go", Detail: func() string { return "Go · 120 lines" }})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
	{ID: "260", Name: "ChatEmptyState", ZhName: "会话空状态", Category: chatsessionCategory, Demo: chatDemoChatEmptyState,
		Keys: "Tab reaches the action; Enter runs it.", Code: `view := func() {
	chat.ChatEmptyState(chat.ChatEmptyStateOptions{Kind: chat.ChatEmptyOffline, OnAction: func() {
		log.Println("reconnect")
	}})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`},
}
