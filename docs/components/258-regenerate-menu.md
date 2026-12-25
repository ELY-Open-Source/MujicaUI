# 258 RegenerateMenu · 重新生成菜单

## 用途

重新生成回复：同模型重试、换模型重试，以及更长、更短等改写变体。

## 最小示例

```go
view := func() {
	chat.RegenerateMenu(func(c chat.RegenerateChoice) { log.Println("retry", c.Kind, c.Model, c.Variant) },
		chat.RegenerateMenuOptions{Models: []string{"Opus", "Sonnet"}, Current: "Opus"})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func RegenerateMenu(onChoose func(choice RegenerateChoice), opts RegenerateMenuOptions) ui.Element

type RegenerateMenuOptions struct {
	// Models lists models to retry with; Current is left out.
	Models  []string
	Current string
	// Variants replaces the built-in Longer, Shorter, Simpler and More detailed.
	Variants []string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Models` | `[]string` | nil | 可换用的模型；为空或只有当前模型时子菜单禁用。 |
| `Current` | `string` | "" | 当前模型，不出现在子菜单中。 |
| `Variants` | `[]string` | nil（内置） | 替换内置的更长、更短、更简单、更详细。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

触发按钮（刷新图标）、菜单打开、子菜单、分组标题、禁用项。

## 事件

`Chosen` 与 `Choice`：`Kind` 为 `RegenerateAgain`、`RegenerateModel`（`Model`）或 `RegenerateVariant`（`Variant`）。

## 键盘操作

- Enter、Space 或 ↓ 打开菜单；↑/↓ 移动；→ 打开子菜单，← 返回；Enter 选择；Escape 关闭。

## 限制

- 菜单在窗口内绘制（DropdownMenu），不使用系统菜单。
