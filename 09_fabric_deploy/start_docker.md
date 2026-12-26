## 容器方式启动 Fabric 网络

本节启动一个 Fabric 3.1.4 Raft 实验网络，将 3 个排序节点和两个组织的 4 个 Peer 加入 `businesschannel`。随后可在[链码生命周期](../10_fabric_op/chaincode_v2.md)中部署 `exp02`，并验证两个组织查询到相同的账本余额。

### 准备实验环境

使用 ARM64 Docker 环境，例如 Apple 芯片上的 Docker。此示例的外部链码容器固定使用 `linux/arm64`。宿主机需要 Git、curl、GNU Make、Python 3.10 或更高版本，以及支持 `!override` 的 Docker Compose 2.24.4 或更高版本。上游脚本还调用 `docker-compose`，请先确认这个命令也指向可用的 Compose。

```bash
docker version
docker compose version
docker-compose version
```

确认 `docker version` 的 `Server` 部分显示 `OS/Arch: linux/arm64`。

本实验使用公开的演示身份和固定容器名。请使用独立的测试环境，确保没有占用相同端口和名称的 Fabric 容器。配置会把发布端口限制在本机回环地址，并让每个 Peer 直接从排序服务接收区块。排序节点的管理 API 通过本机 HTTP 调用，节点间的交易连接使用 TLS。Peer 容器挂载 Docker 套接字，这套配置只适合受控实验环境。

### 启动节点

在一个新的工作目录中下载[配套示例](https://github.com/yeasy/docker-compose-files/tree/e9003ad54ef000d39f9c9c0e8d154dbc0e4d5e32/hyperledger_fabric/v3.1.4)，切换到本节验证的提交。示例已经包含两组织的演示身份和通道初始区块。

```bash
git clone https://github.com/yeasy/docker-compose-files.git
cd docker-compose-files
git checkout --detach e9003ad54ef000d39f9c9c0e8d154dbc0e4d5e32
cd hyperledger_fabric/v3.1.4

curl -fsSL https://raw.githubusercontent.com/yeasy/blockchain_guide/master/09_fabric_deploy/compose-loopback.yaml -o compose-loopback.yaml
export COMPOSE_PROJECT_NAME=blockchain-guide-fabric
export NETWORK=blockchain-guide-fabric
docker network create "$NETWORK"
docker compose -f docker-compose-2orgs-4peers-raft.yaml -f compose-loopback.yaml up -d --wait --wait-timeout 120
docker compose -f docker-compose-2orgs-4peers-raft.yaml -f compose-loopback.yaml ps
```

应能看到 3 个排序节点、4 个 Peer 和一个 `fabric-cli`。保留当前目录和终端环境，后续命令都使用同一个 Compose 项目和网络。这里直接用 Compose 启动，上游的 `make start` 会先调用 `make clean`，后者会按镜像名清理当前 Docker 环境中的其他 Fabric 容器。

### 创建通道并加入节点

以下命令等三个排序节点的管理端点都就绪后才创建通道。若探测失败，按提示的端口检查相应节点。

```bash
(
  set -e
  for port in 9443 10443 11443; do
    curl -fsS --retry 12 --retry-delay 1 --retry-all-errors \
      "http://127.0.0.1:$port/participation/v1/channels" >/dev/null || {
        echo "Orderer on port $port is not ready" >&2
        exit 1
      }
  done

  make -j1 channel_test
  sleep 5   # 等待排序节点选出 Raft leader
  make -j1 update_anchors
  make -j1 test_channel_list test_channel_getinfo
)
```

`channel_test` 先用通道参与 API 让 3 个排序节点加入 `businesschannel`，再让 4 个 Peer 加入同一通道。可用下面的命令分别核对 3 个排序节点。响应的 `channels` 中应包含 `businesschannel`。

```bash
(
  for port in 9443 10443 11443; do
    curl -fsS "http://127.0.0.1:$port/participation/v1/channels" || exit 1
    printf '\n'
  done
)
```

接下来阅读[第 10 章的链码生命周期](../10_fabric_op/chaincode_v2.md)，完成批准、提交、转账和查询。

### 停止实验

完成第 10 章后，在同一个目录和终端运行以下命令。`--volumes` 会删除本次 Compose 项目的实验账本，下一次可以从初始状态开始。

```bash
docker compose -f docker-compose-ccaas.yaml down --volumes
docker compose -f docker-compose-2orgs-4peers-raft.yaml -f compose-loopback.yaml down --volumes
docker network rm "$NETWORK"
```

### 选做实验

- 这个 Raft 实验直接使用预生成的身份。要观察 Fabric CA 的 HTTPS 服务，可查看[同一示例仓库的 Fabric 2.5 CA 配置](https://github.com/yeasy/docker-compose-files/blob/e9003ad54ef000d39f9c9c0e8d154dbc0e4d5e32/hyperledger_fabric/v2.5.0/base-raft.yaml)。该目录固定使用独立发布的 Fabric CA 1.5.24。
- 要尝试用 CA 注册身份、使用 CouchDB 或 BFT 排序，应另建实验环境，按对应版本的[官方 Fabric 测试网络](https://hyperledger-fabric.readthedocs.io/en/latest/test_network.html)操作。官方示例使用 `fabric-samples`，其 `network.sh` 与本节的 Compose 项目是两套环境。
