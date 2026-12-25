# 332 OutputPanel · 输出面板

## 用途

显示多个输出通道之一，跟随尾部，支持 ANSI 颜色；清空请求通过结果交给调用方。

## 最小示例

```go
channels := ui.NewSignalFunc([]code.OutputChannel{{ID: "build", Name: "Build", Lines: []string{"compiling court", "\x1b[32mok\x1b[0m"}}}, nil)
channel, follow := ui.NewSignal("build"), ui.NewSignal(true)
view := func() {
	code.OutputPanel(channels, channel, follow, code.OutputPanelOptions{OnClear: func(name string) {
		all := slices.Clone(channels.Peek())
		for i := range all {
			if all[i].Name == name {
				all[i].Lines = nil
			}
		}
		channels.Set(all)
	}}).Style(s.Height(240))
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func OutputPanel[V ui.ListValue[OutputChannel]](channels V, channel *ui.Signal[string], follow *ui.Signal[bool], opts OutputPanelOptions) ui.Element

type OutputPanelOptions struct {
	// OnClear runs with the name of the channel to clear.
	OnClear func(name string)
}
```

通道为空或 `Channel` 越界时 panic。行列表虚拟化。

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `OutputChannel.Name`, `Lines` | `[]string` | — | 通道名与内容，行内可含 ANSI 样式。 |
| `OutputPanelState.Channel` | `int` | 0 | 当前通道。 |
| `OutputPanelState.Follow` | `bool` | 首次为 true | 跟随尾部。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

通道下拉、跟随按钮按下、清空按钮、无输出、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnClear`。

## 键盘操作

- Tab 到达通道下拉、跟随按钮、清空按钮与输出列表；下拉中方向键选择。

## 限制

- 只渲染 SGR 样式，其余控制序列原样保留（与 `internal.ParseAnsi` 一致）。
