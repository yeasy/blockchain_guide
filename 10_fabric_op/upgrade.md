## 如何升级版本

经典 Fabric 在满足版本前置条件时可以滚动升级组件，但并非任意历史版本都能直接跨级升级。Chaguar（原名 Fabric-X）是独立项目，不是经典 Fabric 的下一个主版本。

网络升级主要包括对如下资源进行升级：

* 核心组件：包括 Peer、Orderer、CA 等核心程序；
* 能力配置：更新通道配置中的能力版本号，以启用新的特性；
* 第三方组件：包括 CouchDB，以及旧网络中可能仍在使用的 Kafka。

### 支持状态与迁移矩阵

起点 | 目标 | 路径性质 | 必做事项 | 结论
--- | --- | --- | --- | ---
经典 Fabric v1.4.x | 经典 Fabric 2.5 LTS | 官方支持滚动升级 | 备份；修正链码 shim/运行时兼容性；对 Peer 执行 `peer node upgrade-dbs`；节点升级完成后再启用 `V2_0`/`V2_5` 能力并迁移到 v2 链码生命周期 | 可升级；不要跳过 v1.4 到 v2.x 的专项步骤
早于 v1.4 的经典 Fabric 1.x | 经典 Fabric 2.5 LTS | 没有当前文档覆盖的直接跨级路径 | 先按对应历史版本文档升级到 v1.4.x，或经业务停机、账本导出与重新部署评估后重建 | 不应直接套用 v1.4→2.5 命令
经典 Fabric 2.x/2.5 | 经典 Fabric 3.x | 官方支持滚动升级组件 | 在升级二进制前移除 Solo/Kafka、迁移全部链码到 v2 生命周期、移除系统通道并启用通道参与 API；启用 `V3_0` 能力前，配置组织级 `OrdererEndpoints` | 前置条件满足后，先滚动升级 Orderer/Peer，再启用 `V3_0` 能力
经典 Fabric 2.5/3.x | Chaguar 1.x（原 Fabric-X） | 新平台迁移，不是经典 Fabric 原地升级 | 建立独立试验网络；重新验证客户端、智能合约、MSP/策略、状态与历史数据导入、性能及灾备；设计双写、停机切换或回滚方案 | **不存在“替换镜像后沿用原账本”的官方直接升级路径**

官方依据如下：

