# 275 ArtifactVersionSwitcher 产物版本切换

## 用途

在产物的多个版本之间切换，并提供与上一版本比较差异的入口。

## 最小示例

```go
current := ui.NewSignal(1)
versions := []agent.ArtifactVersion{{Label: "v1", Note: "First draft"}, {Label: "v2", Note: "Added music"}}
view := func() {
	agent.ArtifactVersionSwitcher(current, versions, agent.ArtifactVersionSwitcherOptions{
		OnCompare: func() { fmt.Println("diff v1 and v2") },
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ArtifactVersionSwitcher[V ui.ListValue[ArtifactVersion]](current *ui.Signal[int], versions V, opts ArtifactVersionSwitcherOptions) ui.Element

type ArtifactVersionSwitcherOptions struct {
	// OnCompare asks to diff current against the previous version.
	OnCompare func()
}
```

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- 显示版本名、“N / 总数”和说明；第一个版本时“较早版本”禁用，最后一个时“较新版本”禁用。
- 非第一个版本显示“与上一版本比较”。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnCompare`。

- `Compare`：请求比较当前版本与上一版本。

## 键盘操作

- 焦点在组件内时 ← → 切换版本；Tab 到各按钮，Enter / Space 触发。

## 限制

- 差异视图由调用方打开，可用 FileChangeCard 或 MultiFileDiffReview 呈现。
