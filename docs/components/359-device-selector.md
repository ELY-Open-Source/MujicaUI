# 359 DeviceSelector 设备选择

## 用途

选择麦克风、摄像头、扬声器，设备列表由调用方提供。

## 最小示例

```go
devices := media.MediaDevices{
	Microphones: []media.MediaDevice{{ID: "mic-1", Name: "Built-in Microphone"}},
	Speakers:    []media.MediaDevice{{ID: "out-1", Name: "Headphones"}},
}
sel := ui.NewSignal(media.DeviceSelection{Microphone: "mic-1"})
view := func() {
	media.DeviceSelector(sel, func() media.MediaDevices { return devices })
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func DeviceSelector(sel *ui.Signal[DeviceSelection], devices func() MediaDevices) ui.Element
```

`MediaDevices` 的某类列表为 nil 时不显示该类；为空切片时显示禁用的“未找到设备”。设备 ID 重复，或已选 ID 不在列表中时 panic。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

每类一行：图标、名称和 Select。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

| 按键 | 作用 |
| --- | --- |
| Tab | 在各选择框间移动 |
| Enter / Space | 打开列表 |
| ↑ / ↓ | 移动 |
| 输入字母 | 跳到匹配的设备 |

## 限制

- 组件不枚举设备，也不监听设备插拔；调用方更新列表即可。
