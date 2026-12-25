# 474 SessionList

登录会话。

## 用途

列出已登录设备、位置与最近活跃时间；可注销单个会话或经确认注销其他全部会话。

## 最小示例

```go
sessions := []account.Session{{ID: "s1", Device: "MacBook Pro", Current: true}, {ID: "s2", Device: "iPhone", Location: "Osaka"}}
render(func() {
	account.SessionList(sessions, func(id string) { fmt.Println("sign out", id) }, func() { fmt.Println("sign out others") })
})
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func SessionList[V ui.ListValue[Session]](sessions V, onRevoke func(id string), onRevokeOthers func()) ui.Element
```

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

本设备标记、最近活跃未知、确认对话框、禁用。

## 事件

无。

## 键盘操作

Tab 到各注销按钮；确认框默认聚焦取消。

## 限制

大集合使用虚拟列表，仅构建当前可见行。

- 注销由调用方执行。
