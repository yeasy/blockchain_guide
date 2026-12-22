## 微软 Azure 区块链方案

Azure 是微软的云计算平台，提供 IaaS 和 PaaS 服务。

微软曾在 Azure 上提供托管的 Azure Blockchain Service，该服务已于 2021 年 9 月 10 日停用。微软当时[推荐的迁移目标](https://github.com/Azure-Samples/blockchain/blob/master/abs/migration-guide.md)是 ConsenSys 的 Quorum Blockchain Service（QBS）。QBS 以 Quorum 为账本技术，而 ConsenSys 已[停止维护 GoQuorum](https://github.com/Consensys-inc-archive/quorum)，并于 2026 年 6 月归档其代码仓库，不建议用于新项目。需要在 Azure 上运行区块链网络的团队，可以在虚拟机或 Azure Kubernetes Service（AKS）上自行部署和管理。

在[微软应用市场](https://marketplace.microsoft.com/)（Microsoft Marketplace，原 Azure Marketplace）中搜索 “blockchain”，可以找到区块链相关的镜像、模板和合作伙伴方案。这些条目可能由第三方发布，部署前应核对由谁运营服务、维护软件和提供安全更新。

![Azure Marketplace 早期的区块链搜索结果](_images/azure_marketplace.png)

*截图早于 Azure Blockchain Service 停用，展示了当时微软与合作伙伴的产品并列出现的情形。*

### 替代方案：在 AKS 上自建 Hyperledger Fabric

可以参照 Fabric 官方文档，在 AKS 或虚拟机上自建网络。采用第三方模板前，应确认发布方仍在维护。

在 AKS 上自建网络有以下特点：
*   **控制权**：网络策略和节点均由运营方自行管理；
*   **编排**：由 Kubernetes 管理 Fabric 容器；
*   **集成**：可以接入 Microsoft Entra ID（原 Azure Active Directory）、Azure Monitor 等服务。

排序组织和 Peer 组织所需的资源可以用 Azure CLI、Bicep/ARM、Helm 或 Kubernetes 清单部署。部署完成后，用户通过 Fabric CLI、Gateway SDK 和监控工具与网络交互。
