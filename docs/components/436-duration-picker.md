# 436 DurationPicker · 时长选择器

## 用途

以时、分、秒三个数字框编辑时长，并检查范围。

## 最小示例

```go
length := ui.NewSignal(90 * time.Minute)
view := func() {
	opts := datetime.DurationPickerOptions{Min: 15 * time.Minute, Max: 8 * time.Hour}
	datetime.DurationPicker(length, opts).OnChange(func() { fmt.Println("length", length.Peek()) })
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func DurationPicker(value *ui.Signal[time.Duration], opts DurationPickerOptions) ui.Element

type DurationPickerOptions struct {
	// Seconds adds a seconds field.
	Seconds bool
	// Min and Max bound the duration; zero Max means 99:59:59.
	Min, Max time.Duration
	Label    string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Seconds` | `bool` | false | 显示秒字段；关闭时值须为整分钟。 |
| `Min / Max` | `time.Duration` | 0 / 99 时 59 分 59 秒 | 允许的范围。 |
| `Label` | `string` | 内置文案 | 辅助技术读出的名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、聚焦、超出范围（错误说明，值不写入）、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

- Tab 在三个字段间移动；↑/↓ 步进；键入数字后 Enter。

## 限制

- 超出范围的输入保留并报告，不会被夹取。
