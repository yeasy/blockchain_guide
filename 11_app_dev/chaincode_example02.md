## 链码示例二：交易资产

[examples/example02/main.go](https://github.com/yeasy/blockchain_guide/blob/master/11_app_dev/examples/example02/main.go) 使用 Go Contract API 实现两个账户之间的整数余额转账。它与 [Fabric 3.1.4 网络练习](../10_fabric_op/chaincode_v2.md) 中通过底层 shim 运行的 `exp02` 是两个实现，交易函数和调用参数各自独立。本节使用书仓中的代码做本地测试。

### 主要交易函数

* `InitAccounts`：初始化两个账户及其余额；
* `Transfer`：从一个账户向另一个账户转账；
* `ReadAccount`：读取账户余额；
* `Delete`：删除账户。

示例依赖当前 Go Contract API：

```go
import "github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
```

转账逻辑会检查金额必须为正数、账户必须存在、付款账户余额必须充足，并拒绝源账户和目标账户相同的转账，避免覆盖同一状态键时破坏余额守恒。客户端应用应通过 Gateway API 的 submit 类调用提交 `Transfer`，通过 evaluate 类调用读取 `ReadAccount`。
