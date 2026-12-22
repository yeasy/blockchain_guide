## 使用多通道

### 查看实验网络中的通道

在 [Fabric 3.1.4 实验](../09_fabric_deploy/start_docker.md) 创建并加入通道后，在同一个示例目录运行下面两条命令。

```bash
docker exec fabric-cli bash -lc \
  'cd /tmp && source scripts/func.sh && setEnvs 1 0 && peer channel list'
make -j1 test_channel_getinfo
```

第一条命令应在 Org1 的第一个 Peer 上显示 `businesschannel`。第二条返回各 Peer 的账本高度与区块哈希，高度会随着交易和配置变更增长。实验只创建了一个应用通道，下面的命令同样适用于多通道网络。

### 通道操作命令

`peer channel` 用于在命令行管理通道。其中，create 依赖系统通道，只用于旧网络。自 Fabric 2.3 起，推荐用 `osnadmin channel` 调用通道参与 API（Channel Participation API），在排序节点上创建、加入、列出和移除应用通道；Peer 仍用 `peer channel join` 加入通道。

各个命令的功能如下表所示：

命令 | 发往组件 | 功能
-- | -- | --
create | 排序服务 | 在带系统通道的旧网络中创建一个新的应用通道；Fabric 3.x 不支持该流程。
fetch | 排序服务或 Peer 节点 | 获取指定区块。指定 `-o` 时访问排序服务，否则访问 Peer。
update | 排序服务 | 更新通道的配置信息，如组织、锚节点配置等。
join  | Peer 节点 | 将 Peer 节点加入到某个应用通道中。
joinbysnapshot | Peer 节点 | 用账本快照将 Peer 加入通道（Fabric 2.3 起）。
joinbysnapshotstatus | Peer 节点 | 查询 Peer 是否正在从快照加入通道。
list | Peer 节点 | 列出 Peer 已经加入的所有应用通道。
getinfo | Peer 节点 | 获取通道的基本信息，包括高度、当前区块哈希和前一区块哈希。
signconfigtx | 本地操作 | 为本地的通道配置更新添加签名。

各命令的用法可通过 `peer channel <subcommand> --help` 查看。

### 命令选项

`peer channel` 命令支持的全局选项如下。

全局选项 | 类型 | 含义
--- | --- | ---
--connTimeout | duration | 客户端连接超时，默认为 `3s`（须带单位）
--keyfile | string | 与排序服务双向 TLS 认证时使用的私钥文件
-o, --orderer | string | 排序服务地址
--tls | bool | 连接到排序服务时是否启用 TLS
--cafile | string | 信任的排序服务的 TLS CA 证书，PEM 编码格式
--certfile | string | 与排序服务双向 TLS 认证时使用的证书文件
--clientauth | bool | 与排序服务通信时是否启用双向 TLS 认证
--ordererTLSHostnameOverride | string | 验证排序服务 TLS 证书时，覆盖所校验的主机名
--tlsHandshakeTimeShift | duration | 与排序服务进行 TLS 握手时，将检查证书有效期所用的时间向前回拨的时长

客户端从环境变量中读取目标 Peer 的地址和客户端身份，需要提前设置。

在实验目录运行 `make cli` 进入 CLI 容器，然后执行下列命令。示例脚本的 `setEnvs 1 0` 使用 Org1 管理员身份连接该组织的第一个 Peer，并从挂载的测试证书材料载入信任链。

```bash
cd /tmp
source scripts/func.sh
setEnvs 1 0
peer channel list
```

后文直接调用 `peer` 的示例沿用这个 CLI 上下文；自行配置的网络请使用自己的节点地址、MSP 和 TLS 根证书。

### 创建通道

创建应用通道时，先用 `configtxgen -outputBlock` 生成应用通道的创世块，再用 `osnadmin channel join` 让各个排序节点加入该通道。`peer channel create` 和 `configtxgen -outputCreateChannelTx` 依赖系统通道，在 Fabric 3.x 中已标记为弃用，只适用于旧网络。

实验的创建与加入步骤见 [容器方式启动 Fabric 网络](../09_fabric_deploy/start_docker.md)。如果要自行生成初始区块和管理证书，可阅读 [手动部署参考](../09_fabric_deploy/start_local.md)。

#### 旧系统通道的创建方式

旧 create 子命令由拥有创建通道权限的组织管理员调用，在带系统通道的排序服务上创建新的应用通道，需要提供排序服务地址。

该子命令支持的选项包括：

