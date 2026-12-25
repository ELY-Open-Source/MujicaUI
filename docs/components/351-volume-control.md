# 351 VolumeControl 音量控制

## 用途

音量滑块与静音按钮。

## 最小示例

```go
volume, muted := ui.NewSignal(0.8), ui.NewSignal(false)
view := func() {
	media.VolumeControl(volume, muted)
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func VolumeControl(volume *ui.Signal[float64], muted *ui.Signal[bool]) ui.Element
```

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

静音或音量为 0 时显示静音图标；静音按钮开启时有选中底色和下划线。静音时调高音量会自动取消静音。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

| 按键 | 作用 |
| --- | --- |
| ← / → | 音量 ±5% |
| Home / End | 0% / 100% |
| M | 组件内切换静音 |

## 限制

- 组件不调节系统音量，只改调用方的值。
