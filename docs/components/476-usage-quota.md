# 476 UsageQuota

用量配额。

## 用途

每项资源的用量与上限进度条；接近与超出上限以图标与文字提示；显示重置时间。

## 最小示例

```go
items := []account.QuotaItem{{ID: "api", Label: "API calls", Used: 4200, Limit: 10000}, {ID: "disk", Label: "Storage", Used: 9, Limit: 10, Unit: "GB"}}
var reset time.Time
render(func() {
	if reset.IsZero() {
		reset = ui.Current().Now().Add(72 * time.Hour)
	}
	account.UsageQuota(items, account.UsageQuotaOptions{ResetAt: func() time.Time { return reset }})
})
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func UsageQuota[V ui.ListValue[QuotaItem]](items V, opts UsageQuotaOptions) ui.Element

type UsageQuotaOptions struct {
	// ResetAt follows: the reset timestamp; zero hides it.
	ResetAt func() time.Time
	// Warn sets the warning threshold; zero means 0.8.
	Warn float64
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `ResetAt` | `func() time.Time` | 零值 | 重置时间；一天内显示小时，否则显示日期。 |
| `Warn` | `float64` | 0.8 | 达到该比例即提示接近上限。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

正常、接近上限、已达上限。

## 事件

无。

## 键盘操作

不获取焦点；每项以计量角色读出。

## 限制

- 无。
