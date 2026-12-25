# 323 TerminalSearch · 终端搜索

## 用途

在终端的滚动缓冲与屏幕中查找文字，显示匹配数，上下跳转并把当前匹配滚动到可见处。

## 最小示例

```go
var term code.TerminalState
term.Write("build ok\r\nerror: missing seal\r\n")
query, current := ui.NewSignal(""), ui.NewSignal(0)
view := func() {
	ui.Column().Style(s.Gap(8)).Children(func() {
		code.TerminalSearch(&term, query, current)
		code.Terminal(&term, code.TerminalOptions{}).Style(s.Height(160))
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func TerminalSearch(term *TerminalState, query *ui.Signal[string], current *ui.Signal[int]) ui.Element
```

匹配在查询或终端内容变化时重算一次，不逐帧计算；匹配结果写入 `term`，由同一 `TerminalState` 的 `Terminal` 绘制下划线，当前匹配加框。

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `TerminalSearchState.Query` | `string` | "" | 查找文字，不区分大小写。 |
| `TerminalSearchState.Current` | `int` | 0 | 当前匹配序号，从 0 开始。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

无查询、有匹配（“第 n 项，共 m 项”）、无匹配（“无匹配”）、禁用；终端中其余匹配为 AccentText 下划线，当前匹配加 AccentText 框。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

- Enter / Shift+Enter：下一项 / 上一项；macOS 上 Cmd+G / Shift+Cmd+G，其他平台 F3 / Shift+F3。
- 上一项、下一项按钮可用 Tab 到达。

## 限制

- 只做纯文字匹配，不支持正则与整词；跨行文字不会匹配。
