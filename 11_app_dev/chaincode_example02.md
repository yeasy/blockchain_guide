## 链码示例二：交易资产

[examples/example02/main.go](https://github.com/yeasy/blockchain_guide/blob/master/11_app_dev/examples/example02/main.go) 使用 Go Contract API 实现两个账户之间的整数余额转账。它与 [Fabric 3.1.4 网络练习](../10_fabric_op/chaincode_v2.md) 中通过底层 shim 运行的 `exp02` 是两个不同的实现，交易函数和调用参数都不相同。本节使用本书仓库中的代码进行本地测试。

### 主要交易函数

* `InitAccounts`：初始化两个账户及其余额，拒绝重名账户和负数余额。再次调用会覆盖已有余额；
* `Transfer`：从一个账户向另一个账户转账；
* `ReadAccount`：读取账户余额；
* `Delete`：删除账户。

示例依赖 Go Contract API：

```go
import "github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
```

`Transfer` 要求金额为正数、两个账户都存在且付款账户余额充足。它还会拒绝向自身转账，否则对同一个键的两次写入会改变总余额。客户端应用通过 Gateway API 以 submit 方式调用 `Transfer`，以 evaluate 方式调用 `ReadAccount`。

示例没有检查调用者身份，任何能够提交交易的客户端都可以转移他人的余额。正式合约应通过 `ctx.GetClientIdentity()` 确认调用者有权操作付款账户。
