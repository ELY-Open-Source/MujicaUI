# 212 LinkPreviewCard 链接预览卡片

## 用途

显示链接的站点、标题、描述与缩略图；元数据由调用方获取。整张卡片是一个按钮，悬停显示完整地址。

## 最小示例

```go
view := func() {
	p := chat.LinkPreview{URL: "https://example.com", Title: "The Palace", Site: "example.com"}
	chat.LinkPreviewCard(p, func() { fmt.Println("open", p.URL) })
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func LinkPreviewCard(p LinkPreview, onOpen func()) ui.Element
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `URL` | `string` | 必填 | 链接地址，作为悬停提示。 |
| `Title` | `string` | 必填 | 标题，最多两行，AccentText 色。 |
| `Description` | `string` | "" | 描述，最多两行。 |
| `Site` | `string` | URL | 站点名；为空时显示 URL。 |
| `Thumbnail` | `ui.ImageSource` | nil | 缩略图，64×64 裁切显示。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

悬停时底色加深；聚焦时显示焦点环。

## 事件

无。

## 键盘操作

Tab 聚焦，Enter 或 Space 触发。

## 限制

- 组件不联网：标题、描述与缩略图都由调用方提供。
