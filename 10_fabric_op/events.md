## 监听网络事件

Fabric 异步提交交易。客户端提交交易后，需要通过提交状态或事件，确认交易是否通过 Peer 验证并写入账本。

### 推荐方式：Fabric Gateway 事件

自 Fabric 2.4 起，Peer 默认提供 Fabric Gateway 服务。Fabric 2.5 LTS 和 Fabric 3.x 的应用程序应优先使用 [Gateway 客户端 API](sdk.md) 接收事件。

Gateway API 可以处理以下常见场景：

* 提交交易后等待提交状态，获取交易的验证结果代码；
* 订阅链码事件，响应已成功提交的交易所发出的事件。一笔交易最多携带一个链码事件；
* 订阅区块事件或过滤区块事件，处理账本新增区块。

订阅事件时可以指定起始区块，应用中断后可从上次处理的位置继续。Gateway API 在内部使用 Peer 的通道事件服务，应用只需连接目标 Peer 的 gRPC 服务地址，例如 `peer0.org1.example.com:7051`。

### 底层 Peer 事件服务

如果需要直接接入底层事件流，可以使用 Peer 的通道事件服务。该服务按通道授权和投递事件，默认由通道的 Readers 策略控制访问权限。

Fabric 2.5 LTS 和 Fabric 3.x 提供三类 Deliver 服务：

* `Deliver`：返回完整区块，区块中包含交易和链码事件信息；
* `DeliverWithPrivateData`：返回完整区块，并附带客户端组织有权限访问的私有数据；
* `DeliverFiltered`：返回过滤后的区块，只包含通道 ID、区块号、交易 ID、交易类型、验证结果代码和不带载荷的链码事件。

客户端注册事件时，会向 Peer 发送包含 `SeekInfo` 的签名信封，指定起始和结束区块位置。需要持续监听时，结束位置通常设置为整型最大值。若 Peer 启用了双向 TLS，事件请求的通道头还需要包含 TLS 证书哈希。

### 旧 EventHub 和 eventsclient

Fabric 早期版本曾提供 Peer 级别的 EventHub，并常用 `eventsclient` 示例工具连接 `7053` 端口监听事件。在旧模型中，事件按 Peer 而非通道注册，访问控制和断点恢复能力都有限。

Fabric 1.1 起改为通道级的 Deliver 服务，`eventsclient`、EventHub 和 7053 端口只在维护旧网络或旧 SDK 时才会遇到。
