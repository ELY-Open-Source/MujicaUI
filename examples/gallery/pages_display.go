package main

var displayPages = []page{
	{ID: "011", Name: "Text", ZhName: "文本", Category: "Display", Demo: textDemo, Code: textCode,
		Keys: "Selectable 文本：点击后 Cmd/Ctrl+A 全选、Cmd/Ctrl+C 复制。可编辑：Tab 聚焦，Enter 或双击开始编辑，Enter 确认，Escape 取消，移走焦点也确认。"},
	{ID: "012", Name: "Heading", ZhName: "标题", Category: "Display", Demo: headingDemo, Code: headingCode,
		Keys: "纯展示，不获取焦点。"},
	{ID: "013", Name: "Icon", ZhName: "图标", Category: "Display", Demo: iconDemo, Code: iconCode,
		Keys: "纯展示，不获取焦点。"},
	{ID: "014", Name: "Image", ZhName: "图片", Category: "Display", Demo: imageDemo, Code: imageCode,
		Keys: "错误状态的「重试」按钮可 Tab 聚焦，Enter 或 Space 触发。"},
	{ID: "015", Name: "Avatar", ZhName: "头像", Category: "Display", Demo: avatarDemo, Code: avatarCode,
		Keys: "纯展示，不获取焦点。"},
	{ID: "016", Name: "AvatarGroup", ZhName: "头像组", Category: "Display", Demo: avatarGroupDemo, Code: avatarGroupCode,
		Keys: "Tab 聚焦「+N」按钮，Enter 或 Space 展开完整名单，Escape 或点击外部关闭。"},
	{ID: "017", Name: "Badge", ZhName: "徽标", Category: "Display", Demo: badgeDemo, Code: badgeCode,
		Keys: "纯展示，不获取焦点；辅助技术朗读完整数值。"},
	{ID: "018", Name: "Tag", ZhName: "标签", Category: "Display", Demo: tagDemo, Code: tagCode,
		Keys: "可点击标签：Tab 聚焦，Enter 或 Space 点击，Delete 或 Backspace 关闭。关闭按钮是独立的 Tab 停靠点。"},
	{ID: "019", Name: "Link", ZhName: "链接", Category: "Display", Demo: linkDemo, Code: linkCode,
		Keys: "Tab 聚焦链接，Enter 激活。"},
	{ID: "020", Name: "Kbd", ZhName: "快捷键", Category: "Display", Demo: kbdDemo, Code: kbdCode,
		Keys: "纯展示，不注册快捷键，不获取焦点。"},
}

const textCode = `name := ui.NewSignal("Coronation.md")
saveErr := ui.NewSignal("")
display.Text("Order ID: 4821-AX", display.TextOptions{Selectable: true})
display.Text("A long note that stops after two lines.", display.TextOptions{MaxLines: 2})
display.EditableText(name, display.EditableTextOptions{Error: saveErr.Get}).OnChange(func() {
	saveErr.Set("") // save name here; set saveErr on failure
})`

const headingCode = `display.Heading("The Grand Hall", display.HeadingOptions{Subtitle: func() string { return "Winter ceremonies" }, Divider: true})
display.Heading("Guest Ledger", display.HeadingOptions{Level: 2})`

const iconCode = `ui.Row().Style(s.Gap(8)).Children(func() {
	display.Icon("star", display.IconOptions{})
	display.Icon("circle-check", display.IconOptions{Size: 20, Tone: display.IconSuccess, Label: "Done"})
})`

const avatarGroupCode = `display.AvatarGroup(people, display.AvatarGroupOptions{Max: 3})`

const badgeCode = `display.Badge(display.BadgeOptions{Text: func() string { return "New" }, Tone: display.BadgeNeutral}, nil)
display.Badge(display.BadgeOptions{Count: unread.Get, Label: "Unread", Position: display.BadgeTopRight}, func() {
	display.Avatar("Sakiko Togawa", display.AvatarOptions{})
})`

const tagCode = `ui.For(tags, func(t string) string { return t }, func(t string) {
	display.Tag(t, display.TagOptions{Icon: "star",
		OnClick: func() { open(t) },
		OnClose: func() {
			tags.Set(slices.DeleteFunc(slices.Clone(tags.Peek()), func(v string) bool { return v == t }))
		},
	})
})`

const linkCode = `display.Link("Read the charter", display.LinkOptions{URL: func() string { return "https://example.com/charter" }})
display.Link("Show details", display.LinkOptions{OnClick: func() { details.Set(!details.Peek()) }})`

const kbdCode = `ui.Row().Style(s.Gap(6)).Children(func() {
	display.Text("Command palette", display.TextOptions{})
	display.Kbd([]string{"Mod", "Shift", "P"})
})`

const imageCode = `display.Image(photo, display.ImageOptions{
	Width: 160, Height: 120, Crop: true, Alt: "Hall of mirrors",
	Loading: loading.Get, Err: loadErr,
	OnRetry: func() { loading.Set(true) }, // start loading again here
})`

const avatarCode = `ui.Row().Style(s.Gap(8)).Children(func() {
	display.Avatar("Sakiko Togawa", display.AvatarOptions{Size: 40})
	display.Avatar("", display.AvatarOptions{})
})`
