# 499 QRCode 二维码

## 用途

在本地用 Go 编码文字为二维码（字节模式，版本 1–40，纠错 L/M/Q/H），不访问网络。

## 最小示例

```go
level := func() input.QRLevel { return input.QRQuartile }
view := func() {
	input.QRCode("https://example.com/mujica", input.QRCodeOptions{Level: level})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func QRCode[T ui.StringValue](text T, opts QRCodeOptions) ui.Element

type QRCodeOptions struct {
	// Level follows; nil is QRMedium.
	Level func() QRLevel
	// Size follows: the side in DIPs with the quiet zone; nil or zero is 160.
	Size func() float32
	// Label names the code for assistive technology; empty uses "QR code".
	Label string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Level` | `func() QRLevel` | `QRMedium` | `QRLow`、`QRMedium`、`QRQuartile`、`QRHigh`；未知值 panic。 |
| `Size` | `func() float32` | 160 | 含静区的边长；负数或非有限 panic。 |
| `Label` | `string` | “QR code” | 无障碍名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

始终深色模块印在浅色底上，深色主题也一样，以便扫码；模块对齐设备像素。文字过长时显示错误。

## 事件

无。另有 `EncodeQR(data, level) (QRMatrix, error)` 供调用方导出。

## 键盘操作

不可聚焦。

## 限制

只用字节模式；只在文字或纠错级别变化时重新编码。