* [Fabric 2.5 文档](https://hyperledger-fabric.readthedocs.io/en/release-2.5/whatsnew.html)将 2.5.x 定位为 LTS，并说明 v1.4.x 可直接滚动升级到 2.5.x；[2.5 升级注意事项](https://hyperledger-fabric.readthedocs.io/en/release-2.5/upgrade_to_newest_version.html)给出了数据库和链码生命周期转换步骤。
* [Fabric 3.x 升级注意事项](https://hyperledger-fabric.readthedocs.io/en/latest/upgrade_to_newest_version.html)明确移除了 Solo、Kafka 和 v1.x 链码生命周期；[能力说明](https://hyperledger-fabric.readthedocs.io/en/latest/capabilities_concept.html)要求仍使用系统通道的网络先迁移到通道参与 API。
* LF Decentralized Trust 曾将[经典 Fabric 和 Fabric-X 描述为两种不同实现](https://www.lfdecentralizedtrust.org/projects/fabric)。2026 年 11 月，Fabric-X 更名为 Chaguar，成为独立孵化项目。此前发布的[路线图](https://www.lfdecentralizedtrust.org/blog/the-hyperledger-fabric-x-roadmap)说明其使用新的编程、排序和提交架构，并仍在探索经典 Fabric 链码兼容性。因此，它在 API 或账本格式上的部分兼容，不代表支持从经典 Fabric 直接升级。

### 能力类型

为了避免各节点版本不同时处理结果不一致，Fabric 1.1 起在通道配置中引入了能力（Capabilities），标记节点应当支持和启用的特性。版本低于能力要求的节点读到相应的配置区块时会主动崩溃退出；高版本的节点则只启用指定能力集合中的特性。

能力分为三种类型，分别管理不同范围，如下表所示。

类型 | 功能  | 配置路径
--- | --- | ---
通道（Channel）能力| 通道整体相关能力，排序和 Peer 节点都得满足 | /Channel/Capabilities
排序（Orderer）能力| 排序服务能力，只与排序节点有关 | /Channel/Orderer/Capabilities
应用（Application）能力| 应用相关能力，只与 Peer 节点有关 | /Channel/Application/Capabilities

启用能力需要修改通道配置。例如，通道能力和排序能力为 `V1_1`、应用能力为 `V1_3` 时，排序节点的程序版本不能低于 v1.1.0，Peer 节点不能低于 v1.3.0。即使节点已升级到 v2.x，仍然只启用指定的能力集合。

能力只应提升，不应回退。例如，应用能力可以从 `V1_3` 提升到 `V1_4_2`；即使再改回 `V1_3`，旧版本节点在顺序处理区块时，仍会停在启用 `V1_4_2` 的配置区块上。

各能力版本及其内容（可参考 [common/capabilities](https://github.com/hyperledger/fabric/tree/main/common/capabilities)）如下表所示。并非每个程序版本都有对应的能力版本。

能力版本 | 起始程序版本 | 类型 | 能力内容
--- | --- | --- | ---
ChannelV1_1 | v1.1.0 | 通道 | 标记通道成员均运行 v1.1.0 或以上版本
ChannelV1_3 | v1.3.0 | 通道 | 支持 Idemix
ChannelV1_4_2 | v1.4.2 | 通道 | 支持组织级排序节点地址，以及共识类型迁移
ChannelV1_4_3 | v1.4.3 | 通道 | NodeOU 增加 admin 和 orderer 角色
ChannelV2_0 | v2.0.0 | 通道 | 无新增特性，与应用和排序能力的 V2_0 保持一致
ChannelV3_0 | v3.0.0 | 通道 | 支持 BFT 排序服务，以及 MSP 使用 Ed25519 算法
OrdererV1_1 | v1.1.0 | 排序 | 重新提交和身份过期检查
OrdererV1_4_2 | v1.4.2 | 排序 | 支持共识类型迁移，即排序服务从 Kafka 切换到 Raft
OrdererV2_0 | v2.0.0 | 排序 | 调整创建通道交易的校验方式。排序能力没有 V3_0
ApplicationV1_1 | v1.1.0 | 应用 | 禁止区块内重复交易 ID
ApplicationV1_2 | v1.2.0 | 应用 | 正式支持私有数据，支持升级私有数据集合配置，细粒度的通道资源访问控制（ACL）
ApplicationV1_3 | v1.3.0 | 应用 | 支持键级别的背书策略
ApplicationV1_4_2 | v1.4.2 | 应用 | 保存无效交易的私有数据
ApplicationV2_0 | v2.0.0 | 应用 | 新的链码生命周期，以及各组织的隐式私有数据集合
ApplicationV2_5 | v2.5.0 | 应用 | 支持清除私有数据（Purge Private Data）

### 推荐升级步骤

#### 升级排序服务

不改变共识类型时，逐个停止排序节点，备份身份文件、账本数据和配置文件，然后升级程序并重新启动。确认该节点工作正常（如获取区块、发送交易）后，再处理下一个。

*注：Kafka 和 Solo 自 Fabric 2.0 起弃用，在 3.0 中移除。仍在使用 Kafka 的网络，应先按 [官方迁移文档](https://hyperledger-fabric.readthedocs.io/en/release-2.5/kafka_raft_migration.html) 迁移到 Raft，再升级到 3.x。新部署的网络一般使用 Raft，需要拜占庭容错时再评估 BFT。*

#### 升级 Peer 节点

逐个停止 Peer 节点，备份身份文件、账本数据、链码包和配置文件，然后升级程序并重新启动。确认该节点工作正常（如查询信息、发送交易提案）后，再处理下一个。

如果链码依赖旧的第三方库或 shim 包，或者需要使用新的 API，还要升级链码。

#### 升级 CA 服务

停止 Fabric-CA 服务，备份数据库。

升级 fabric-ca 程序，重新启动并检查是否工作正常，如获取根证书。

```bash
$ fabric-ca-client getcacert -u https://<fabric-ca-server>:7054 --tls.certfiles tls-cert.pem
```

#### 升级通道配置

能力配置应按通道逐步更新：先确认排序节点、Peer 节点的程序版本均已满足目标能力，再按 [更新通道配置](channel.md) 的流程，分别更新各应用通道的 Channel、Orderer 和 Application 能力。更新后测试网络功能，如获取新区块、提交配置更新、调用链码等是否正常。

修改应用能力时尤其要核对版本号。排序节点不校验应用能力是否存在，如果写入了不存在的版本，通道内的 Peer 读到该配置区块都会崩溃，且无法通过再次更新恢复。

#### 升级第三方组件

CouchDB 应与所属的 Peer 一起升级，升级前备份数据目录。从 CouchDB 1.x 升级时，须先升级到 2.x 并转换数据库，参见 [CouchDB 升级指南](https://docs.couchdb.org/en/stable/install/upgrading.html)。
