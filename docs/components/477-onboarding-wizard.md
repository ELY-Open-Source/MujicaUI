# 477 OnboardingWizard

引导向导。

## 用途

多步引导：进度条、步骤内容、上一步、下一步、跳过与完成。

## 最小示例

```go
step := ui.NewSignal(0)
steps := []account.WizardStep{{ID: "welcome", Title: "Welcome"}, {ID: "theme", Title: "Pick a theme"}, {ID: "done", Title: "Done"}}
render(func() {
	account.OnboardingWizard(step, steps, account.OnboardingWizardOptions{OnFinish: func() { fmt.Println("onboarded") }})
})
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func OnboardingWizard(step *ui.Signal[int], steps []WizardStep, opts OnboardingWizardOptions) ui.Element

type OnboardingWizardOptions struct {
	// NoSkip hides the Skip action.
	NoSkip bool
	// OnFinish runs on Finish at the last step.
	OnFinish func()
	// OnSkip runs as the user skips the rest.
	OnSkip func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `NoSkip` | `bool` | false | 不显示跳过。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

各步骤、未就绪（下一步禁用）、最后一步（完成）。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnFinish`、`OnSkip`。

## 键盘操作

下一步按钮自动聚焦；Tab 在按钮与内容间移动。

## 限制

- 无。
