## 配置容器环境

Hyperledger Fabric 深度依赖容器技术。为了运行 Fabric 网络，你需要准备好 Docker 和 Docker Compose 环境。

如果准备做[本书的容器实验](start_docker.md)，先确认 Docker 环境能运行示例指定的 ARM64 镜像，再检查 Compose 版本。

## 1. 安装 Docker

Linux 可按 [Docker Engine 安装文档](https://docs.docker.com/engine/install/)选择发行版和官方软件仓库。macOS 或 Windows 可使用 [Docker Desktop](https://www.docker.com/products/docker-desktop)。

## 2. 安装 Docker Compose

Docker Desktop 自带 Compose。Linux 用户可按 [Compose 插件安装文档](https://docs.docker.com/compose/install/linux/)配置 `docker compose`。本书的容器实操需要支持 `!override` 的 Compose 2.24.4 或更新版本。配套示例中的链码脚本还会调用 `docker-compose`，应为该命令提供同一套可用的 Compose，例如 [Docker 官方文档中的独立安装入口](https://docs.docker.com/compose/install/standalone/)。

```bash
docker version
docker compose version
docker-compose version
```

运行本书的实验时，确认 `docker version` 的 `Server` 部分显示 `OS/Arch: linux/arm64`。

## 3. Fabric 核心镜像

Fabric 的网络节点大多运行在 Docker 容器中。主要涉及以下核心镜像：

| 镜像名称 | 描述 |
| :--- | :--- |
| `hyperledger/fabric-peer` | Peer 节点，负责维护账本和执行链码。 |
| `hyperledger/fabric-orderer` | Orderer 节点，负责交易排序和打包区块（基于 Raft 共识）。 |
| `hyperledger/fabric-tools` | 包含 `peer`, `osnadmin`, `configtxgen` 等工具的命令行环境，Fabric 2.5 中仍可用于测试；Fabric 3.x 不再发布该镜像，应改用发布的二进制文件。 |
| `hyperledger/fabric-ccenv` | Go/Java 链码的编译环境。 |
| `hyperledger/fabric-baseos` | 链码运行时的基础操作系统环境。 |
| `hyperledger/fabric-ca` | 证书授权服务（CA），用于身份管理。 |
| `couchdb` |（可选）用作 Peer 节点的状态数据库，支持富查询。 |

**状态数据库选择建议**：
*   **LevelDB（首选）**：Peer 节点的默认状态数据库（内嵌在 `fabric-peer` 镜像中）。它性能更高、运维更简单。除非你有明确的富查询需求，否则应优先选择 LevelDB。
*   **CouchDB**：支持基于 JSON 数据的复杂查询（Rich Queries）。如果你的应用需要对链上数据进行多维度的检索和统计，才建议配置 CouchDB。

**注意**：早期版本的 Kafka 和 Zookeeper 镜像已在 Fabric 2.x 中被弃用，并在 Fabric 3.x 中移除。新网络应优先使用 Raft；需要拜占庭容错时可在 Fabric 3.x 中评估 BFT 排序服务。

## 4. 获取镜像

[配套 Compose 实验](start_docker.md)会按配置拉取 Fabric 3.1.4 节点镜像，部署 `exp02` 时再构建外部链码镜像。使用上游 `install-fabric.sh` 下载的是 Fabric 官方测试网络所需的镜像。

你也可以手动拉取指定版本的镜像：

```bash

# 以 Fabric 2.5 LTS 和独立发行的 Fabric CA 为例
export FABRIC_VERSION=2.5.16
export CA_VERSION=1.5.24

# 拉取镜像
docker pull hyperledger/fabric-peer:$FABRIC_VERSION
docker pull hyperledger/fabric-orderer:$FABRIC_VERSION
docker pull hyperledger/fabric-tools:$FABRIC_VERSION
docker pull hyperledger/fabric-ccenv:$FABRIC_VERSION
docker pull hyperledger/fabric-ca:$CA_VERSION
```

## 5. 镜像标签 （Tag）

Fabric 镜像通常提供多种标签：
*   `2.5.16`: 具体版本号（推荐生产环境固定使用同一补丁版本）。
*   `latest`: 指向最新的发布版本（不建议在生产环境使用，因为可能自动升级导致不兼容）。
*   多架构镜像：Fabric 2.5+ 发布镜像支持 amd64 和 arm64 等架构，通常由镜像清单自动选择。

确保你的 `docker-compose.yaml` 文件中引用的镜像版本与你下载的版本一致，以避免启动失败。
