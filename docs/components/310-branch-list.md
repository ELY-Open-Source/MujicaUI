# 310 BranchList 分支列表

## 用途

分支列表：标出当前分支，显示上游与领先、落后数，每行提供调用方定义的操作按钮。

## 最小示例

```go
selected := ui.NewSignal("")
branches := []git.Branch{{Name: "main", Current: true, Upstream: "origin/main", Ahead: 2}}
actions := []git.GitAction{{ID: "delete", Label: "Delete", Icon: "trash-2"}}
view := func() {
	core.Use(nil, func() {
		git.BranchList(selected, branches, git.BranchListOptions{Actions: actions, OnAction: func(action, name string) {
			_, _ = action, name // run the action on the branch
		}}).Style(s.Height(200))
	})
}
ui.Render(view, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func BranchList[V ui.ListValue[Branch]](selected *ui.Signal[string], branches V, opts BranchListOptions) ui.Element

type BranchListOptions struct {
	// Actions show on every row; OnAction gets their IDs.
	Actions []GitAction
	// Status and Error follow and show the load state.
	Status func() data.DataStatus
	Error  func() string
	// OnAction runs on a row action with its ID and the branch name.
	OnAction func(action, item string)
	// OnSubmit runs on Enter or a double click on a branch.
	OnSubmit func(Branch)
}
```

`BranchListOptions`

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| Actions | []GitAction | nil | 每行的图标操作；ID、Label、Icon 必填且 ID 唯一，否则 panic。 |
| Status | DataStatus | DataReady | 加载、追加、失败状态。 |
| Error | string | "" | 失败说明。 |

`GitAction`

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| ID | string | 必填 | `Action()` 返回的标识。 |
| Label | string | 必填 | 按钮名称与提示。 |
| Icon | string | 必填 | icons/ 中的图标名。 |

`Branch` 见 BranchSelector。选择以分支名为键。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- 当前分支：对勾、加粗与“当前”文字。
- 领先 ↑n、落后 ↓n 以箭头与数字显示，朗读完整说明。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnAction`、`OnSubmit`。

## 键盘操作

- ↑/↓、Home/End 移动选择；行内操作按钮用 Tab 到达，Enter 或 Space 执行。

## 限制

- 操作由调用方执行；组件不确认危险操作，需要时在回调里使用 Popconfirm 等组件。
