## IBM Blockchain Platform

IBM Blockchain Platform 是 IBM 推出的 Fabric 网络管理平台。IBM 已于 2023 年 4 月 30 日[结束对该软件的支持](https://www.ibm.com/support/pages/node/6952383)，并要求仍需支持的客户迁移到 IBM Support for Hyperledger Fabric。本节将其作为企业级 Fabric 管理平台的历史案例。

### 服务介绍

该平台基于 Kubernetes，可以在 IBM Cloud、AWS、Azure 和本地数据中心部署、运维和扩展 Fabric 网络，主要功能包括：

*   **多云部署**：可以运行在不同云平台或本地的 Kubernetes 集群上；
*   **运维控制台**：通过图形界面管理节点、通道、智能合约和身份；
*   **开发支持**：提供 VS Code 扩展（IBM Blockchain Platform Extension），用于编写、测试和调试智能合约；
*   **密钥保护**：支持集成硬件安全模块（HSM）。

Hyperledger Labs 的 [Fabric Operations Console](https://github.com/hyperledger-labs/fabric-operations-console) 和 [Fabric Operator](https://github.com/hyperledger-labs/fabric-operator) 提供类似功能的开源实现，前者是图形控制台，后者用于在 Kubernetes 上部署 Fabric 节点。

### 使用服务

IBM 最初在 Bluemix 云平台上提供 Fabric 试用服务。Bluemix 品牌于 2017 年并入 IBM Cloud，这项服务后来发展为 IBM Blockchain Platform。下图是 Bluemix 时期的管理界面，其中的“验证同级”即 Fabric 早期版本的验证节点（Validating Peer）。

![Bluemix 时期的 IBM Blockchain 管理界面](_images/bluemix_dashboard.png)

在后来的 IBM Blockchain Platform 控制台中，管理员可以完成以下操作：
1.  **创建节点**：部署 CA、Peer 和排序节点；
2.  **管理组织和身份**：注册用户，颁发证书；
3.  **创建通道**：定义通道成员和策略；
4.  **部署智能合约**：将链码安装到节点并部署到通道。

应用还可以通过平台的 API 和 SDK 与网络交互。
