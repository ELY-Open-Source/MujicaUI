# 435 WeekPicker · 周选择器

## 用途

选择整周：悬停时预览整周，值为该周第一天。

## 最小示例

```go
week := ui.NewSignal(core.Date{})
view := func() {
	monday := func() datetime.WeekStart { return datetime.WeekStartMonday }
	datetime.WeekPicker(week, datetime.WeekPickerOptions{WeekStart: monday, Clearable: true}).
		OnChange(func() { fmt.Println("week of", week.Peek()) })
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func WeekPicker(value *ui.Signal[core.Date], opts WeekPickerOptions) ui.Element

type WeekPickerOptions struct {
	// WeekStart follows; nil takes the locale's.
	WeekStart func() WeekStart
	// Min and Max follow and bound the chosen week's days.
	Min, Max func() core.Date
	// Today is marked; zero uses the window's clock.
	Today     core.Date
	Clearable bool
	Label     string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `WeekStart` | `func() WeekStart` | `WeekStartLocale` | 周起始日：跟随语言或周日、周一、周六。 |
| `Min / Max` | `Date` | 零值 | 所选周必须落在范围内。 |
| `Today` | `core.Date` | 零值（系统时钟） | 标记为今天的日期。 |
| `Clearable` | `bool` | false | 显示清空按钮。 |
| `Label` | `string` | 内置文案 | 辅助技术读出的名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

关闭、打开（整周预览带、已选周）、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

- Enter、Space 或 ↓ 打开；方向键移动；Enter 选择所在周；Escape 关闭。

## 限制

- 值不是周起始日时 panic；更换周起始日后由调用方重设值。
