# 031 Switch · 开关

## 用途

表示立即生效的开/关设置，如“自动备份”。组件只翻转值，不调用业务接口；调用方在 `.OnChange` 里执行操作，可用 `Loading` 表示“正在应用”。

## 最小示例

```go
wifi := ui.NewSignal(true)
view := func() {
	input.Switch(wifi, "Wi-Fi", input.SwitchOptions{}).OnChange(func() {
		log.Println("Wi-Fi:", wifi.Peek())
	})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Switch[L ui.StringValue](on *ui.Signal[bool], label L, opts SwitchOptions) ui.Element

type SwitchOptions struct {
	// Loading follows and shows a pending result: the switch keeps its place and takes no input.
	Loading func() bool
	// Description is read out after the label.
	Description string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Loading` | `func() bool` | false | 调用方正在应用结果：滑块内显示旋转标记，保留尺寸与标签，暂不接受输入。 |
| `Description` | `string` | "" | 辅助说明，屏幕阅读器在标签后读出。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

关（象牙底、褐色方块滑块）、开（酒红轨道、象牙滑块，并在左侧显示竖线标记，不只依赖颜色）、悬停（边框与底色加深）、聚焦（轨道外 2 DIP 焦点环）、禁用、加载。切换动画 120 ms，减少动画模式下直接切换。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

若业务失败，调用方自行把值改回并提示错误。

## 键盘操作

- Tab / Shift+Tab：聚焦或离开。
- Space：切换。

## 限制

- 基于 `ui.SwitchBase`，无障碍角色为 Switch，开关状态由 MyGo 报告。
- 组件不保存“请求中”状态；`Loading` 由调用方根据自己的异步任务设置。
