# 330 SearchPanel · 多文件搜索

## 用途

展示多文件搜索结果：按文件分组、可折叠，匹配预览带高亮；提供包含与排除模式输入。

## 最小示例

```go
results := []code.SearchFileResult{{Path: "court/seal.go", Matches: []code.SearchMatch{{Line: 12, Text: "func Seal() {", Start: 5, End: 9}}}}
state := ui.NewSignalFunc(code.SearchPanelState{Query: "seal"}, nil)
view := func() {
	code.SearchPanel(results, state, code.SearchPanelOptions{OnOpen: func(o code.SearchOpen) {
		fmt.Println("open", o.Path, o.Line)
	}}).Style(s.Height(280))
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func SearchPanel[V ui.ListValue[SearchFileResult]](results V, state *ui.Signal[SearchPanelState], opts SearchPanelOptions) ui.Element

type SearchPanelOptions struct {
	// Status follows and shows a search in progress or failed; nil is DataReady.
	Status func() data.DataStatus
	// Error follows and describes a failed search.
	Error func() string
	// OnSearch asks the caller to search again.
	OnSearch func()
	// OnOpen runs on a hit the user opened.
	OnOpen func(SearchOpen)
}
```

行列表虚拟化。

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `SearchFileResult.Path` | `string` | 必填 | 文件路径，也是折叠键。 |
| `SearchMatch.Line`, `Text` | `string` | — | 行号与行文字。 |
| `SearchMatch.Start`, `End` | `int` | — | 匹配在 `Text` 中的字节范围；越界 panic。 |
| `SearchPanelState.Query`, `Include`, `Exclude` | `string` | "" | 查询与包含、排除模式（格式由调用方解释）。 |
| `Status`, `Error` | `func() data.DataStatus, func() string` | `DataReady` | 搜索中或失败。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

结果摘要、文件标题（折叠箭头与匹配数）、匹配行（Selection 背景与粗体下划线标出匹配）、选中行（Selection 与菱形）、搜索中、失败（可重试）、未输入、无结果、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnSearch`、`OnOpen`。

## 键盘操作

- Tab 依次到达查询、包含、排除与结果列表。
- ↑/↓ 选择；Enter 或双击：打开匹配，或折叠/展开文件；文件行上 ← 折叠、→ 展开。

## 限制

- 长行只显示匹配前 40 个字节。
