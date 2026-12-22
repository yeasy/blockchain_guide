## 网络协议与交互机制

Fabric 节点之间、客户端与节点之间的远程调用基于 **gRPC**，Peer 之间的成员发现和数据分发则使用 **Gossip** 协议。

主要的交互有三类：**Peer 之间**通过 Gossip 交换数据，**客户端**通过 Gateway 请求背书并提交交易，**排序节点**通过 Broadcast 和 Deliver 接口接收交易、交付区块。

### 1. 基于 Gossip 的数据分发

Gossip 用于 Peer 之间的成员发现、状态元数据传播和私有数据分发，也可以选择用来传播区块和补齐账本。从 Fabric v2.2 起，Peer 默认直接从排序服务拉取区块，不再依赖 Gossip 传播。

在同一个通道内，Gossip 主要承担以下职责。

#### a. 成员发现（Membership Discovery）

Peer 需要及时知道通道中有哪些节点在线。
- Peer 定期发送带签名的存活消息，表明自己的身份。
- 接收方据此维护本地的成员视图。不同组织的 Peer 通过通道配置中的锚节点（Anchor Peer）相互发现；Fabric 会校验对方身份，通道内的信息只发给该通道的成员。

#### b. 区块数据分发（Data Dissemination）

排序节点打包出新区块后，Peer 通过 Deliver 服务拉取。默认配置下，每个 Peer 都直接从排序服务拉取区块。
- 为减少与排序服务的连接数，可以只配置一个或多个 **领导节点（Leader Peer）** 拉取区块，并启用 `peer.deliveryclient.blockGossipEnabled`，由它们通过 Gossip 向组织内其他 Peer 分发。该选项在 v2.5 中默认开启，v3.x 默认关闭。
- 落后的 Peer 可以直接从排序服务补齐区块；启用 `peer.gossip.state.enabled` 后，也可以从其他 Peer 拉取。

#### c. 私有数据（Private Data）分发

私有数据集合（Private Data Collection）的明文不会写入通道区块，也不会提交给排序节点。背书节点通过 Gossip 把明文点对点发送给集合策略授权的组织 Peer，由后者存入本地的私有状态数据库。通道账本只记录私有数据键和值的哈希，供全体成员验证交易和事后核对。

### 2. 客户端与 Peer 的交互：Gateway 与背书服务接口

从 Fabric v2.4 起，推荐客户端通过 Gateway API 连接一个受信任的 Peer。Gateway 借助发现服务选择背书 Peer，再调用它们的 `Endorser` 服务：

```protobuf
service Endorser {
    // Gateway 或兼容旧客户端向被选中的背书节点发送交易提案（Proposal）
    rpc ProcessProposal(SignedProposal) returns (ProposalResponse) {}
}
```

`ProcessProposal` 是同步调用：
1. **请求**：Gateway 发送 `SignedProposal`，其中包含链码名称、函数、参数和客户端签名。使用旧版 SDK 的客户端也可以直接调用该接口。
2. **响应**：模拟执行结束后，Peer 返回 `ProposalResponse`。背书成功时，其中包含执行结果、读写集和 Peer 的签名。

Gateway 收集到结果一致且满足背书策略的响应后，组装交易信封并交给客户端签名。使用旧版 SDK 的客户端需要自己并行请求多个 Peer 并组装信封。

### 3. 与排序节点的交互：AtomicBroadcast 接口

排序服务的 `AtomicBroadcast` 提供两个流式接口：Gateway 或客户端通过 `Broadcast` 提交已背书的交易（阶段二），Peer 通过 `Deliver` 获取区块（阶段三）。

```protobuf
service AtomicBroadcast {
    // 1. Gateway 或兼容客户端使用此接口向排序节点发送交易进行排序
    rpc Broadcast(stream common.Envelope) returns (stream BroadcastResponse) {}

    // 2. Peer 节点使用此接口订阅或请求新生成的区块
    rpc Deliver(stream common.Envelope) returns (stream DeliverResponse) {}
}
```

* **Broadcast**：在双向 gRPC 流上接收交易信封并返回确认。排序节点校验提交者对该通道的写权限后才接受交易。接受只表示交易进入排序，不代表能通过后续验证。
* **Deliver**：有通道读权限的 Peer 可以拉取指定范围的区块流，既可以是 Leader Peer，也可以是普通 Peer。

共识协议的更换不影响这两个接口，从早期的 Kafka 到 Raft 再到 BFT 都是如此。提交方式则有差别：使用 Raft 时，Gateway 得到一个排序节点的成功响应即可；使用 BFT 时，Gateway 会向全部排序节点提交，并等待达到法定数量的成功响应。
