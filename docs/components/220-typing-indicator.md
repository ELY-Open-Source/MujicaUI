# 220 TypingIndicator 正在输入

## 用途

对方正在输入的提示：三个依次明暗变化的圆点；减少动画时改为静态文字“某某 正在输入…”。

## 最小示例

```go
view := func() {
	chat.TypingIndicator("Herald")
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func TypingIndicator[N ui.StringValue](name N) ui.Element
```

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

动画 / 静态文字；状态角色，辅助技术读到“某某 正在输入…”。

## 事件

无。

## 键盘操作

不获取焦点。

## 限制

- 动画只在显示时请求下一帧，移出界面后停止重绘。
