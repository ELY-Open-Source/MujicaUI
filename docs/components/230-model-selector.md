# 230 ModelSelector 模型选择器

## 用途

模型列表；能力标签与上下文长度；不可用项说明。

## 最小示例

```go
model := ui.NewSignal("herald")
models := []chat.ModelOption{{ID: "herald", Name: "Herald 2", Capabilities: []string{"Vision"}, ContextTokens: 200000}}
view := func() {
	chat.ModelSelector(model, models, chat.ModelSelectorOptions{}).OnChange(func() {
		fmt.Println("model", model.Peek())
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ModelSelector[V ui.ListValue[ModelOption]](value *ui.Signal[string], models V, opts ModelSelectorOptions) ui.Element

type ModelSelectorOptions struct {
	// Label names the selector; empty uses the built-in "Model".
	Label string
}
```

`value` 为模型 ID 指针；`models` 每项 `ID`、`Name` 必填，`Capabilities` 为能力标签，`ContextTokens=0` 隐藏容量；`Unavailable` 提供不可用原因。`Label` 默认“模型”，`Disabled=false`。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停、键盘焦点与祖先禁用；业务状态由调用方提供。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Tab 到选择器；Up/Down、Home/End 选择，Enter/Space 确认，Escape 关闭。

## 限制

模型服务与可用性由调用方提供。
