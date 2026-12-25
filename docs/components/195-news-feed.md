# 195 NewsFeed

## 用途

新闻流。

## 最小示例

```go
read := ui.NewSignalFunc(map[string]bool{}, nil)
rows := []finance.NewsItem{{ID: "a", Title: "Apple unveils new chips", Source: "Wire", Time: time.Date(2026, 10, 5, 14, 30, 0, 0, time.UTC), Symbols: []string{"AAPL"}}}
view := func() {
	core.Use(nil, func() {
		finance.NewsFeed(read, rows, finance.NewsFeedOptions{
			OnOpen:   func(id string) { fmt.Println(id) },
			OnSymbol: func(code string) { fmt.Println(code) },
		})
	})
}
ui.Render(view, 960, 440, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func NewsFeed[V ui.ListValue[NewsItem]](read *ui.Signal[map[string]bool], items V, opts NewsFeedOptions) ui.Element

type NewsFeedOptions struct {
	// Today decides the time stamps; zero uses the window clock.
	Today core.Date
	// Version follows and must change when items change in place.
	Version func() int
	Status  func() data.DataStatus
	Error   func() string
	// OnOpen runs with the ID of the item opened.
	OnOpen func(id string)
	// OnSymbol runs with the related code clicked.
	OnSymbol func(code string)
	OnRetry  func()
}
```

`Version` 在调用方原地修改新闻或已读映射时递增；`ReadChanged` 报告已读状态变化。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、聚焦、禁用；异步结果支持加载、失败和空。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnOpen`、`OnSymbol`、`OnRetry`。

## 键盘操作

Tab 聚焦列表或相关代码；上下选择；Enter 打开并标记已读。

## 限制

虚拟化构建可见行；读取状态以稳定 ID 保存；链接打开由调用方负责。
