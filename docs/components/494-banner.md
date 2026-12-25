# 494 Banner 页面横幅

## 用途

页面顶部的通栏提示：信息、成功、警告、错误；可带操作和关闭按钮。

## 最小示例

```go
open := ui.NewSignal(true)
view := func() {
	core.Use(nil, func() {
		input.Banner(open, "Maintenance tonight at 22:00.", input.BannerOptions{
			Severity: func() core.Severity { return core.SeverityWarning },
			Action:   func() string { return "Details" },
			OnAction: func() { log.Println("show the details") },
		})
	})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Banner[M ui.StringValue](open *ui.Signal[bool], message M, opts BannerOptions) ui.Element

type BannerOptions struct {
	// Severity follows; nil is SeverityInfo.
	Severity func() core.Severity
	// Action follows and labels a button after the message; empty shows none.
	Action func() string
	// OnAction runs on a click of that button.
	OnAction func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Severity` | `func() core.Severity` | `SeverityInfo` | 严重程度；未知值 panic。 |
| `Action` | `func() string` | `""` | 操作按钮文字。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

图标、底边色条与浅色底同时表达严重程度；警告与错误出现或变化时播报。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnAction`。

## 键盘操作

Tab 到操作与关闭按钮；Enter/Space 触发。

## 限制

无。
