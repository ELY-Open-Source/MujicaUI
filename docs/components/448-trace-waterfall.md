# 448 TraceWaterfall · 调用链瀑布图

## 用途

按跨度父子层级与耗时展示调用链，并读取跨度详情。

## 最小示例

```go
spans := []devtools.WaterfallSpan{{ID: "root", Name: "GET /api", Service: "gateway", Duration: 200 * time.Millisecond}, {ID: "db", Parent: "root", Name: "Query", Service: "database", Start: 20 * time.Millisecond, Duration: 80 * time.Millisecond}}
view := func() {
	core.Use(nil, func() {
		devtools.TraceWaterfall(spans, devtools.TraceWaterfallOptions{}).OnChange(func() { fmt.Println("span selected") })
	})
}
ui.Render(view, 720, 480, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func TraceWaterfall[V ui.ListValue[WaterfallSpan]](spans V, opts TraceWaterfallOptions) ui.Element

type TraceWaterfallOptions struct {
	// Height of the span list; zero means 320.
	Height float32
}
```

Height 默认 320 DIP；WaterfallSpan.ID 唯一，Name 必填；Parent 关联父跨度；Start、Duration 为非负时间；Error 标记失败。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

空数据、跨度选择、失败跨度、父级禁用。

## 事件

无。

## 键盘操作

Tab 聚焦跨度；上下方向键移动；Enter 读取详情。

## 限制

更新调用链提交新切片；跨度父子关系须构成树。