* -c, --channelID string：所创建通道的名称；
* -f, --file string：指定创建通道所用的交易文件；
* --outputBlock string：创建通道成功后，将初始区块写到本地指定文件，默认为 `./<channelID>.block`；
* -t, --timeout duration：创建超时，默认为 10 秒（`10s`）。

配置信息一般由提前生成的通道配置交易文件指定。未指定文件时，客户端按本地 `configtx.yaml` 中的 `SampleSingleMSPChannel` 配置构造交易。

带系统通道的旧创建过程如下图所示。

![旧网络中创建应用通道：排序节点检查配置更新，经系统通道共识后创建通道，客户端再取回初始区块](_images/channel_create_flow.svg)

*适用于带系统通道的旧网络，Fabric 3.x 不支持该流程。*

主要步骤包括：

* 客户端调用 `sendCreateChainTransaction()`，读取指定的配置交易文件，或者利用默认配置构造一个创建应用通道的配置交易，封装为 Envelope，通道头部类型为 CONFIG_UPDATE。
* 客户端发送配置交易到排序服务。
* Orderer 收到 CONFIG_UPDATE 消息后，若指定的通道还不存在，则开始创建通道，并构造该应用通道的初始区块。
    * Orderer 首先检查通道应用（Application）配置中的组织是否都属于指定的联盟（Consortium）。
    * 之后从系统通道中获取 Orderer 相关的配置，据此创建应用通道配置，对应 mod_policy 取自系统通道配置中的联盟信息。
    * 接下来根据 CONFIG_UPDATE 消息的内容更新配置，发生变更的配置项都要递增版本号。
    * 将新的通道配置封装为 ORDERER_TRANSACTION 类型的 Envelope，发送到系统通道的共识实现。
    * Orderer 从共识实现收到对应消息，初始化本地账本结构，完成应用通道的创建过程。
* 客户端通过 Orderer 的 Deliver gRPC 服务获取应用通道的初始区块（具体过程类似 fetch 命令），请求的头部类型为 DELIVER_SEEK_INFO，负载为 SeekInfo。
* 客户端将收到的区块写入本地文件，供需要加入通道的节点使用。

配置交易的 Envelope 结构与更新通道配置时相同，见下文“更新通道配置”中的结构图。

### 加入通道

join 子命令让指定的 Peer 节点加入应用通道。执行前需要取得该通道的初始区块文件，并使用目标 Peer 所属组织的管理员身份。该命令由 Peer 的配置系统链码（CSCC）处理。

实验脚本让四个 Peer 使用同一份应用通道初始区块加入 `businesschannel`。以下命令说明加入单个节点时如何传入该区块。在已经加入通道的 Peer 上，无须重复执行。

该子命令支持的选项包括：

* -b, --blockpath string：指定初始区块文件的路径。

```bash
peer channel join -b "/tmp/channel-artifacts/${APP_CHANNEL_BLOCK}"
```

加入应用通道的主要过程如下图所示。

![加入应用通道：客户端把初始区块放进签名提案发给 Peer，由 CSCC 初始化账本，排序节点不参与](_images/channel_join_flow.svg)

主要步骤包括：

* 客户端首先创建一个 ChaincodeSpec 结构，其 input 中的 Args 第一个参数是 CSCC.JoinChain（指定调用配置链码的操作），第二个参数为所加入通道的配置区块。
* 利用 ChaincodeSpec 构造一个 ChaincodeInvocationSpec 结构。
* 利用 ChaincodeInvocationSpec，创建 Proposal 结构并进行签名，通道头部类型为 CONFIG。
* 客户端通过 gRPC 将签名后的 Proposal 发给目标 Peer 的 `ProcessProposal()` 接口。CSCC 从配置区块中读取通道内已有成员的 TLS CA 根证书，加入到本地的根证书信任结构中，并初始化本地链结构。
* 初始化完成后，Peer 即可收到来自通道内的 Gossip 消息等。

SignedProposal 及其中的 ChaincodeInvocationSpec、ChaincodeSpec 等结构如下图所示。外框上的粗体是结构类型，灰字是它所在的字段。后文的 list 和 getinfo 命令使用同样的结构，只有蓝色字段的取值不同。

![SignedProposal 的嵌套结构，以 join 为例：头部类型、系统链码名称和参数随命令而变](_images/channel_join_signed_proposal.svg)

三个命令的取值如下表所示，通道 ID 均为空。

命令 | 头部类型 | 系统链码 | 参数
-- | -- | -- | --
join | CONFIG | cscc | JoinChain、初始区块
list | ENDORSER_TRANSACTION | cscc | GetChannels
getinfo | ENDORSER_TRANSACTION | qscc | GetChainInfo、通道名称

