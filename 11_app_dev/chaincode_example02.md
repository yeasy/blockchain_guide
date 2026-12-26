## 链码示例二：交易资产

[examples/example02/main.go](https://github.com/yeasy/blockchain_guide/blob/master/11_app_dev/examples/example02/main.go) 使用 Go Contract API 实现两个账户之间的整数余额转账。它与 [Fabric 3.1.4 网络练习](../10_fabric_op/chaincode_v2.md) 中通过底层 shim 运行的 `exp02` 是两个不同的实现，交易函数和调用参数都不相同。本节使用本书仓库中的代码进行本地测试。

### 主要交易函数

* `InitAccounts`：先检查两个账户名都非空且不重名、余额都非负，再写入两个账户。再次调用会覆盖已有余额；
* `Transfer`：从一个账户向另一个账户转账；
* `ReadAccount`：读取账户余额；
* `Delete`：删除账户。

示例依赖 Go Contract API：

```go
import "github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
```

余额用非负的 `int64` 整数表示。`Transfer` 要求两个账户都存在且不同、金额为正、付款账户余额充足。加款前先检查 `toBalance > math.MaxInt64 - value` 是否成立。例如，收款账户余额为 `9223372036854775806` 时，还能转入 1。再转入 1 就会超过上限，交易失败，双方余额不变。

客户端应用通过 Gateway API 以 submit 方式调用 `Transfer`，以 evaluate 方式调用 `ReadAccount`。

示例没有检查调用者身份，任何能够提交交易的客户端都可以转移他人的余额。正式合约应通过 `ctx.GetClientIdentity()` 确认调用者有权操作付款账户。
