# 329 FindWidget · 查找替换

## 用途

在文本中查找与替换：区分大小写、整词、正则表达式，显示匹配数并上下跳转。

## 最小示例

```go
text := ui.NewSignal("the seal and the seal")
state := ui.NewSignal(code.FindState{Query: "seal", Replacement: "signet", ShowReplace: true})
view := func() {
	code.FindWidget(text, state, code.FindWidgetOptions{OnReplace: func(int) { fmt.Println(text.Peek()) }})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func FindWidget(text *ui.Signal[string], state *ui.Signal[FindState], opts FindWidgetOptions) ui.Element

type FindWidgetOptions struct {
	// ReadOnly follows and hides replacing.
	ReadOnly func() bool
	// OnMove runs after the user searched or went to another match.
	OnMove func()
	// OnReplace runs after the user replaced n matches.
	OnReplace func(n int)
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `FindState.Query`, `Replacement` | `string` | "" | 查找与替换文字；正则模式下替换支持 `$1` 分组。 |
| `MatchCase`, `WholeWord`, `Regex` | `bool` | false | 区分大小写、整词、正则。 |
| `ShowReplace` | `bool` | false | 展开替换行。 |
| `Current` | `int` | 0 | 当前匹配。 |
| `ReadOnly` | `func() bool` | false | 隐藏替换。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

选项按钮按下状态、匹配计数、无匹配、正则错误（Danger 文字说明具体错误）、替换按钮在无匹配时禁用、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnMove`、`OnReplace`。

## 键盘操作

- Enter / Shift+Enter：下一项 / 上一项；macOS Cmd+G，其他平台 F3。
- 替换输入框中 Enter：替换当前项。
- Tab 依次到达展开按钮、查找框、上下按钮、三个选项与替换控件。

## 限制

- 使用 Go 的 RE2 正则语法，不支持回溯引用。
- 不在编辑器中绘制高亮，调用方用 `Matches()` 自行标记。
