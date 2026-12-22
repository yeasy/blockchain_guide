## 管理节点

Fabric 网络中，Peer、Orderer 和 CA 节点分别负责账本与链码、交易排序和身份管理。

### 节点类型

#### Peer 节点

Peer 节点主要负责：
*   **维护账本**：存储区块链数据和世界状态（State DB）。
*   **执行链码**：模拟执行交易提案，并对结果签名背书。
*   **验证提交**：验证区块中的交易，将区块写入账本，并把有效交易的修改写入世界状态。

根据角色不同，Peer 可以分为：
*   **背书节点（Endorser）**：执行链码并对结果签名背书。
*   **提交节点（Committer）**：验证交易并将区块写入账本（所有 Peer 都是 Committer）。
*   **锚节点（Anchor Peer）**：用于跨组织的 Gossip 通信发现。

#### Orderer 节点

Orderer 节点负责交易排序和区块生成：
*   接收来自客户端的交易。
*   在每个通道内对交易排序。
*   将交易打包成区块并分发给 Peer 节点。

Fabric 2.5 LTS 常用 Raft 共识协议；Fabric 3.x 还支持 BFT 排序服务，不再支持 Kafka。

#### CA 节点

证书授权（Certificate Authority）节点负责身份管理：
*   为网络参与者签发数字证书。
*   登记身份，并负责证书的续期和吊销。

### 常用管理操作

#### 查看节点状态

在 [实验目录](../09_fabric_deploy/start_docker.md) 运行以下命令。第二条在 [安装 exp02](chaincode_v2.md) 之后应能看到该链码的包标识符。

```bash
make -j1 test_channel_getinfo
make -j1 test_cc_queryinstalled
```

#### 节点日志管理

```bash
docker logs --tail 80 peer0.org1.example.com
```

修改运行时日志级别可使用 [运维服务的 `/logspec` 接口](operation.md)，请求须从可访问运维端点的网络发起。

#### Orderer 集群管理

Raft 或 BFT 模式下的 Orderer 集群支持动态添加和移除节点。增减排序节点时，既要通过 [通道配置更新](channel.md) 修改通道的共识节点列表，也要用 `osnadmin channel join` 或 `osnadmin channel remove` 让相应节点加入或退出通道。

部署规划、备份和证书管理等生产环境建议，见 [注意事项与最佳实践](best_practice.md)。
