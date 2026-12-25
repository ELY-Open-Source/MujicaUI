# 312 StashList 贮藏列表

## 用途

贮藏列表，每行提供应用、弹出与删除。

## 最小示例

```go
selected := ui.NewSignal("")
stashes := []git.Stash{{Ref: "stash@{0}", Message: "WIP on main", Branch: "main"}}
view := func() {
	core.Use(nil, func() {
		git.StashList(selected, stashes, git.StashListOptions{OnAction: func(action, ref string) {
			_, _ = action, ref // run git stash apply, pop or drop
		}}).Style(s.Height(200))
	})
}
ui.Render(view, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func StashList[V ui.ListValue[Stash]](selected *ui.Signal[string], stashes V, opts StashListOptions) ui.Element

type StashListOptions struct {
	// Status and Error follow and show the load state.
	Status func() data.DataStatus
	Error  func() string
	// OnAction runs on "apply", "pop" or "drop" with the stash ref.
	OnAction func(action, item string)
	// OnSubmit runs on Enter or a double click on a stash.
	OnSubmit func(Stash)
}
```

`Stash`

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| Ref | string | 必填 | 如 stash@{0}；为空时 panic。 |
| Message | string | "" | 贮藏说明。 |
| Branch | string | "" | 创建时所在分支。 |

`StashListOptions`

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| Status | DataStatus | DataReady | 加载、追加、失败状态。 |
| Error | string | "" | 失败说明。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- Ref 为等宽 AccentText；三个操作为带名称与提示的图标按钮。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnAction`、`OnSubmit`。

## 键盘操作

- ↑/↓ 移动选择；操作按钮用 Tab 到达，Enter 或 Space 执行。

## 限制

- 删除不带确认；需要时由调用方在回调里确认。
