## 物流供应链简单案例

[examples/example06/main.go](https://github.com/yeasy/blockchain_guide/blob/master/11_app_dev/examples/example06/main.go) 演示物流公司、快递点、寄件人、收件人和寄货单的基本流程。

### 数据结构

* `User`：用户姓名、位置、地址、联系方式、余额和模拟密钥；
* `Express`：物流公司名称、地址、联系方式、余额和快递点列表；
* `ExpressPoint`：快递点名称、地址、联系方式和所属物流公司；
* `ExpressOrder`：寄货单、寄收双方、物流费用、途经快递点和签收状态。

### 主要交易函数

* `CreateUser`：创建寄件人或收件人；
* `CreateExpress`：本例只允许创建一家物流公司，重复创建会被拒绝，原有余额和快递点列表不变；
* `CreateExpressPoint`：创建快递点；
* `AddExpressPoint`：将快递点加入物流公司；
* `CreateExpressOrder`：创建寄货单；
* `UpdateExpressOrder`：追加订单途经快递点；
* `FinishExpressOrder`：收件人签收并完成付款；
* `GetExpressOrderByID`、`GetExpress`、`GetUserByAddress`、`GetExpressPointByAddress`：读取状态。

寄件人预付时，预付金额不能低于运费，签收时全额归物流公司。收件人到付时，寄件人的预付金额必须为零。若入账后公司余额会超过 `math.MaxInt64`，签收失败。此时预付款仍记在订单上，到付订单也不会扣收件人的钱。

物流公司和订单路线均拒绝重复添加同一网点。签收完成后不能重复签收或继续修改路线。与前两个示例一样，模拟私钥保存在账本中，只用于演示。真实系统应由客户端保管私钥，并接入正式的身份校验、支付和风控流程。
