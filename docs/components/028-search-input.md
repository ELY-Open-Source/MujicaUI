# 028 SearchInput 搜索框

## 用途

搜索模式：放大镜、输入、清空与提交。查找栏模式（`Find`）：在此基础上显示匹配数量、上一项与下一项，对应 MyGo 的 Search field 与 Find bar。匹配由调用方计算。

## 最小示例

```go
query, current := ui.NewSignal(""), ui.NewSignal(0)
text := "rose lys rose crown rose"
matches := func() int {
	if query.Get() == "" {
		return 0
	}
	return strings.Count(text, query.Get())
}
view := func() {
	input.SearchInput(query, input.SearchInputOptions{Find: true, Matches: matches, Current: current,
		OnMove: func() { fmt.Println("show match", current.Peek()) }})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func SearchInput(query *ui.Signal[string], opts SearchInputOptions) (root, in ui.Element)

type SearchInputOptions struct {
	// Placeholder is empty for the built-in "Search" or "Find".
	Placeholder string
	// Label names the field; empty uses the placeholder.
	Label string
	// Find turns on find-bar mode: match count, previous and next.
	Find bool
	// Matches follows and is how many matches the caller found for the query.
	Matches func() int
	// Current is the chosen match index; Find mode requires it and keeps it inside Matches.
	Current *ui.Signal[int]
	// OnMove runs after the user went to another match, which OnChange does not hear.
	OnMove func()
	// OnSubmit runs on Enter, which goes to the next match in Find mode instead.
	OnSubmit func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Placeholder` | `string` | “搜索”或“查找” | 占位文字。 |
| `Label` | `string` | 占位文字 | 无障碍名称。 |
| `Find` | `bool` | `false` | 开启查找栏模式。 |
| `Matches` | `func() int` | `0` | 匹配数量；负数 panic。 |
| `Current` | `*ui.Signal[int]` | `nil` | 当前匹配下标；`Find` 时必填，组件会把它夹在有效范围内。 |

## 状态

同 TextInput；查找栏模式下显示“第 n 项，共 m 项”或“无匹配”（状态角色，变化时可被朗读），无匹配时上一项/下一项禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnMove`、`OnSubmit`。

## 键盘操作

搜索模式：Enter 提交，Escape 清空。查找栏模式：Enter 下一项，Shift+Enter 上一项，macOS 上 Cmd+G / Shift+Cmd+G、其他平台 F3 / Shift+F3（窗口级），循环到首尾；Escape 清空。

## 限制

- 没有“完成/关闭”按钮；是否显示查找栏由调用方决定。
