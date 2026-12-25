# 208 TableBlock 表格块

## 用途

在消息中显示小型表格：表头加粗，列按内容宽度排列并铺满消息宽度，过宽时横向滚动；可复制为 TSV。

## 最小示例

```go
view := func() {
	chat.TableBlock([]string{"Guest", "Seat"}, [][]string{{"Marie", "1"}}, chat.TableBlockOptions{
		OnCopy: func() { fmt.Println("copied as TSV") },
	})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func TableBlock(header []string, rows [][]string, opts TableBlockOptions) ui.Element

type TableBlockOptions struct {
	// Align sets each column's alignment: s.Start, s.Center or s.End; missing columns start.
	Align []s.Alignment
	// OnCopy runs after the table is written to the clipboard.
	OnCopy func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Align` | `[]s.Alignment` | 全部 `ui.Start` | 各列对齐：`ui.Start`、`ui.Center`、`ui.End`；多于列数 panic。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

复制后按钮 2 秒内显示对勾。

## 事件

交互动作由选项中的回调处理：`OnCopy`。

## 键盘操作

Tab 到复制按钮，Enter 或 Space 复制。

## 限制

- 不排序、不选择；需要这些功能请使用 DataTable（069 起）。
