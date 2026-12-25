# 157 DrawingToolbar

## 用途

画线工具栏；当前工具；锁定与清除；键盘快捷键提示。

## 最小示例

```go
	var drawings chart.DrawingTools
	view := func() {
		chart.DrawingToolbar(&drawings, chart.DrawingToolbarOptions{Horizontal: true})
	}
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func DrawingToolbar(d *DrawingTools, opts DrawingToolbarOptions) ui.Element

type DrawingToolbarOptions struct {
	// Horizontal uses a row; the default uses a column.
	Horizontal bool
}
```

传入 DrawingTools；Horizontal=true 横向，默认纵向；工具名称附快捷键提示。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

浅深主题沿用窗口设置；交互组件遵循祖先 Disabled；调用方持有选择及展开状态。

## 事件

无。

## 键盘操作

Tab 进入工具栏；方向键移动焦点，Enter 激活；Alt+1 至 Alt+6 选择工具。

## 限制

数据由调用方提供；更新数据时替换切片，缓存按切片身份失效。行情读取、交易及持久化由调用方负责。
