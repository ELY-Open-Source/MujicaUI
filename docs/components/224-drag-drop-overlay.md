# 224 DragDropOverlay 拖放遮罩

## 用途

拖入文件时的全区域遮罩与提示；类型检查回调。

## 最小示例

```go
view := func() {
	images := func(path string) bool { return strings.HasSuffix(path, ".png") }
	attach := func(accepted, _ []string) {
		for _, path := range accepted {
			fmt.Println("attach", path)
		}
	}
	chat.DragDropOverlay(attach, chat.DragDropOverlayOptions{Accept: images}, func() {
		ui.Text("Drag images into the chat")
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func DragDropOverlay(onDrop func(accepted, rejected []string), opts DragDropOverlayOptions, content func()) ui.Element

type DragDropOverlayOptions struct {
	// Hint replaces the built-in "Drop files to attach".
	Hint string
	// Accept checks each dropped path; nil accepts all.
	Accept func(path string) bool
}
```

`content` 必填；`Hint` 默认“松开以添加文件”；`Accept` 接收路径并返回类型检查结果，nil 接受全部。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停、键盘焦点与祖先禁用；业务状态由调用方提供。

## 事件

无。

## 键盘操作

内容中的操作按其自身键盘规则访问；文件拖入由操作系统驱动。

## 限制

读取文件与上传由调用方完成。MyGo ui/headless.go:93–163 的 Tester 通过平台事件驱动，公开接口未提供外部文件拖放注入；类型检查与遮罩分别测试。
