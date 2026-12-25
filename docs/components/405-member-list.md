# 405 MemberList 成员列表

## 用途

将成员分成在线、离线两组，展示头像、状态、角色并提供选择与打开事件。

## 最小示例

```go
selected := ui.NewSignal("")
members := []messaging.Member{
	{ID: "1", Name: "Sakiko", Presence: messaging.PresenceOnline, Role: "Leader"},
	{ID: "2", Name: "Umiri", Presence: messaging.PresenceOffline},
}
view := func() {
	core.Use(nil, func() {
		messaging.MemberList(selected, members, messaging.MemberListOptions{
			OnOpen: func(id string) {}, // show that member's profile
		})
	})
}
ui.Render(view, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func MemberList[V ui.ListValue[Member]](selected *ui.Signal[string], members V, opts MemberListOptions) ui.Element

type MemberListOptions struct {
	// Height is the list's height; zero means 360.
	Height float32
	// OnOpen runs on Enter or double-click.
	OnOpen func(id string)
}
```

`Image`、`Presence`、`Role` 控制展示。修改在线分组时替换成员切片，缓存仅在切片变化时重建。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、聚焦和悬停状态沿用主题、密度与文字缩放；适用操作在自身或祖先禁用时停止处理。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnOpen`。

## 键盘操作

Tab 聚焦列表；上下方向键选择；Home / End 首尾；Enter 或双击打开成员。

## 限制

分组缓存依据切片身份与长度；成员数据变化后替换切片。
