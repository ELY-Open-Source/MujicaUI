# 252 ThinkingIndicator · 思考指示

## 用途

显示助手正在思考：三个菱形依次起伏，旁边是阶段文字；减少动画时静止并加省略号。

## 最小示例

```go
view := func() {
	chat.ThinkingIndicator(chat.ThinkingIndicatorOptions{Phase: func() string { return "Searching the archives" }})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ThinkingIndicator(opts ThinkingIndicatorOptions) ui.Element

type ThinkingIndicatorOptions struct {
	// Phase is the caller's stage text; nil or empty uses "Thinking".
	Phase func() string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Phase` | `func() string` | 内置“正在思考” | 阶段文字，如“正在检索资料”。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

动画（1.2 秒一周）、减少动画（静止菱形 + “…”）。

## 事件

无。

## 键盘操作

不获取焦点；角色为 Status，辅助技术读出阶段文字。

## 限制

- 动画只在绘制时请求下一帧；组件隐藏后不再重绘。
