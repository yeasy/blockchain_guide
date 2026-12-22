## 使用超级账本 Cello 搭建区块链服务

前两节介绍的都是云厂商的商业服务。超级账本的 Cello 项目提供了开源方案，可以在自有基础设施上搭建区块链服务平台，管理区块链网络的生命周期。

![Cello 典型应用场景](_images/cello.png)

项目名取自大提琴（cello），琴弦代表它所管理的多条区块链。

### 基本架构和特性

Cello 项目由笔者领导的 IBM 技术团队于 2017 年 1 月贡献到超级账本社区，主要用 Python 和 JavaScript 编写。2025 年 5 月，项目转入 LFDT Labs。其基本架构如下图所示。

![Cello 基本架构](_images/cello_arch.png)

Cello 的设计目标包括：

* 管理区块链的全生命周期，包括创建、配置、使用、健康检查和删除；
* 支持以裸机、虚拟机和容器云（Docker、Swarm、Kubernetes）等作为底层资源池；
* 支持多种区块链平台及自定义配置，目前以超级账本 Fabric 为主；
* 监控和分析区块链网络与智能合约的运行状况；
* 采用可插拔的框架，便于引入第三方的区块链平台、资源调度、监控和驱动代理。

各版本实现的功能不同。下面先以 v1.2.0（2025 年 10 月发布）为例，说明如何在 Docker 主机上部署 Cello 并创建 Fabric 网络，再用早期版本的界面说明资源池的管理方式。

### 环境准备

v1.2.0 由服务端和 Agent 两部分组成。服务端包括 Dashboard、API Engine 和 PostgreSQL 数据库，由各组织共用；Agent 部署在运行区块链节点的主机上，通过 Docker 创建 Peer 和排序节点。

