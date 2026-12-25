# 316 ReviewComment 评审评论

## 用途

行级评审讨论：显示文件与行号、评论列表，支持回复、解决与重新打开。

## 最小示例

```go
thread := ui.NewSignalFunc(git.ReviewThread{File: "main.go", Line: 12, Messages: []git.ReviewMessage{
	{Author: "Uika", When: time.Now(), Body: "Can this return early?"},
}}, nil)
draft := ui.NewSignal("")
toggle := func() {
	t := thread.Peek()
	t.Resolved = !t.Resolved
	thread.Set(t)
}
view := func() {
	core.Use(nil, func() {
		git.ReviewComment(thread.Get, draft, git.ReviewCommentOptions{OnResolve: toggle, OnReopen: toggle, OnReply: func(text string) {
			t := thread.Peek()
			t.Messages = append(slices.Clone(t.Messages), git.ReviewMessage{Author: "Sakiko", When: time.Now(), Body: text})
			thread.Set(t)
		}})
	})
}
ui.Render(view, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ReviewComment(thread func() ReviewThread, draft *ui.Signal[string], opts ReviewCommentOptions) ui.Element

type ReviewCommentOptions struct {
	// TimeFormat lays out message times; empty means "2006-01-02 15:04".
	TimeFormat string
	// OnReply runs with the reply sent.
	OnReply func(text string)
	// OnResolve and OnReopen run on their buttons.
	OnResolve, OnReopen func()
}
```

`ReviewThread`

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| File | string | 必填 | 文件路径。 |
| Line | int | 必填 | 行号，须为正。 |
| Resolved | bool | false | 已解决：隐藏回复框，显示“重新打开”。 |
| Messages | []ReviewMessage | 必填 | 至少一条评论（作者、时间、正文）。 |

`ReviewCommentOptions`

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| TimeFormat | string | "2006-01-02 15:04" | 时间格式。 |
| Disabled | bool | false | 禁用回复、解决与重新打开。 |

`draft` 保存回复草稿，发送后清空。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- 已解决：标题栏显示 Success 色图标与“已解决”。
- 回复按钮在草稿为空时禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnReply`、`OnResolve`、`OnReopen`。

## 键盘操作

- Tab 经过回复框与按钮；回复框内 Cmd+Enter（非 macOS 为 Ctrl+Enter）发送。

## 限制

- 评论正文为纯文本，不渲染 Markdown。
- 线程状态由调用方更新。
