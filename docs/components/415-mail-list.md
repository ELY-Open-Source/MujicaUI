# 415 MailList 邮件列表

## 用途

展示虚拟化邮件列表，包含未读粗体、星标、附件计数、多选与打开事件。

## 最小示例

```go
selected := ui.NewSignal("")
mails := ui.NewSignalFunc([]messaging.MailItem{{ID: "1", From: "Sakiko", Subject: "Second act", Unread: true, Attachments: 1}},
	func(_, _ []messaging.MailItem) bool { return false })
view := func() {
	core.Use(nil, func() {
		messaging.MailList(selected, mails, messaging.MailListOptions{OnStar: func(id string) {
			next := mails.Peek()
			next[0].Starred = !next[0].Starred
			mails.Set(next)
		}})
	})
}
ui.Render(view, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func MailList[V ui.ListValue[MailItem]](selected *ui.Signal[string], mails V, opts MailListOptions) ui.Element

type MailListOptions struct {
	// Height is the list's height; zero means 420.
	Height float32
	// Selection holds the chosen IDs; nil keeps them inside.
	Selection *ui.Set[string]
	// OnOpen runs on Enter or double-click.
	OnOpen func(id string)
	// OnStar runs as the user toggles a star.
	OnStar func(id string)
}
```

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、聚焦和悬停状态沿用主题、密度与文字缩放；适用操作在自身或祖先禁用时停止处理。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnOpen`、`OnStar`。

调用方更新数据。

## 键盘操作

上下方向键、Home / End 移动选择；Enter 或双击打开；S 请求星标；Cmd/Ctrl+A 全选；Cmd/Ctrl 点击切换单项，Shift 点击选择范围。

## 限制

星标、已读更新、邮件下载与打开由调用方处理；列表只构建可见行。
