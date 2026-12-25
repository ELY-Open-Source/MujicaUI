# 271 MultiFileDiffReview 多文件差异审阅

## 用途

审阅多个文件的变更：左侧文件列表，右侧所选文件的完整差异，逐文件接受或拒绝，全部接受，并显示审阅进度。

## 最小示例

```go
files := []agent.FileChange{
	{Path: "ledger.md", Old: "Guests: 40\n", New: "Guests: 42\n"},
	{Path: "menu.md", Old: "soup\n", New: "soup\ntart\n"},
}
decisions := ui.NewSignalFunc(make([]agent.FileDecision, len(files)), nil)
view := func() {
	agent.MultiFileDiffReview(decisions, files, agent.MultiFileDiffReviewOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func MultiFileDiffReview[V ui.ListValue[FileChange]](decisions *ui.Signal[[]FileDecision], files V, opts MultiFileDiffReviewOptions) ui.Element

type MultiFileDiffReviewOptions struct {
	// Height is 420 DIPs when zero.
	Height float32
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Height` | `float32` | 420 | 组件高度。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- 进度为“已审阅 N / 总数”，以文字和细进度条显示。
- 所选文件用选中底色和左侧竖条标出。
- 文件超过 200 个或差异超过 200 行时虚拟化。
- “全部接受”只接受尚未决定的文件，全部决定后禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

- Tab 进入文件列表；↑ ↓ 移动，Enter 选择；Tab 到右侧按钮后 Enter 接受或拒绝。

## 限制

- 文件很多时方向键只在已构建的可见行间移动，滚动后再继续。
