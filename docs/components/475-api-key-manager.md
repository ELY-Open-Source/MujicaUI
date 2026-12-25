# 475 ApiKeyManager

API 密钥管理。

## 用途

密钥列表只显示前缀与掩码；创建后明文只显示一次并可复制，关闭即从内存清除；撤销需确认。

## 最小示例

```go
var state account.ApiKeyManagerState
keys := []account.APIKey{{ID: "k1", Name: "Deploy bot", Prefix: "mk_live_9f2c"}}
render(func() {
	account.ApiKeyManager(&state, keys, func(name string) {
		fmt.Println("create", name)
		state.Reveal("secret from your key service")
	}, func(id string) { fmt.Println("revoke", id) })
})
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ApiKeyManager[V ui.ListValue[APIKey]](st *ApiKeyManagerState, keys V, onCreate func(name string), onRevoke func(id string)) ui.Element
```

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

列表、空列表、输入名称、创建中、显示明文、失败、撤销确认、禁用。

## 事件

无。

## 键盘操作

Tab 到创建与撤销按钮；对话框中 Enter 创建；复制按钮写入剪贴板并播报“已复制”。

## 限制

大集合使用虚拟列表，仅构建当前可见行。

- 验证码与密钥通过调用方状态接入；组件事件与日志仅包含完成或失败标记。
- 明文作为可选择文字显示一次，屏幕阅读器可读出文字本身。
- 创建进行中等待调用方结果；禁用关闭全部弹层并清除已显示明文。
- 待处理请求跨禁用保留；失败后恢复名称与错误，支持重试。
