# 097 Result 结果页

## 用途

任务完成后的整页结果：成功、失败或无权限，附说明与下一步操作。组件只报告选择了哪个操作，不执行跳转。标题与操作之间用旧金色细线与菱形分隔。

## 最小示例

```go
feedback.Result(feedback.ResultOptions{
	Kind:        feedback.ResultForbidden,
	Description: "You need the Editor role to change billing.",
	Actions:     []feedback.ResultAction{{ID: "request", Label: "Request access"}, {ID: "back", Label: "Go back"}},
	OnAction: func(id string) {
		switch id {
		case "request": // send the request
		case "back": // navigate back
		}
	},
})
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Result(opts ResultOptions) ui.Element

type ResultOptions struct {
	Kind ResultKind
	// Title uses the kind's built-in copy when empty.
	Title       string
	Description string
	// Actions are the next steps; the first is the primary button.
	Actions []ResultAction
	// OnAction runs with the ID of the clicked action.
	OnAction func(id string)
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Kind` | `ResultKind` | `ResultSuccess` | `ResultSuccess`、`ResultFailure`、`ResultForbidden`；未知值 panic。 |
| `Title` | `string` | 按类型的内置文案 | 衬线标题。 |
| `Description` | `string` | `""` | 说明。 |
| `Actions` | `[]ResultAction` | 无 | 下一步操作；第一个为主按钮，其余为次按钮。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

图标（对勾、叉、盾牌）与标题文字共同表达结果，不只靠颜色。按钮有悬停、按下与焦点状态。

## 事件

交互动作由选项中的回调处理：`OnAction`。

## 键盘操作

Tab 按顺序聚焦操作按钮；Enter 或 Space 触发。

## 限制

- 不含路由；导航由调用方完成。
