# 456 ApiRequestBuilder · API 请求构建器

## 用途

编辑方法、URL、参数、请求头和正文，报告发送请求。

## 最小示例

```go
view := func() {
	request := ui.NewSignalFunc(devtools.ApiRequest{Method: "POST", URL: "https://example.com/api", Headers: []devtools.KeyValue{{ID: "accept", Key: "Accept", Value: "application/json", Enabled: true}}}, nil)
	devtools.ApiRequestBuilder(request, devtools.ApiRequestBuilderOptions{
		OnSend: func() { fmt.Println("send", request.Peek().Method) },
	}).OnChange(func() { fmt.Println("request changed") })
}
ui.Render(func() { core.Use(nil, view) }, 720, 480, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ApiRequestBuilder(req *ui.Signal[ApiRequest], opts ApiRequestBuilderOptions) ui.Element

type ApiRequestBuilderOptions struct {
	// Sending follows: it shows the request in flight and blocks another send.
	Sending func() bool
	// OnSend asks the caller to send the request.
	OnSend func()
}
```

Sending 防止重复发送；Disabled 禁用；Method 默认为 GET；URL 须为 HTTP 或 HTTPS；启用且键非空的参数进入预览。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

空地址、有效地址、无效地址、发送中、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnSend`。

## 键盘操作

Tab 遍历控件；URL 框 Enter 发送；左右切换标签页。

## 限制

网络请求由调用方执行；支持 GET、POST、PUT、PATCH、DELETE、HEAD、OPTIONS。
