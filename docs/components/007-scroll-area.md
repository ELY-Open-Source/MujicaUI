# 007 ScrollArea 滚动区域

## 用途

纵向、横向或双向滚动内容。支持滚轮、触控板、滚动条拖动与键盘；可读取、设置并保留滚动位置。基于 MyGo `ui.Scroll`。

## 最小示例

```go
offset := ui.NewScrollState()
view := func() {
	core.Use(nil, func() {
		layout.ScrollArea(offset, layout.ScrollAreaOptions{Label: "Log"}, func() {
			for range 50 {
				ui.Text("A line of the log")
			}
		}).Style(s.Height(200))
	})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ScrollArea(state *ui.ScrollState, opts ScrollAreaOptions, children func()) ui.Element

type ScrollAreaOptions struct {
	Direction ScrollDirection
	// Label names the region for assistive technology.
	Label string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Direction` | `ScrollDirection` | `ScrollVertical` | `ScrollVertical`、`ScrollHorizontal`、`ScrollBoth`；非法值 panic。 |
| `Label` | `string` | "" | 区域的无障碍名称。 |

需给区域尺寸（`Height`、`Grow` 等）。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- 内容溢出时区域可获得焦点，键盘焦点环画在区域内侧：先留 2 DIP 间隔，再画 2 DIP Focus 色环线，避免被父级裁剪。溢出状态在布局后变化时组件立即重建，焦点停靠随之更新。
- 不溢出时不进入 Tab 序列。
- 滚动条为 MyGo 叠加式滑块，颜色取主题 Scrollbar（TextMuted 50%），指针悬停时显示，不占布局空间。
- 切换主题、折叠周围布局都不重置位置。

## 事件

无。

## 键盘操作

焦点在区域或其内容上时：方向键滚动 40 DIP，Page Up/Down 与 Space/Shift+Space 翻页，Home/End 到顶部/底部（macOS 另有 Cmd+↑/↓）。文本输入等自行处理这些键的控件优先。

## 限制

- 滚动条只在悬停时显示，不提供常驻滚动条（MyGo 滚动条不占空间的设计）。
- 大量行请使用虚拟化列表，ScrollArea 会构建全部子项。
