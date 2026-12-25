# 019 Link 链接

## 用途

带下划线的链接文本：打开外部地址、在 MyGo Router 中跳转路径，或作为应用内动作。可以显示打开失败的反馈。

## 最小示例

```go
view := func() {
	core.Use(nil, func() {
		details, charter := ui.NewSignal(false), func() string { return "https://example.com/charter" }
		ui.Column().Children(func() {
			display.Link("Read the charter", display.LinkOptions{URL: charter})
			display.Link("Show details", display.LinkOptions{OnClick: func() { details.Set(!details.Peek()) }})
		})
	})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Link[L ui.StringValue](label L, opts LinkOptions) ui.Element

type LinkOptions struct {
	// URL follows and opens in the browser; paths go to the router.
	URL func() string
	// Error follows: the caller's open failure, shown below the link.
	Error func() string
	// OnClick runs on each activation, except on a path: MyGo's router takes that one.
	OnClick func()
}
```

`label` 必填，空字符串 panic。

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `URL` | `func() string` | `""` | 有协议的地址用系统默认应用打开。没有协议的路径（如 `/notes/42`、`?tab=info`）在 MyGo Router 中跳转。为空时是应用内动作。 |
| `Error` | `func() string` | `""` | 调用方提供的打开失败说明，显示在链接下方，也报告给辅助技术。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- 默认：`AccentText` 颜色，始终带 1 DIP 下划线。外部地址后面带“外部链接”小图标。
- 悬停 / 按下：文字与下划线变为 `Text` 颜色，布局不变。
- 聚焦：2 DIP 焦点环。
- 错误：格式不正确的地址（无法解析，或 http/https 缺少主机名）不会打开，下方显示“无法打开此链接：地址”；`Error` 非空时优先显示 `Error`。

## 事件

交互动作由选项中的回调处理：`OnClick`。

## 键盘操作

| 按键 | 作用 |
| --- | --- |
| Tab | 聚焦链接 |
| Enter | 激活 |

## 限制

- 路径是否交给 Router 由 MyGo 决定。没有 Router 时，路径会被当作 URL 交给系统打开。
- 链接不能嵌入 `ui.RichText` 句子中作为行内元素，因为外部图标和错误说明需要额外的行布局。行内链接请直接使用 `ui.Link`。
