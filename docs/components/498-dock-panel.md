# 498 DockPanel 停靠面板

## 用途

左、中、右、下四个停靠区，每区以标签页显示面板；把标签拖到区域或窗口边缘即停靠到那里。布局由调用方保存。

## 最小示例

```go
layout := ui.NewSignalFunc(input.DockLayout{}, nil)
view := func() {
	input.DockPanel(layout, []input.DockItem{
		{ID: "files", Title: "Files", Build: func() { ui.Text("Files") }},
		{ID: "terminal", Title: "Terminal", Build: func() { ui.Text("$") }},
	}).OnChange(func() { fmt.Println("save", layout.Peek()) })
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func DockPanel[V ui.ListValue[DockItem]](layout *ui.Signal[DockLayout], items V) ui.Element
```

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

拖动时四边出现停靠条，悬停的目标显示选中底色与强调边框；当前标签有下划线与选中底色。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

每区标签是一个 Tab 停靠点，左右键切换；在标签上按 Shift+Alt+←/→/↓ 停靠到左、右、下，Shift+Alt+↑ 回到中央，焦点跟随标签。

## 限制

区域尺寸固定（侧栏 220 DIP，底部 160 DIP）；需要调整时与 ResizablePanelGroup 组合。
