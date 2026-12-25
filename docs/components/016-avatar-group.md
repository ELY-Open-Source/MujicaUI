# 016 AvatarGroup 头像组

## 用途

把多个头像重叠排列。超过最大数量时显示“+N”按钮，点开后在弹层中列出完整名单。

## 最小示例

```go
people := []display.AvatarItem{
	{ID: "sakiko", Name: "Sakiko Togawa"}, {ID: "uika", Name: "Uika Misumi"}, {ID: "mutsumi", Name: "Mutsumi Wakaba"},
	{ID: "umiri", Name: "Umiri Yahata"}, {ID: "nyamu", Name: "Nyamu Yutenji"},
}
view := func() {
	core.Use(nil, func() {
		display.AvatarGroup(people, display.AvatarGroupOptions{Max: 3})
	})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func AvatarGroup[V ui.ListValue[AvatarItem]](items V, opts AvatarGroupOptions) ui.Element

type AvatarGroupOptions struct {
	// Max avatars show before the "+N" button; zero means 4. It is read once.
	Max int
	// Size is each avatar's diameter; zero means 32. It is read once.
	Size float32
	// OnToggle hears the full list open and close.
	OnToggle func(open bool)
}
```

`AvatarItem`：`Name string`、`Image *ui.Bitmap`。

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Max` | `int` | `0`（即 4） | 最多直接显示的头像数。负数 panic。 |
| `Size` | `float32` | `0`（即 32） | 每个头像的直径。负数 panic。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- 默认：头像之间重叠四分之一直径，用 2 DIP 窗口背景色描边分隔。
- “+N”按钮：基于 `ui.CollapsibleBase` 的 Trigger，辅助技术读作展开/收起按钮，并报告是否已展开。命中区域至少 28×28 DIP（`Size` 很小时也如此）。悬停、按下改变背景；聚焦时显示 2 DIP 焦点环。
- 展开：按钮下方弹出 6 DIP 圆角面板，列出全部头像与姓名，超过 240 DIP 时滚动；遵循减少动画设置。

## 事件

交互动作由选项中的回调处理：`OnToggle`。

## 键盘操作

| 按键 | 作用 |
| --- | --- |
| Tab | 聚焦“+N”按钮（读作“显示全部 N 人”） |
| Enter / Space | 展开或收起完整名单 |
| Escape | 关闭名单 |

## 限制

- 分隔描边使用窗口 `Background` 颜色，放在 `Surface` 卡片上时描边颜色会与卡片背景不同。
- 名单中的条目只用于展示，不可选择。
