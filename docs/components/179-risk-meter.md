# 179 RiskMeter

风险等级。

## 用途

分段刻度显示风险等级，当前段上方有菱形标记，并显示等级名称与说明。

## 最小示例

```go
level := ui.NewSignal(4)
view := func() {
	finance.RiskMeter(level.Get, finance.RiskMeterOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func RiskMeter(level func() int, opts RiskMeterOptions) ui.Element

type RiskMeterOptions struct {
	// Levels rise in risk; nil uses five built-in levels.
	Levels []RiskLevel
	// Label names the meter; empty uses the built-in "Risk level".
	Label string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Levels` | `[]RiskLevel` | 内置五级 | 各级名称与说明，至少两级。 |
| `Label` | `string` | 内置“Risk level” | 名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

各等级。

## 事件

无。

## 键盘操作

不获取焦点；以计量角色读出“第 n 级，共 N 级”和名称。

## 限制

- 颜色只辅助：位置标记与等级文字同时表达等级。
