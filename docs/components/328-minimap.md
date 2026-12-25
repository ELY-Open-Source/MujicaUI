# 328 Minimap · 代码缩略图

## 用途

以细条绘制代码缩略图，框出编辑器可见区域；点击或拖动跳转，键盘可移动。

## 最小示例

```go
lines := []string{"package court", "", "func Seal() {}", "func Herald() {}"}
at := ui.NewSignal(code.MinimapView{Top: 0, Visible: 2})
view := func() {
	code.Minimap(lines, at, code.MinimapOptions{Language: "go"}).OnChange(func() {
		fmt.Println("scroll editor to", at.Peek().Top)
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Minimap[V ui.ListValue[string]](lines V, view *ui.Signal[MinimapView], opts MinimapOptions) ui.Element

type MinimapOptions struct {
	// Language colors the strokes as CodeViewer does.
	Language string
	// Width is the map's width in DIPs; zero is 96.
	Width float32
}
```

`MinimapView{Top, Visible}` 是编辑器当前首行与可见行数，由调用方与编辑器同步（可用 `CodeViewerState.Visible` 与 `ScrollTo`）。每行 2 DIP、每字符 1 DIP；文件比缩略图高时缩略图随视图滚动，只绘制可见的行。

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Language` | `string` | "" | 着色语言，同 CodeViewer。 |
| `Width` | `float32` | 96 | 宽度（DIP）；负数 panic。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

可见区为 Selection 半透明填充加 AccentText 边框；聚焦时外侧焦点环；禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

- Tab 聚焦；↑/↓ 移动一行，PageUp/PageDown 移动一屏，Home/End 到开头与结尾。

## 限制

- 缩略图按行独立着色，不跟踪跨行的块注释。
