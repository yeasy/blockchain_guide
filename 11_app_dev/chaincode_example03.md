## 数字货币发行与管理

[examples/example03/main.go](https://github.com/yeasy/blockchain_guide/blob/master/11_app_dev/examples/example03/main.go) 演示一个简化的数字货币业务：中央银行发行货币，商业银行接收发行额度，企业接收和转移余额。

### 数据结构

* `CenterBank`：中央银行名称、发行总量、可用余额；
* `Bank`：商业银行 ID、名称、收到总量、可用余额；
* `Company`：企业 ID、名称、余额；
* `Transaction`：转出方、转入方、金额和交易时间。

### 主要交易函数

* `InitLedger`：初始化中央银行及初始发行量，只能执行一次；
* `CreateBank`：注册商业银行；
* `CreateCompany`：注册企业；
* `IssueCoin`：中央银行增发；
* `IssueCoinToBank`：中央银行向商业银行划拨；
* `IssueCoinToCompany`：商业银行向企业划拨；
* `Transfer`：企业之间转账；
* `GetCenterBank`、`GetBankByID`、`GetCompanyByID`、`GetTransactionByID`、`GetBanks`、`GetCompanies`、`GetTransactions`：读取状态。

示例使用 Fabric 交易时间戳，避免各 Peer 因本地时钟不同得出不同结果。金额使用 `int64`。增发时既要检查央行可用余额，也要检查发行总量。例如，发行总量已达 `math.MaxInt64`，向商业银行划拨 1 后，央行可用余额减少了 1，发行总量没有变化，此时仍不能增发 1。

划拨和转账时，付款方余额要充足，收款方入账后不能超过上限，企业不能向自身转账。每笔交易成功后，中央银行、商业银行和企业的可用余额之和都等于发行总量。

用于生产环境前还需解决两个问题：

* 示例没有检查调用者身份。正式合约应限定只有中央银行能够初始化账本、增发和向商业银行划拨，商业银行和企业只能动用自己的余额；
* 递增 ID 保存在同一个状态键中，并发交易同时读写该键时只有一笔能通过 MVCC 验证。交易量较大时，可以改用交易 ID 作为键。
