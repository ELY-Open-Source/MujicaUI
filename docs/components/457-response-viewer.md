# 457 ResponseViewer · 响应查看器

## 用途

显示状态码、耗时、大小、JSON 或文本正文与响应头。

## 最小示例

```go
response := &devtools.ApiResponse{Status: 200, Duration: 182 * time.Millisecond, Size: 32, Body: `{"ready":true}`, Headers: []devtools.KeyValue{{Key: "Content-Type", Value: "application/json"}}}
view := func() {
	core.Use(nil, func() {
		devtools.ResponseViewer(func() *devtools.ApiResponse { return response }, devtools.ResponseViewerOptions{OnRetry: func() { fmt.Println("retry") }})
	})
}
ui.Render(view, 720, 480, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ResponseViewer(resp func() *ApiResponse, opts ResponseViewerOptions) ui.Element

type ResponseViewerOptions struct {
	// Status replaces the response while loading or failed.
	Status func() data.DataStatus
	Error  func() string
	// Height of the body; zero means 320.
	Height float32
	// OnRetry runs on a click on a failed load's retry.
	OnRetry func()
}
```

resp 为 nil 时显示等待；Status、Error 控制请求状态；Height 默认 320 DIP；HTTP 状态码须在 100 到 599；Size 为非负字节数。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

等待请求、加载、失败、JSON 正文、文本正文、空正文、空响应头、父级禁用。

## 事件

交互动作由选项中的回调处理：`OnRetry`。

## 键盘操作

Tab 到标签页；左右切换正文与响应头；JSON 树沿用查看器键盘操作。

## 限制

响应来自调用方；正文为有效 JSON 时使用树视图；其余正文使用文本。
