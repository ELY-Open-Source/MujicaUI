# 091 Alert 提示条

## 用途

在页面内显示一条信息、成功、警告或错误提示，可带标题、一个操作按钮和关闭按钮。严重程度同时由左侧色条、图标和无障碍名称（如“Error”）表达，不只靠颜色。

## 最小示例

```go
open := ui.NewSignal(true)
feedback.Alert(open, "The archive could not be read.", feedback.AlertOptions{
	Severity: core.SeverityError,
	Title:    "Import failed",
	Action:   "Retry",
	OnAction: func() {
		// retry the import
	},
})
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Alert[M ui.StringValue](open *ui.Signal[bool], message M, opts AlertOptions) ui.Element

type AlertOptions struct {
	Severity core.Severity
	// Title goes above the message in bold; empty shows none.
	Title string
	// Action labels a button at the end; empty shows none.
	Action string
	// OnAction runs as the user clicks the Action button.
	OnAction func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Severity` | `core.Severity` | `SeverityInfo` | `SeverityInfo`、`SeveritySuccess`、`SeverityWarning`、`SeverityError`。 |
| `Title` | `string` | `""` | 正文上方的粗体标题。 |
| `Action` | `string` | `""` | 操作按钮文字；为空不显示。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

四种严重程度；操作与关闭按钮有悬停、按下和 2 DIP 焦点环。警告与错误在出现或文字变化时通过 `Context.Announce` 播报一次。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnAction`。

- `Action`：操作按钮被点击或经键盘触发。

## 键盘操作

Tab 依次聚焦操作按钮与关闭按钮；Enter 或 Space 触发。

## 限制

- 信息与成功提示不主动播报，避免页面加载时打扰读屏用户。
- 关闭不带退出动画；需要动画时由调用方在外层加 `Transition`。
