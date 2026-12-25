# 331 ProblemsPanel · 问题面板

## 用途

列出错误、警告与信息，按文件分组并按行列排序，可按级别过滤，打开问题时回调跳转。

## 最小示例

```go
problems := []code.Problem{{ID: "p1", Severity: code.ProblemError, File: "court/seal.go", Line: 12, Col: 5, Message: "undefined: Decree"}}
hidden, collapsed := ui.NewSignal([3]bool{}), ui.NewSet[string]()
view := func() {
	code.ProblemsPanel(problems, hidden, collapsed, code.ProblemsPanelOptions{OnOpen: func(p code.Problem) {
		fmt.Println("go to", p.File, p.Line)
	}}).Style(s.Height(240))
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ProblemsPanel[V ui.ListValue[Problem]](problems V, hidden *ui.Signal[[3]bool], collapsed *ui.Set[string], opts ProblemsPanelOptions) ui.Element

type ProblemsPanelOptions struct {
	// OnOpen runs with the problem the user opened.
	OnOpen func(Problem)
}
```

分组排序只在数据、过滤或折叠变化时进行。

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Problem.Severity` | `ProblemSeverity` | `ProblemError` | `ProblemError`、`ProblemWarning`、`ProblemInfo`；越界 panic。 |
| `Problem.File`, `Line`, `Col` | `int` | — | 位置。 |
| `Problem.Message`, `Source` | `string` | — | 说明与来源（如编译器名）。 |
| `ProblemsPanelState.Hidden` | `[3]bool` | 全显示 | 被隐藏的级别。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

级别按钮带图标与计数；问题行用不同形状的图标（圆叉、三角、圆 i）与颜色共同标识级别，并有无障碍名称；选中行 Selection 与菱形；无问题；禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnOpen`。

`Opened`：用户打开的问题。

## 键盘操作

- Tab 到达级别按钮与列表；↑/↓ 选择；Enter 或双击打开问题，在文件行上折叠/展开；← 折叠、→ 展开。

## 限制

- 同一文件的问题按行、列排序，文件按路径排序。
