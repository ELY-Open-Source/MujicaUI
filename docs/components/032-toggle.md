# 032 Toggle · 切换按钮

## 用途

保持按下状态的按钮，例如编辑器工具栏中的“加粗”。可显示文字、图标或二者兼有。

## 最小示例

```go
bold := ui.NewSignal(false)
view := func() {
	core.Use(nil, func() {
		input.Toggle(bold, "", input.ToggleOptions{Icon: icons.Must("bold"), Label: "Bold"})
	})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Toggle[L ui.StringValue](on *ui.Signal[bool], label L, opts ToggleOptions) ui.Element

type ToggleOptions struct {
	// Icon goes before the label.
	Icon *ui.SVG
	// Label names an icon-only toggle for assistive technology.
	Label string
}
```

`label` 与 `opts.Label` 至少提供一个，否则 panic。

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Icon` | `*ui.SVG` | nil | 显示在文字前的图标。 |
| `Label` | `string` | "" | 无文字按钮的无障碍名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

未按下（象牙底、描边）、按下（玫瑰底、酒红边框与文字，底部 2 DIP 横条标记——选中不只依赖颜色）、悬停、按住、聚焦（2 DIP 焦点环）、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

- Tab：聚焦。
- Space：按下或松开。

## 限制

- 基于 `ui.ToggleBase`，无障碍角色为 ToggleButton，按下状态由 MyGo 报告。
