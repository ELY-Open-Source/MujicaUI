# 452 DashboardFilterBar · 仪表盘过滤栏

## 用途

编辑时间范围、环境和标签，并支持清除。

## 最小示例

```go
opts := devtools.DashboardFilterBarOptions{Envs: []string{"production", "staging"}, Tags: []string{"api", "db"}}
view := func() {
	filters := ui.NewSignalFunc(devtools.DashboardFilters{}, nil)
	devtools.DashboardFilterBar(filters, opts).OnChange(func() { fmt.Println("filters changed") })
}
ui.Render(func() { core.Use(nil, view) }, 720, 480, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func DashboardFilterBar(f *ui.Signal[DashboardFilters], opts DashboardFilterBarOptions) ui.Element

type DashboardFilterBarOptions struct {
	// Ranges defaults to 15m, 1h, 24h and 7d.
	Ranges []time.Duration
	// Envs and Tags are the offered environments and tags.
	Envs, Tags []string
}
```

Ranges 默认 15 分钟、1 小时、1 天、7 天；Env 与 Tags 来自选项；Range 为 0 使用调用方默认；Disabled 禁用。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认过滤、已选择、已清除、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Tab 遍历控件；方向键选择；Space 切换标签；Escape 关闭弹层。

## 限制

过滤请求由调用方执行；选中值须存在于提供的选项中。
