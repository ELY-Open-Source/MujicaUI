# 500 ActivityFeed 活动流

## 用途

按日分组显示“参与者 动作 对象 时间”，今天与昨天用文字，其余显示日期；只构建可见行。

## 最小示例

```go
events := []feedback.Activity{
	{ID: "1", Actor: "Lin", Action: "commented on", Object: "Quarterly report", Time: time.Now()},
}
view := func() {
	feedback.ActivityFeed(events, feedback.ActivityFeedOptions{}).Style(s.Size(380, 280))
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ActivityFeed[V ui.ListValue[Activity]](items V, opts ActivityFeedOptions) ui.Element

type ActivityFeedOptions struct {
	// Location decides which day an event falls on; nil is time.Local.
	Location *time.Location
	// Today fixes the day called Today; zero uses the clock.
	Today core.Date
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Location` | `*time.Location` | `time.Local` | 按哪个时区划分日期。 |
| `Today` | `core.Date` | 时钟 | 固定“今天”。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

日期标题使用衬线字与旧金细线；无数据时显示空状态。

## 事件

无。

## 键盘操作

滚动容器按 MyGo 规则滚动。

## 限制

分组只在条数、首尾 ID 或时区变化时重算；中间条目原地修改需换新切片。
