# 432 TimezoneSelect · 时区选择

## 用途

按城市名或偏移搜索 IANA 时区，常用时区置顶，显示当前偏移。

## 最小示例

```go
zone := ui.NewSignal("Asia/Shanghai")
view := func() {
	datetime.TimezoneSelect(zone, datetime.TimezoneSelectOptions{}).OnChange(func() { fmt.Println("zone", zone.Peek()) })
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func TimezoneSelect(zone *ui.Signal[string], opts TimezoneSelectOptions) ui.Element

type TimezoneSelectOptions struct {
	// Zones are the IANA names offered; empty uses built-ins.
	Zones []string
	// Common are pinned first; empty uses a built-in short list.
	Common []string
	// Now follows and dates the offsets; nil is the window's clock.
	Now   func() time.Time
	Label string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Zones` | `[]string` | 内置世界列表 | 可选时区。 |
| `Common` | `[]string` | 内置常用列表 | 置顶的常用时区。 |
| `Now` | `func() time.Time` | 零值（系统时钟） | 计算偏移所用的时刻（夏令时会改变偏移）。 |
| `Label` | `string` | 内置文案 | 辅助技术读出的名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

关闭、打开（搜索框 + 分组列表）、高亮、已选（勾）、无结果、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

- Enter、Space 或 ↓ 打开；输入搜索；↑/↓ 移动高亮；Enter 选择；Escape 关闭。

## 限制

- 内嵌 `time/tzdata`，离线可用；未知时区名 panic。
