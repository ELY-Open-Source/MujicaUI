# 083 Drawer 抽屉

## 用途

从窗口四边之一滑出的面板，用于筛选、详情和设置。可选模态或非模态。

## 最小示例

```go
open := ui.NewSignal(true)
view := func() {
	input.Button("Filters", func() { open.Set(true) }, input.ButtonOptions{})
	overlay.Drawer(open, overlay.DrawerOptions{Title: func() string { return "Filters" }, Side: overlay.DrawerRight, Size: 320}, func() {
		ui.Text("Guests are placed by rank.")
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Drawer(open *ui.Signal[bool], opts DrawerOptions, content func())

type DrawerOptions struct {
	// Title follows.
	Title func() string
	Side  DrawerSide
	// Size is the width or height (360 or 280 when zero), kept within 160 DIPs and 90% of the window.
	Size float32
	// NonModal leaves the window usable and the focus free.
	NonModal bool
	// Actions builds the footer, aligned to the end.
	Actions func()
	// OnClose runs as the user closes the drawer; setting open again keeps it.
	OnClose func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Title` | `func() string` | 必填 | 标题与无障碍名称；为空时 panic。 |
| `Side` | `DrawerSide` | `DrawerRight` | `DrawerRight`、`DrawerLeft`、`DrawerTop`、`DrawerBottom`；越界时 panic。 |
| `Size` | `float32` | 左右 360，上下 280 | 宽度或高度；限制在 160 DIP 与窗口的 90% 之间；负数 panic。 |
| `NonModal` | `bool` | `false` | 非模态：不加遮罩、不限制焦点，窗口其余部分仍可操作。 |
| `Actions` | `func()` | `nil` | 页脚操作区。 |

## 状态

- 打开时从所在边滑入并淡入 160 ms；减少动画时直接出现。
- 面板贴边，只在朝内一侧画 1 DIP 分隔线。
- 内容超出时在内容区滚动。

## 事件

交互动作由选项中的回调处理：`OnClose`。

## 键盘操作

| 按键 | 行为 |
| --- | --- |
| Tab / Shift+Tab | 模态：在抽屉内循环。非模态：按窗口焦点顺序，抽屉内容排在窗口内容之后。 |
| Escape | 关闭（先交给正在编辑的控件和更上层浮层）。 |

## 限制

- Escape 只关闭最上层的 MujicaUI 浮层（窗口内按打开顺序记录）。MyGo 自带的 `ui.Popover`、`ui.Select` 弹层不在这份记录中；它们打开在非模态 MujicaUI 浮层之上时，Escape 可能先关闭下面的 MujicaUI 浮层。
- 非模态抽屉打开时不移动焦点，其内容排在窗口焦点顺序末尾。
