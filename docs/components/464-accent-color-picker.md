# 464 AccentColorPicker

主色选择。

## 用途

从候选色中选择主色；承载浅色文字对比度不足 4.5:1 的候选带警示标记，选中时给出提示。

## 最小示例

```go
accent := ui.NewSignal(s.Hex("#7D2034"))
render(func() { account.AccentColorPicker(accent, account.AccentColorPickerOptions{}) })
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func AccentColorPicker(color *ui.Signal[s.Color], opts AccentColorPickerOptions) ui.Element

type AccentColorPickerOptions struct {
	// Candidates defaults to the built-in court palette; read once.
	Candidates []s.Color
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Candidates` | `[]s.Color` | 内置 8 色 | 候选色。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、选中（外框与勾选）、对比度不足（警示图标与说明）、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Tab 进入单选组，←/→ 移动，Space 选择。

## 限制

- 对比度按 OnAccent 文字计算；只标记，不阻止选择。