[安装文档](https://github.com/hyperledger-cello/cello/blob/v1.2.0/docs/setup/server.md)要求主机配备 4 核 CPU、8 GB 内存和 100 GB 磁盘，并安装 git、make、Docker 和 Docker Compose V2。

### 下载 Cello 源码

从官方仓库下载 v1.2.0 的源码。主干分支的镜像名、端口和命令可能与下文不同。

```sh
$ git clone --branch v1.2.0 https://github.com/hyperledger-cello/cello.git && cd cello
```

### 启动服务

设置本地存储路径后运行 `make local`，即可在同一台主机上构建所需镜像，并启动服务端和 Agent。

```sh
$ export CELLO_STORAGE_PATH=$(pwd)/cello
$ make local
```

启动后可以用 `docker ps` 查看以下容器：

| 容器 | 作用 | 映射到主机的端口 |
| --- | --- | --- |
| `cello-dashboard` | 网页界面 | 8081 |
| `cello-api-engine` | RESTful API | 8080 |
| `cello-postgres` | 数据库 | 5432 |
| `cello-docker-agent` | 创建和管理区块链节点 | 5001、2375 |

如果有容器未能启动，可用 `docker logs` 查看日志。镜像构建完成后，`make start` 和 `make stop` 用于启动和停止服务，`make clean` 停止服务并删除容器，`make help` 列出全部命令。

这套默认配置只适合在隔离环境中测试。上述端口默认监听主机的所有网络地址，数据库使用固定的弱密码。Agent 挂载了主机的 Docker 套接字，其 API 又没有身份验证，任何能访问 5001 端口的人都能在主机上创建容器，相当于取得 root 权限。部署到共享网络之前，应修改默认密码，并用防火墙限制这些端口的访问来源，其中 Agent 端口只向服务端开放。

### 创建 Fabric 网络

按照 [v1.2.0 教程](https://github.com/hyperledger-cello/cello/tree/v1.2.0/docs/tutorials)，在 Dashboard 中创建 Fabric 网络的步骤如下。

1. **注册组织**：访问 `localhost:8081`，在注册页面创建组织及其首位管理员，然后登录。组织名应采用主机名格式，如 `org1.cello.com`。系统自带的 `admin@cello.com` 用户不属于任何组织，只能浏览。
2. **登记 Agent**：在 Agent 管理页面填写 Agent 的 URL，默认端口为 5001。
3. **创建节点**：至少创建一个 Peer 和一个排序节点。
4. **创建网络**：将节点加入网络后，服务端才会通知 Agent 启动节点容器。
5. **创建通道**：选择加入通道的 Peer 和排序节点。v1.2.0 只有在服务端和 Agent 位于同一台主机时才能[创建通道](https://github.com/hyperledger-cello/cello/issues/733)。
6. **部署链码**：自行打包链码并上传，再依次执行安装、批准和提交。v1.2.0 的界面还不能调用链码，需要使用 Fabric CLI 或 Gateway SDK。

### 早期版本的资源池管理

v0.9 及更早版本采用主从（Master-Worker）架构。Master 节点统一管理多个 Worker 节点，预先在其上创建区块链，再分配给提出申请的用户。下面的界面已不适用于当前版本，但可以说明 BaaS 平台如何管理主机和区块链两级资源池。

![Cello 早期版本的部署拓扑](_images/cello_deployment_topo.png)

图中的 Master 通过 2375 端口访问各 Worker 的 Docker 服务。这种未加密、无认证的访问方式相当于开放主机的 root 权限，不应再使用。远程管理 Docker 应优先采用 SSH；必须开放 API 时，应使用 2376 端口并启用 TLS 双向认证，同时限制来源地址。

管理员的 Dashboard 包含以下页面。

![Cello 早期版本的 Dashboard](_images/cello_dashboard.png)

| 页面 | 功能 |
| --- | --- |
| Overview | 展示系统整体状态 |
| System Status | 展示统计信息 |
| Hosts | 管理所有主机（Worker 节点） |
| Active Chains | 管理资源池中的所有链 |
| Inused Chains | 管理正在被用户占用的链 |
| Release History | 查看链的释放历史 |

#### Hosts 页面

Hosts 页面列出主机的类型、状态、正在运行的区块链数量和数量上限。灰色背景表示该主机不参与自动分配（non-schedulable）。

![Hosts 页面](_images/cello_dashboard_hosts.png)

主机的 Actions 下拉菜单包含以下操作。

* Fillup：在主机上补充创建区块链，直至达到数量上限。
* Clean：清理主机上所有未被用户占用的链。
* Config：更改主机配置，如名称和链数量上限。
* Reset：重置该主机，仅当主机上没有被用户占用的链时可用。
* Delete：从资源池中删除该主机。

点击 Add Host 按钮可以向资源池中添加主机，需要填写主机名称、Docker 服务地址（Daemon URL）、链数量上限和日志配置，并选择是否参与自动分配、是否始终保持满额。

![添加主机](_images/cello_dashboard_addhost.png)

#### Active Chains 页面

Active Chains 页面列出每条链的名称、类型、状态、健康状况、规模和所属主机。灰色背景表示该链正被用户占用。

![Active Chains 页面](_images/cello_dashboard_activechains.png)

链的 Actions 下拉菜单包含以下操作。

* Start：启动已停止的链。
* Stop：停止运行中的链。
* Restart：重新启动该链。
* Delete：删除该链。
* Release：释放被占用的链，系统随后将其删除。

主机尚有余量时，点击 Add Chain 按钮，设置名称、主机、规模和共识插件，即可向资源池中添加链。

![添加链](_images/cello_dashboard_addcluster.png)

#### 用户控制台

用户登录 User Dashboard 申请和使用链。

![登录页面](_images/cello_user_dashboard_login.png)

Chain 列表页面显示用户已经申请的链。

![Chain 列表页面](_images/cello_user_dashboard_chain_list.png)

Chain 详情页面显示区块高度、通道数、链码的安装和实例化数量、最近的区块和交易，以及操作历史。

![Chain 详情页面](_images/cello_user_dashboard_chain_info.png)

智能合约模板列表页面列出用户上传的合约代码模板，支持管理多个版本。

![智能合约模板列表页面](_images/cello_user_dashboard_chain_code_template.png)

模板详情页面列出合约的各个版本和部署记录，用户也可以在此部署合约。

![智能合约模板详情页面](_images/cello_user_dashboard_chain_code_template_info.png)

智能合约操作页面用于调用（invoke）和查询（query）已部署的合约。

![智能合约操作页面](_images/cello_user_dashboard_chain_code_operate.png)

智能合约运行列表页面显示所有合约的部署结果，包括成功和失败的部署。

![智能合约运行列表页面](_images/cello_user_dashboard_chain_code_running.png)

### 基于 Cello 进行功能扩展

Cello 的服务端提供 RESTful API，默认端口为 8080。v1.2.0 的接口涵盖组织、用户、Agent、网络、节点、通道和链码，默认部署可以在 `localhost:8080/api/v1/docs/` 查看接口文档。

服务提供者可以基于这些 API 开发自己的管理界面，或把区块链网络的管理接入已有的运维系统。
