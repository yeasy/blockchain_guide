## 链码示例一：信息公证

[examples/example01/main.go](https://github.com/yeasy/blockchain_guide/blob/master/11_app_dev/examples/example01/main.go) 使用 Go Contract API 实现一个最小的键值账本：

* `InitLedger`：初始化 `hello_world` 的值；
* `Write`：创建或更新指定 key 的 value；
* `Read`：读取指定 key 的 value。

入口函数用 `contractapi.NewChaincode` 创建链码实例，再调用 `Start` 连接 Peer 并等待交易请求。任一步出错，`log.Fatalf` 都会把错误写入标准错误输出，并以状态码 `1` 退出。

```go
func main() {
	chaincode, err := contractapi.NewChaincode(&SmartContract{})
	if err != nil {
		log.Fatalf("create chaincode: %v", err)
	}
	if err := chaincode.Start(); err != nil {
		log.Fatalf("start chaincode: %v", err)
	}
}
```

`Write` 会覆盖已有的值。用于公证时，应先检查 key 是否存在，并拒绝重复写入。

在 Fabric v2.4 及以上版本中，客户端应用应使用 Gateway API：读取状态时以 evaluate 方式调用 `Read`，修改状态时以 submit 方式调用 `Write`。
