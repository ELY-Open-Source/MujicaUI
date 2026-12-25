# 324 CommandHistory · 命令历史

## 用途

按时间倒序列出执行过的命令，可搜索，并通过回调重新运行。

## 最小示例

```go
history := []code.HistoryEntry{{ID: "1", Command: "git status"}, {ID: "2", Command: "go test ./...", ExitCode: 1}}
query := ui.NewSignal("")
view := func() {
	code.CommandHistory(history, query, func(e code.HistoryEntry) { fmt.Println("run", e.Command) }).Style(s.Height(240))
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func CommandHistory[V ui.ListValue[HistoryEntry]](entries V, query *ui.Signal[string], onReplay func(HistoryEntry)) ui.Element
```

列表虚拟化，筛选只在条目数或查询变化时重算。

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `HistoryEntry.Command` | `string` | 必填 | 命令文字。 |
| `HistoryEntry.Time` | `time.Time` | 零值不显示 | 执行时间。 |
| `HistoryEntry.ExitCode` | `int` | 0 | 非零时显示“退出码 n”。 |
| `CommandHistoryState.Query` | `string` | "" | 搜索文字，不区分大小写。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、选中（Selection 背景与菱形标记）、失败命令（Danger 退出码）、无历史、无匹配、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

`Replayed`：要重新运行的条目，没有则为 nil。

## 键盘操作

- Tab 依次到达搜索框与列表；↑/↓、Home/End 选择；输入字母按命令定位。
- Enter 或双击：重放当前条目；每行的重放按钮可用 Tab 到达。

## 限制

- 只追加或整体替换 `entries` 会被识别；原地修改中间条目后请传入新切片。
