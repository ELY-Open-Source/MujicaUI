# 326 ProcessList · 进程列表

## 用途

以表格列出进程，可按名称、PID、CPU、内存排序；结束进程前必须确认，确认后通过结果交给调用方执行。

## 最小示例

```go
procs := []code.Process{{PID: 7, Name: "archivist", CPU: 42, Memory: 50 << 20}, {PID: 9, Name: "herald", CPU: 3, Memory: 8 << 20}}
sort := ui.NewSignal(ui.SortOrder{Column: "cpu", Descending: true})
view := func() {
	code.ProcessList(procs, sort, code.ProcessListOptions{OnEnd: func(p code.Process) { fmt.Println("kill", p.PID) }}).Style(s.Height(240))
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ProcessList[V ui.ListValue[Process]](procs V, sort *ui.Signal[ui.SortOrder], opts ProcessListOptions) ui.Element

type ProcessListOptions struct {
	// OnEnd gets the process whose end the user confirmed.
	OnEnd func(Process)
}
```

排序只在切片或排序方式变化时进行；刷新数据请传入新切片。

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Process.PID`, `Name` | `string` | — | 进程号与名称；PID 是行的稳定键。 |
| `Process.CPU` | `float64` | 0 | 占用百分比。 |
| `Process.Memory` | `uint64` | 0 | 常驻内存字节数，显示为 KB/MB/GB。 |
| `ProcessListState.Sort` | `ui.SortOrder` | CPU 降序 | 列为 `name`、`pid`、`cpu`、`memory`，其他值 panic。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

选中行（Selection 背景与菱形）、排序列箭头、确认对话框（默认聚焦“取消”）、无进程、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnEnd`。

`End`：用户确认要结束的进程，没有则为 nil。

## 键盘操作

- Tab 到达表格；↑/↓、Home/End 选择；Delete 结束所选进程（先确认）。
- 点击列头排序，再点反向；每行结束按钮可用 Tab 到达。

## 限制

- 组件不发送信号，只回报确认结果。
