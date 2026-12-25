# 285 EvalResultTable 评测结果表

## 用途

列出评测用例、得分与通过/失败，顶部显示通过数，每行可查看差异。

## 最小示例

```go
selected := ui.NewSignal("")
cases := []feedback.EvalCase{{ID: "c1", Name: "Greets by title", Score: 0.98, Passed: true}, {ID: "c2", Name: "Refuses forgery", Score: 0.41}}
view := func() {
	feedback.EvalResultTable(selected, cases, feedback.EvalResultTableOptions{OnDiff: func(id string) {
		// open expected and actual output side by side
	}}).Style(s.Height(260))
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func EvalResultTable[V ui.ListValue[EvalCase]](selected *ui.Signal[string], cases V, opts EvalResultTableOptions) ui.Element

type EvalResultTableOptions struct {
	// Decimals of scores; zero means 2.
	Decimals int
	// Status and Error follow, as a DataTable's.
	Status func() data.DataStatus
	Error  func() string
	// OnRetry runs on a click on a failed load's retry.
	OnRetry func()
	// Version follows and changes when cases are edited in place.
	Version func() int
	// Sort is the table's order; nil is the table's own.
	Sort *ui.Signal[ui.SortOrder]
	// OnDiff runs with the case to show differences for.
	OnDiff func(id string)
	// OnSubmit runs on Enter or a double click on a row.
	OnSubmit func(r EvalCase)
	// OnSort runs as a header click or menu choice changes Sort.
	OnSort func(order ui.SortOrder)
}
```

`EvalCase`

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| ID | string | 必填 | 唯一标识。 |
| Name | string | "" | 用例名。 |
| Score | float64 | 0 | 得分；非有限值 panic。 |
| Passed | bool | false | 是否通过。 |

`EvalResultTableOptions`

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| Decimals | int | 0（即 2） | 得分小数位；为负 panic。 |
| Status | DataStatus | DataReady | 加载、失败状态。 |
| Error | string | "" | 失败说明。 |
| Version | int | 0 | 原地修改数据时递增；新切片或长度变化自动刷新。 |

通过数与数据校验按数据版本缓存。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- 结果列为图标加“通过/失败”文字与颜色。
- 顶部“通过 n / m”与比例条。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnRetry`、`OnDiff`、`OnSubmit`、`OnSort`。

## 键盘操作

- ↑/↓ 选择行；差异按钮用 Tab 到达，Enter 或 Space 触发。

## 限制

- 差异内容由调用方显示，例如用 DiffViewer。
