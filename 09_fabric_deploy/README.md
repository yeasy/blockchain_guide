# Fabric 安装与部署

**纸上得来终觉浅，绝知此事要躬行。**

Fabric 是面向企业联盟的开源分布式账本平台。部署它的关键在于先选定版本线，再准备好身份材料、通道配置和节点参数。

有 ARM64 Docker 环境的读者，可以从[容器方式启动 Fabric 网络](start_docker.md)入手。先用 Compose 在本机启动 Fabric 3.1.4 Raft 网络，再创建 `businesschannel` 并让节点加入。身份材料、初始区块和节点配置的细节见[本地手动启动](start_local.md)。

## 版本选择与迁移边界

经典 Fabric 的 2.5.x 是长期支持（LTS）分支，3.x 是引入 `V3_0` 通道能力和 SmartBFT 等特性的后续主版本。Chaguar 原名 Fabric-X，2026 年 11 月更名并成为 LFDT 的独立孵化项目；它面向高吞吐数字资产场景，采用 Arma 拜占庭容错排序和并行验证架构，版本号与经典 Fabric 各自独立。

现状或目标 | 官方定位 | 推荐路径 | 进入下一阶段前的关键检查
--- | --- | --- | ---
经典 Fabric 1.x | 已停止维护的历史分支；仅 v1.4.x 有官方直达 2.5.x 的滚动升级说明 | 先备份；v1.4.x 可按 2.5 文档升级，早于 v1.4 的网络应先按对应历史文档到 v1.4.x，或评估重建网络 | 更新旧链码依赖，执行 Peer 数据库升级，准备 `V2_0` 链码生命周期
经典 Fabric 2.5 LTS | 经典 Fabric 的生产 LTS 分支 | 新部署优先选择最新 2.5.x 补丁；现有 2.x 可滚动升级到 2.5.x | 先升级二进制，再按需启用 `V2_5` 应用能力
经典 Fabric 3.x | 经典 Fabric 的当前功能分支 | 从 2.x 滚动升级；先在 2.x 阶段清除已移除功能 | Kafka/Solo 改为 Raft、旧链码生命周期改为 v2 生命周期、移除系统通道并使用 Channel Participation API、配置组织级 `OrdererEndpoints`
Chaguar 1.x（原 Fabric-X） | 面向高吞吐数字资产的独立孵化项目 | 作为新平台单独部署和验收，规划应用、身份、治理与数据迁移 | 不能从经典 Fabric 2.5/3.x 直接替换二进制完成升级；API 或区块格式兼容并不等于支持原地升级

官方依据见：[Fabric 2.5 LTS 说明](https://hyperledger-fabric.readthedocs.io/en/release-2.5/whatsnew.html)、[从 1.4/2.x 升级到 2.5 的注意事项](https://hyperledger-fabric.readthedocs.io/en/release-2.5/upgrade_to_newest_version.html)、[进入 Fabric 3.x 的前置条件](https://hyperledger-fabric.readthedocs.io/en/latest/upgrade_to_newest_version.html)、[Chaguar 项目页面](https://www.lfdecentralizedtrust.org/projects/chaguar)及 [Fabric-X 路线图](https://www.lfdecentralizedtrust.org/blog/the-hyperledger-fabric-x-roadmap)。具体升级步骤见[运维章节的升级矩阵](../10_fabric_op/upgrade.md)。
