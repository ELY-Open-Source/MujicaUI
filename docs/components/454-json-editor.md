# 454 JsonEditor · JSON 编辑器

## 用途

编辑 JSON、格式化并显示解析错误行列与上下文。

## 最小示例

```go
view := func() {
	text := ui.NewSignal(`{"port":8080,"ready":true}`)
	devtools.JsonEditor(text, devtools.JsonEditorOptions{OnCheck: func(valid bool, line, column int) {
		fmt.Println("valid", valid)
	}})
}
ui.Render(func() { core.Use(nil, view) }, 720, 480, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func JsonEditor(text *ui.Signal[string], opts JsonEditorOptions) ui.Element

type JsonEditorOptions struct {
	// Label names the editor; empty uses "JSON".
	Label string
	// MinHeight and MaxHeight default to 160 and 400 DIPs.
	MinHeight, MaxHeight float32
	// OnCheck hears each parse: whether the text is one JSON value, else where it fails.
	OnCheck func(valid bool, line, column int)
}
```

Label 默认 JSON；MinHeight 默认 160，MaxHeight 默认 400 DIP；Disabled 禁用；text 必填。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

有效 JSON、解析失败、错误行列定位、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnCheck`。

## 键盘操作

Tab 到格式化和文本框；标准文本编辑与剪贴板快捷键。

## 限制

编辑单个 JSON 值；格式化使用两个空格缩进。