执行加入后，用 `peer channel list` 检查目标 Peer 实际加入的通道。

### 列出所加入的通道

list 子命令列出指定的 Peer 节点已经加入的所有应用通道，同样由 Peer 的配置系统链码处理。

```bash
$ peer channel list
Channels peers has joined:
businesschannel
```

列出所加入应用通道的主要过程如下图所示，后文 getinfo 命令的消息往来与此相同。

![list 和 getinfo 的过程：客户端向 Peer 发送签名提案，系统链码处理后直接返回结果，排序节点不参与](_images/channel_list_flow.svg)

过程与加入通道类似，区别有两点：Args 中只有 CSCC.GetChannels 一个参数；通道头部类型为 ENDORSER_TRANSACTION。客户端从 Peer 的回复消息中提取应用通道列表并输出。

### 获取某区块

fetch 子命令获取指定通道的指定区块，并写入本地文件，默认文件名为 `<channelID>_<第一个参数>.block`，例如 `businesschannel_newest.block`。

命令格式为 `peer channel fetch <newest|oldest|config|(number)> [outputfile] [flags]`。

该子命令支持的选项包括：

* -c, --channelID string：所获取的通道的名称；
* --bestEffort：忽略错误，尽力返回区块，默认关闭。

在 CLI 容器中，可以从排序服务取回 `businesschannel` 的第一个和最新区块。下列命令临时切换到排序组织管理员身份，将区块写入容器内的临时目录，然后切回 Org1 管理员身份。

```bash
setOrdererEnvs
peer channel fetch oldest /tmp/businesschannel-oldest.block \
  -c "$APP_CHANNEL" -o "$ORDERER0_URL" \
  --tls --cafile "$ORDERER0_TLS_ROOTCERT"

peer channel fetch newest /tmp/businesschannel-newest.block \
  -c "$APP_CHANNEL" -o "$ORDERER0_URL" \
  --tls --cafile "$ORDERER0_TLS_ROOTCERT"
setEnvs 1 0
```

获取区块的主要过程如下图所示。

![获取区块：客户端向排序节点或 Peer 的 Deliver 服务请求目标区块，获取 config 时先取最新区块](_images/channel_fetch_flow.svg)

主要步骤包括：

* 客户端构造 SeekInfo 结构，用 Start、Stop 指定目标区块。获取 config 时，先取最新区块，从中读出最近一个配置区块的序号，再获取该区块；
* 客户端将 SeekInfo 封装为 Envelope 并签名，头部类型为 DELIVER_SEEK_INFO，通过 deliverClient 经 gRPC 发给排序服务；
* 从 Orderer 获取指定通道的区块后，写到本地文件中。

请求消息的 Envelope 结构如下图所示。

![获取区块的 Envelope：头部类型为 DELIVER_SEEK_INFO，SeekInfo 用 Start 和 Stop 指定区块](_images/channel_fetch_envelope.svg)

### 更新通道配置

`peer channel update` 把配置更新交易提交给排序服务，提交时自动附上当前身份的签名。需要哪些签名由被修改配置项的 `mod_policy` 决定：修改本组织的锚节点，只需该组织管理员签名；增加成员组织，默认需要多数现有组织的管理员签名。

该子命令支持的选项包括：

* -c, --channelID string：所更新通道的名称；
* -f, --file string：指定更新通道所用的交易文件。

本实验的 `make update_anchors` 已为两个组织设置锚节点，完成启动流程后无需重做。旧资料中常见的 `configtxgen -outputAnchorPeersUpdate` 在 Fabric 2.5 中已弃用，在 Fabric 3.x 中已移除。现在的做法是取出当前配置，修改后计算差异，再将差异封装为配置更新交易。下面以为 Org1 增加锚节点 `peer1` 为例。

CLI 容器使用官方 `fabric-peer` 镜像，其中没有 `configtxlator` 和 `jq`，因此计算更新的步骤在主机上完成。先在 CLI 容器内把当前配置取到 `/tmp/channel-artifacts`，对应主机的 `raft/channel-artifacts`：

```bash
peer channel fetch config /tmp/channel-artifacts/config_block.pb \
  -c "$APP_CHANNEL" -o "$ORDERER0_URL" --tls --cafile "$ORDERER0_TLS_ROOTCERT"
```

然后在主机的实验目录下，用 `jq` 和 [Fabric 发布包](../09_fabric_deploy/install_local.md)中的 `configtxlator` 修改配置并计算更新：

