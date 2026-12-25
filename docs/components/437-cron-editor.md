# 437 CronEditor · Cron 编辑器

## 用途

编辑标准 5 字段 cron 表达式，逐字段解释、就地报告错误，并预览接下来的运行时间。

## 最小示例

```go
expr := ui.NewSignal("0 9 * * MON-FRI")
view := func() {
	datetime.CronEditor(expr, datetime.CronEditorOptions{Location: time.Local}).OnChange(func() {
		if _, err := datetime.ParseCron(expr.Peek()); err == nil {
			fmt.Println("schedule", expr.Peek())
		}
	})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func CronEditor(expr *ui.Signal[string], opts CronEditorOptions) ui.Element

type CronEditorOptions struct {
	// Location is the zone runs are computed in; required.
	Location *time.Location
	// Now follows and starts the preview; nil is the window's clock.
	Now func() time.Time
	// Runs is how many next runs show; zero means 5.
	Runs   int
	Hour12 bool
	Label  string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Location` | `*time.Location` | 必填 | 切分日期与显示时间所用的时区；为 nil 时 panic，不做隐式 UTC 转换。 |
| `Now` | `func() time.Time` | 零值（系统时钟） | 预览的起点。 |
| `Runs` | `int` | 0（即 5） | 预览的次数。 |
| `Hour12` | `bool` | false | 12 小时制显示时间。 |
| `Label` | `string` | 内置文案 | 辅助技术读出的名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

有效（字段卡片 + 运行时间）、错误（出错字段红框 + 说明，不显示预览）、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

- 在表达式框中输入；解释与预览随输入更新。

## 限制

- 支持列表、范围、步长、`*` 与月份/星期英文缩写；日与星期同时受限时任一匹配即运行（cron 惯例）。
- 夏令时跳过的时间不运行；重复的时间取第一次并标注。
- 只搜索未来五年。
