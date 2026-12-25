# 270 FileChangeCard 文件变更卡片

## 用途

预览一个文件的变更：增删行数、首处修改附近的差异行，提供接受、拒绝和打开完整差异的入口。

## 最小示例

```go
decision := ui.NewSignal(agent.FilePending)
change := agent.FileChange{Path: "ledger.md", Old: "Guests: 40\n", New: "Guests: 42\n"}
view := func() {
	agent.FileChangeCard(decision, func() agent.FileChange { return change }, agent.FileChangeCardOptions{
		OnOpenDiff: func() { fmt.Println("open the full diff") },
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func FileChangeCard(decision *ui.Signal[FileDecision], change func() FileChange, opts FileChangeCardOptions) ui.Element

type FileChangeCardOptions struct {
	// Preview is the diff lines shown; zero means 8.
	Preview int
	// OnOpenDiff asks the caller to show the full diff.
	OnOpenDiff func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Preview` | `int` | 8 | 从首处修改前两行起显示的差异行数。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- `FileChange` 字段：`Path`、`Old`、`New`；`Old` 为空表示新文件，`New` 为空表示删除。
- 差异由 `internal.LineDiff`（Myers 行差异）计算，文本不变时只算一次。
- 新增行带“+”、删除行带“−”和行号，颜色只是辅助。
- 决定状态 `FilePending`、`FileAccepted`、`FileRejected` 以图标和文字显示；已决定后显示“撤销”。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnOpenDiff`。

- `OpenDiff`：请求调用方打开完整差异。

## 键盘操作

- Tab 依次到“打开差异”“拒绝”“接受”（或“撤销”），Enter / Space 触发。

## 限制

- 只做行级差异；词级高亮由 Git 组扩展。
