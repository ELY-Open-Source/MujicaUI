# 444 IncidentCard · 事件卡片

## 用途

展示事件标题、状态、影响与按时间排列的更新。

## 最小示例

```go
incident := devtools.Incident{Title: "API latency", Status: devtools.IncidentMonitoring, Impact: devtools.ImpactMinor, Updates: []devtools.IncidentUpdate{{ID: "1", Status: devtools.IncidentIdentified, Text: "Slow query located"}, {ID: "2", Status: devtools.IncidentMonitoring, Text: "Recovery observed"}}}
view := func() {
	devtools.IncidentCard(func() devtools.Incident { return incident })
}
ui.Render(func() { core.Use(nil, view) }, 720, 480, 1)
```

## 参数

Incident.Title 必填；Status、Impact 使用枚举；Started 与 Updates 的时间由调用方提供。

## 状态

调查中、已定位、观察中、已解决；四级影响。

## 事件

展示组件，调用方更新 Incident。

## 键盘操作

展示内容随调用方更新。

## 限制

时间线按输入顺序展示；调用方排序。
