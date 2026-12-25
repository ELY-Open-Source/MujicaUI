# 401 ChannelList 频道列表

## 用途

展示频道与私信、未读计数、静音和置顶标记，支持折叠分组与频道选择。

## 最小示例

```go
groups := []messaging.ChannelGroup{{ID: "ch", Title: "Channels", Channels: []messaging.Channel{
	{ID: "general", Name: "general", Unread: 3},
	{ID: "rehearsal", Name: "rehearsal", Pinned: true},
}}}
selected := ui.NewSignal("general")
view := func() {
	core.Use(nil, func() {
		messaging.ChannelList(selected, groups, messaging.ChannelListOptions{}).OnChange(func() {
			_ = selected.Get() // show that channel
		})
	})
}
ui.Render(view, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ChannelList[V ui.ListValue[ChannelGroup]](selected *ui.Signal[string], groups V, opts ChannelListOptions) ui.Element

type ChannelListOptions struct {
	// Height defaults to 360 DIP.
	Height float32
}
```

分组 ID、频道 ID 必须唯一，名称必填，`Unread` ≥ 0。`Direct`、`Presence`、`Muted`、`Pinned` 控制展示。替换分组切片也会刷新。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、聚焦和悬停状态沿用主题、密度与文字缩放；适用操作在自身或祖先禁用时停止处理。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Tab 进入；上下方向键切换行；Enter / Space 选择或折叠；分组标题上的左、右方向键折叠、展开。

## 限制

业务连接、静音设置与置顶持久化由调用方维护。分组排序与校验在数据或 Revision 变化时进行，可见行由 MyGo List 构建。
