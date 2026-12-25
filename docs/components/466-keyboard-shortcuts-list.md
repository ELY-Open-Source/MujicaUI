# 466 KeyboardShortcutsList

快捷键列表。

## 用途

分组显示快捷键表，可按动作名或按键搜索。

## 最小示例

```go
query := ui.NewSignal("")
groups := []account.ShortcutGroup{{ID: "general", Title: "General", Bindings: []account.ShortcutBinding{
	{ID: "palette", Action: "Command palette", Shortcut: account.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyP}},
}}}
render(func() { account.KeyboardShortcutsList(query, groups, account.KeyboardShortcutsListOptions{}) })
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func KeyboardShortcutsList[V ui.ListValue[ShortcutGroup]](query *ui.Signal[string], groups V, opts KeyboardShortcutsListOptions) ui.Element

type KeyboardShortcutsListOptions struct {
	// Label names the search field; empty uses the built-in one.
	Label string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Label` | `string` | 内置“Search shortcuts” | 搜索框名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

全部、筛选、无结果。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Tab 进入搜索框；每行读出动作与按键。

## 限制

大集合使用虚拟列表，构建当前可见行；搜索与分组在数据或查询变化时更新。

- 按键按平台显示，macOS 使用符号。
