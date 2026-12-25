# 233 ParameterPanel 参数面板

## 用途

温度、Top-p、最大长度等参数；范围与默认值；重置。

## 最小示例

```go
temperature := ui.NewSignal(1.0)
params := []chat.ModelParam{{Label: "Temperature", Value: temperature, Min: 0, Max: 2, Step: 0.1, Default: 1}}
view := func() {
	chat.ParameterPanel(params)
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ParameterPanel(params []ModelParam) ui.Element
```

`params` 每项 `Label`、`Value` 必填；`Min < Max`、`Step > 0`；`Default` 与当前值须为有限范围内数值，且位于 Min 起算的 Step 网格；范围与默认值显示在滑轨下。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停、键盘焦点与祖先禁用；业务状态由调用方提供。

## 事件

无。

## 键盘操作

Tab 到滑块与重置；方向键按 Step 调整，Home/End 到范围端点；Enter/Space 重置。

## 限制

参数校验失败 panic，数字步进复用 Slider 与 NumberInput 的步长网格。
