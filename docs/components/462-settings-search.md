# 462 SettingsSearch

设置搜索。

## 用途

按标签、说明与关键词搜索设置项，高亮匹配片段；选中后切到对应分区并把该设置行滚入视野、聚焦其控件。

## 最小示例

```go
query, page := ui.NewSignal(""), ui.NewSignal("general")
entries := []account.SettingEntry{{ID: "sound", Page: "general", Label: "Sound", Keywords: []string{"audio"}}}
render(func() {
	account.SettingsSearch(query, entries, account.SettingsSearchOptions{OnChoose: func(e account.SettingEntry) {
		page.Set(e.Page)
	}})
	fmt.Println("page", page.Peek())
})
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func SettingsSearch[V ui.ListValue[SettingEntry]](query *ui.Signal[string], entries V, opts SettingsSearchOptions) ui.Element

type SettingsSearchOptions struct {
	// Limit caps the results shown; zero means 8.
	Limit int
	// OnChoose runs with the chosen entry, whose row is then revealed.
	OnChoose func(e SettingEntry)
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Limit` | `int` | 8 | 最多显示条数。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

无输入、有结果（当前项底色）、无结果。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnChoose`。

## 键盘操作

在搜索框中 ↑/↓ 移动当前项，Enter 跳转；也可点击结果。

## 限制

大集合使用虚拟列表，构建当前可见行；搜索与分组在数据或查询变化时更新。

- 匹配不区分大小写，按子串查找。