```bash
cd raft/channel-artifacts
APP_CHANNEL=businesschannel

# 解码并修改配置
configtxlator proto_decode --input config_block.pb --type common.Block --output config_block.json
jq '.data.data[0].payload.data.config' config_block.json > config.json
jq '.channel_group.groups.Application.groups.Org1MSP.values.AnchorPeers.value.anchor_peers
    += [{"host": "peer1.org1.example.com", "port": 7051}]' config.json > modified_config.json

# 计算差异，封装为配置更新交易
configtxlator proto_encode --input config.json --type common.Config --output config.pb
configtxlator proto_encode --input modified_config.json --type common.Config --output modified_config.pb
configtxlator compute_update --channel_id "$APP_CHANNEL" \
  --original config.pb --updated modified_config.pb --output config_update.pb
configtxlator proto_decode --input config_update.pb --type common.ConfigUpdate --output config_update.json
jq --arg ch "$APP_CHANNEL" '{payload: {header: {channel_header: {channel_id: $ch, type: 2}},
    data: {config_update: .}}}' config_update.json |
  configtxlator proto_encode --type common.Envelope --output config_update_in_envelope.pb
```

最后回到 CLI 容器，签名并提交：

```bash
peer channel update -f /tmp/channel-artifacts/config_update_in_envelope.pb \
  -c "$APP_CHANNEL" -o "$ORDERER0_URL" --tls --cafile "$ORDERER0_TLS_ROOTCERT"
```

更新应用通道的主要过程如下图所示。

![更新通道配置：客户端直接提交给排序节点，校验并排序后写入账本，Peer 再取回配置区块](_images/channel_update_flow.svg)

主要步骤包括：

* 客户端读取指定的配置交易文件，确认通道头部类型为 CONFIG_UPDATE，通道 ID 存在且与命令行参数一致。
* 客户端对配置更新签名，重新构造签名信封结构，通道头部类型仍为 CONFIG_UPDATE。
* 客户端通过 gRPC 发送配置交易到排序服务的 Broadcast 接口。
* Orderer 收到 CONFIG_UPDATE 消息后，进行配置相关处理：
    * 调用 `ProcessConfigUpdateMsg()` 校验更新，计算新配置结构（封装为 CONFIG 类型的信封结构）和对应的序号；
    * 将新的配置信封结构交给共识实现（如 Raft 或 Fabric 3.x 的 BFT）进行排序，并响应客户端；
    * 排序完成后，将新的配置交易写入账本，等待 Peer 节点获取。
* 客户端收到响应时，请求已被接受，排序仍在异步进行。

配置交易的 Envelope 结构如下图所示，其中有两层签名：各组织管理员对配置更新的签名放在 ConfigUpdateEnvelope 中，提交者再对整个 Payload 签名。

![通道配置交易的 Envelope：ConfigUpdateEnvelope 包含配置更新和各组织管理员的签名](_images/channel_update_tx.svg)

### 获取通道基本信息

getinfo 从指定的 Peer 节点获取某个通道的基本信息，包括高度、当前区块哈希和前一区块哈希。

该子命令支持的选项包括：

* -c, --channelID string：所查询通道的名称。

例如，查询默认 Peer 节点上 businesschannel 通道的信息：

```bash
$ peer channel getinfo -c businesschannel
Blockchain info: {"height":7,"currentBlockHash":"bHlVT/swOzeJ8JaTXyhStu40QL4JBxZBD695FISJf2o=","previousBlockHash":"ViDfGewz/GRg3wDz68dtg4s9NNojtq3ciBB4VcpGBuk="}
```

获取通道基本信息的过程与列出通道类似，见上文“列出所加入的通道”中的流程图。通道头部类型同为 ENDORSER_TRANSACTION，但调用的是查询系统链码（QSCC）：Args 第一个参数是 QSCC.GetChainInfo，第二个参数为目标通道的名称。Peer 查询对应账本的基本信息并返回客户端。

### 对通道配置更新添加签名

signconfigtx 为本地的通道配置更新交易添加当前身份的签名，并写回原文件，不访问 Peer 或 Orderer。需要多个组织签名时，各组织管理员依次执行该命令，最后由其中一个组织用 `peer channel update` 提交。

该子命令支持的选项包括：

* -f, --file string：指定所签名的通道配置更新交易文件。

例如，对前面生成的配置更新添加签名：

```bash
$ peer channel signconfigtx -f /tmp/channel-artifacts/config_update_in_envelope.pb
```
