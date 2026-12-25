# 482 CopyButton 复制按钮

## 用途

把文字放到剪贴板，按钮随即显示“已复制”与对勾两秒，并向屏幕阅读器播报。

## 最小示例

```go
view := func() {
	input.CopyButton("https://example.com/invite/42", input.CopyButtonOptions{Label: "Copy link"})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func CopyButton[V ui.StringValue](text V, opts CopyButtonOptions) ui.Element

type CopyButtonOptions struct {
	// Label shows beside the icon; empty makes a square icon button.
	Label string
	// OnCopy runs after the text went to the clipboard.
	OnCopy func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Label` | `string` | `""` | 可见文字；为空时是方形图标按钮。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停、按下、焦点；复制后两秒显示“已复制”，宽度按两段文字中较长者预留，不跳动。

## 事件

交互动作由选项中的回调处理：`OnCopy`。

## 键盘操作

Tab 聚焦；Enter 或 Space 复制。

## 限制

剪贴板写入由 MyGo 完成，无法得知系统是否拒绝写入。
