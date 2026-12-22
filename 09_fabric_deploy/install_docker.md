## 配置容器环境

本章的容器部署使用 Docker 和 Docker Compose。开始[容器实验](start_docker.md)之前，先确认 Docker 环境能运行示例指定的 ARM64 镜像，并检查 Compose 版本是否满足要求。

## 1. 安装 Docker

Linux 可按 [Docker Engine 安装文档](https://docs.docker.com/engine/install/)选择发行版和官方软件仓库。macOS 或 Windows 可使用 [Docker Desktop](https://www.docker.com/products/docker-desktop)。

Docker Engine 29 及更高版本需要搭配 Fabric 2.5.15、3.1.4 或各自版本线上的更新补丁。

## 2. 安装 Docker Compose

Docker Desktop 自带 Compose。Linux 用户可按 [Compose 插件安装文档](https://docs.docker.com/compose/install/linux/)配置 `docker compose`。本书的容器实操需要支持 `!override` 的 Compose 2.24.4 或更新版本。配套示例中的链码脚本还会调用 `docker-compose`，应为该命令提供同一套可用的 Compose，例如 [Docker 官方文档中的独立安装入口](https://docs.docker.com/compose/install/standalone/)。

```bash
docker version
docker compose version
docker-compose version
```

运行本书的实验时，确认 `docker version` 的 `Server` 部分显示 `OS/Arch: linux/arm64`。

## 3. Fabric 核心镜像

Fabric 节点通常运行在容器中，涉及的核心镜像如下：

| 镜像名称 | 描述 |
| :--- | :--- |
| `hyperledger/fabric-peer` | Peer 节点，负责维护账本、验证交易和调用链码。 |
| `hyperledger/fabric-orderer` | 排序节点，负责交易排序和打包区块。 |
| `hyperledger/fabric-tools` | 包含 `peer`、`osnadmin`、`configtxgen` 等工具的命令行环境，随 Fabric 1.x 和 2.x 发布；3.x 正式版不再提供，应改用发布的二进制文件。 |
| `hyperledger/fabric-ccenv` | Go 链码的编译环境。Java 和 Node.js 链码分别使用 `fabric-javaenv` 和 `fabric-nodeenv`。 |
| `hyperledger/fabric-baseos` | Go 链码运行时的基础镜像。 |
| `hyperledger/fabric-ca` | 证书授权服务（CA），用于身份管理。 |
| `couchdb` |（可选）用作 Peer 节点的状态数据库，支持富查询。 |

**状态数据库选择建议**：
*   **LevelDB（首选）**：Peer 节点的默认状态数据库（内嵌在 `fabric-peer` 镜像中）。它性能更高，运维更简单，适合只按键访问数据的场景。
*   **CouchDB**：支持对 JSON 数据做富查询（rich query）。应用需要按多个字段检索链上数据时再选用。

**注意**：早期版本的 Kafka 和 Zookeeper 镜像已在 Fabric 2.x 中被弃用，并在 Fabric 3.x 中移除。新网络应优先使用 Raft；需要拜占庭容错时，再评估 Fabric 3.x 的 BFT 排序服务。

## 4. 获取镜像

[配套 Compose 实验](start_docker.md)会按配置拉取 Fabric 3.1.4 节点镜像，部署 `exp02` 时再构建外部链码镜像。使用上游 `install-fabric.sh` 下载的是 Fabric 官方测试网络所需的镜像。

也可以手动拉取指定版本的镜像：

```bash
# 以 Fabric 2.5 LTS 和独立发行的 Fabric CA 为例
export FABRIC_VERSION=2.5.17
export CA_VERSION=1.5.24

# 拉取镜像
docker pull hyperledger/fabric-peer:$FABRIC_VERSION
docker pull hyperledger/fabric-orderer:$FABRIC_VERSION
docker pull hyperledger/fabric-tools:$FABRIC_VERSION
docker pull hyperledger/fabric-ccenv:$FABRIC_VERSION
docker pull hyperledger/fabric-baseos:$FABRIC_VERSION
docker pull hyperledger/fabric-ca:$CA_VERSION
```

## 5. 镜像标签（Tag）

Fabric 镜像通常提供多种标签：
*   `2.5.17`：具体的补丁版本。生产环境应固定到补丁版本，并在各节点保持一致。
*   `2.5`：指向该版本线较新的补丁。Peer 构建链码时，默认按两位版本号查找 `fabric-ccenv` 和 `fabric-baseos`；离线环境需要提前准备带这类标签的镜像。
*   `latest`：指向会随发布变化，也不一定是版本号最高的镜像，例如 3.1.5 发布后，它仍指向 2.5.x。生产环境不要使用。

Fabric 2.5 及更高版本的镜像支持 amd64 和 arm64，Docker 通常会根据镜像清单自动选择。

`docker-compose.yaml` 中引用的镜像版本应与已下载的版本一致，否则可能启动失败，或在启动时重新拉取镜像。
