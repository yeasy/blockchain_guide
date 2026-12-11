## 使用多通道

### 查看实验网络中的通道

在 [Fabric 3.1.4 实验](../09_fabric_deploy/start_docker.md) 创建并加入通道后，请在同一个示例目录运行下面两条命令。

```bash
docker exec fabric-cli bash -lc \
  'cd /tmp && source scripts/func.sh && setEnvs 1 0 && peer channel list'
make -j1 test_channel_getinfo
```

第一条命令应在 Org1 的第一个 Peer 上显示 `businesschannel`。第二条返回各 Peer 看到的账本高度与区块哈希，账本高度会随着交易和配置变更增长。初始实验只有一个应用通道。下面介绍的是命令如何工作，以及如何在自建网络中管理多个通道。

### 通道操作命令

命令行下 `peer channel` 命令支持包括 create、fetch、join、list、update、getinfo、signconfigtx 等子命令。其中，create 是带系统通道旧网络中的创建方式；Fabric 2.3+ 推荐使用 `osnadmin channel` 和 Channel Participation API 创建、加入、列出和移除排序节点上的应用通道。fetch、update 命令主要与排序服务打交道；join、list、getinfo 与 Peer 节点打交道，signconfigtx 为本地处理。

各个命令的功能如下表所示：

命令 | 发往组件 | 功能
-- | -- | --
create | 排序服务 | 在带系统通道的旧网络中创建一个新的应用通道；Fabric 3.x 不支持该流程。
fetch | 排序服务 | 从排序服务获取指定区块。
update | 排序服务 | 更新通道的配置信息，如组织、锚节点配置等。
join  | Peer 节点 | 将 Peer 节点加入到某个应用通道中。
list | Peer 节点 | 列出 Peer 已经加入的所有的应用通道。
getinfo | Peer 节点 | 获取通道的基本信息，包括高度、当前 Hash、前导区块 Hash。
signconfigtx | 本地操作 | 为本地的通道配置更新添加签名。

可以通过 `peer channel <subcommand> --help` 来查看具体的命令使用说明。

### 命令选项

`peer channel` 命令支持的全局选项如下。

全局选项 | 类型 | 含义
--- | --- | ---
--connTimeout | duration | 客户端连接超时，默认为 `3s`（duration 类型，须写成 `3s` 这类带单位的形式）
--keyfile | string | 与排序服务双向 TLS 认证时使用的私钥文件
-o, --orderer | string | Orderer 服务地址
--tls | bool | 连接到 Orderer 服务时是否启用 TLS
--cafile | string | 信任的排序服务的 TLSCA 证书，PEM 编码格式
--certfile | string | 与排序服务双向 TLS 认证时使用的证书文件
--clientauth | bool | 与排序服务通信时是否启用双向 TLS 认证
--ordererTLSHostnameOverride | string | 验证 Orderer TLS 时候覆盖所校验的主机名

默认情况下，客户端会从环境变量中读取操作的 Peer 地址和客户端身份信息，因此需要提前指定。

在实验目录运行 `make cli` 进入 CLI 容器，然后执行下列命令。示例脚本的 `setEnvs 1 0` 使用 Org1 管理员身份连接该组织的第一个 Peer，并从挂载的测试证书材料载入信任链。地址、身份和路径都对应本实验网络。

```bash
cd /tmp
source scripts/func.sh
setEnvs 1 0
peer channel list
```

后文直接调用 `peer` 的示例沿用这个 CLI 上下文；自行配置的网络请使用自己的节点地址、MSP 和 TLS 根证书。

### 创建通道

Fabric 2.3 之后推荐使用 **Channel Participation API** 创建应用通道：先用 `configtxgen -outputBlock` 生成应用通道的创世块，再用 `osnadmin channel join` 让各个排序节点加入该通道。Fabric 3.x 已不支持系统通道，依赖系统通道的 `peer channel create` 和 `configtxgen -outputCreateChannelTx` 只能作为 2.x 旧网络的历史流程理解。

实验的创建与加入步骤见 [容器方式启动 Fabric 网络](../09_fabric_deploy/start_docker.md)。如果要自行生成初始区块和管理证书，可阅读 [手动部署参考](../09_fabric_deploy/start_local.md)。

#### 旧系统通道的创建方式

旧 create 子命令由拥有创建通道权限的组织管理员调用，在带系统通道的排序服务上创建新的应用通道，需要提供排序服务地址。

该子命令支持选项包括：

* -c, --channelID string：所创建通道的名称；
* -f, --file string：指定创建通道所用的交易文件；
* --outputBlock string：创建通道成功后，将初始区块写到本地指定文件，默认为 ./<channelID>.block；
* -t, --timeout duration：创建超时，默认为 10 秒（`10s`）。

旧流程一般通过提前创建的通道配置交易文件来指定配置信息。如果不指定通道配置文件，则默认采用 SampleConsortium 配置和本地的 MSP 组织来构造配置交易结构。

带系统通道的旧创建过程如下图所示。

![创建应用通道过程](_images/channel_create_flow.png)

旧流程主要步骤包括：

* 客户端调用 sendCreateChainTransaction()，检查指定的配置交易文件，或者利用默认配置，构造一个创建应用通道的配置交易结构，封装为 Envelope，指定 channel 头部类型为 CONFIG_UPDATE。
* 客户端发送配置交易到排序服务。
* Orderer 收到 CONFIG_UPDATE 消息后，检查指定的通道还不存在，则开始创建通道，并构造该应用通道的初始区块。
    * Orderer 首先检查通道应用（Application）配置中的组织都在创建的联盟（Consortium）配置组织中。
    * 之后从系统通道中获取 Orderer 相关的配置，并创建应用通道配置，对应 mod_policy 为系统通道配置中的联盟指定信息。该步骤仅适用于 Fabric 2.x 的旧系统通道网络。
    * 接下来根据 CONFIG_UPDATE 消息的内容更新获取到的配置信息。所有配置发生变更后版本号都要更新。
    * 创建签名 Proposal 消息（头部类型为 ORDERER_TRANSACTION），发送到排序服务共识实现，指定目标为系统通道；
    * Orderer 从共识实现收到对应消息，初始化本地账本结构，完成应用通道的创建过程。
* 客户端从 Orderer Deliver gRPC 服务获取应用通道的初始区块（具体过程类似 fetch 命令），请求类型为 CONFIG_UPDATE，负载为 SeekInfo。
* 客户端将收到的区块写入到本地的 chainID + `.block` 文件。这个文件后续会被需要加入到通道的节点使用。

其中，最关键的数据结构是配置交易相关的 Envelope 结构，如下图所示。

![通道配置交易结构](_images/channel_create_tx.png)

### 加入通道

join 子命令会让指定的 Peer 节点加入到指定的应用通道。需要提前拥有所加入应用通道的初始区块文件，并且只有属于通道的某个组织的管理员身份可以成功执行该操作。加入通道命令主要通过调用 Peer 的配置系统链码进行处理。

实验脚本让四个 Peer 使用同一份应用通道初始区块加入 `businesschannel`。以下命令说明加入单个节点时如何传入该区块。在已经加入通道的 Peer 上，无须重复执行。

该子命令支持选项包括：

* -b, --blockpath string：指定初始区块文件的路径

```bash
peer channel join -b "/tmp/channel-artifacts/${APP_CHANNEL_BLOCK}"
```

加入应用通道的主要过程如下图所示。

![加入应用通道过程](_images/channel_join_flow.png)

主要步骤包括：

* 客户端首先创建一个 ChaincodeSpec 结构，其 input 中的 Args 第一个参数是 CSCC.JoinChain（指定调用配置链码的操作），第二个参数为所加入通道的配置区块。
* 利用 ChaincodeSpec 构造一个 ChaincodeInvocationSpec 结构。
* 利用 ChaincodeInvocationSpec，创建 Proposal 结构并进行签名，channel 头部类型为 CONFIG。
* 客户端通过 gRPC 将 Proposal 签名后发给 Endorser（所操作的 Peer），调用 `ProcessProposal(ctx context.Context, in *SignedProposal, opts ...grpc.CallOption) (*ProposalResponse, error)` 方法进行处理，主要通过配置系统链码从配置区块中读取通道内已有成员的 TLS CA 根证书，加入到本地的根证书信任结构中，并进行本地链结构的初始化工作。
* 初始化完成后，即可收到来自通道内的 Gossip 消息等。

其中，比较重要的数据结构包括 ChaincodeSpec、ChaincodeInvocationSpec、Proposal 等，它们的具体结构如下图所示。

![加入通道时的 Signed Proposal 结构](_images/channel_join_signed_proposal.png)

执行加入后，用 `peer channel list` 检查目标 Peer 的实际通道成员关系。

### 列出所加入的通道

list 子命令会列出指定的 Peer 节点已经加入的所有应用通道的列表。它由 Peer 的配置系统链码处理。

在已配置好节点地址和管理员身份的 CLI 容器中，可以列出指定 Peer 已加入的通道。

```bash
$ peer channel list
Channels peers has joined to:
   businesschannel
```

列出所加入应用通道的主要过程如下图所示。

![列出所加入应用通道过程](_images/channel_list_flow.png)

主要步骤包括：

* 客户端首先创建一个 ChaincodeSpec 结构，其 input 中的 Args 第一个参数是 CSCC.GetChannels（指定调用配置链码的操作）。
* 利用 ChaincodeSpec 构造一个 ChaincodeInvocationSpec 结构。
* 利用 ChaincodeInvocationSpec，创建 Proposal 结构并进行签名，channel 头部类型为 ENDORSER_TRANSACTION。
* 客户端通过 gRPC 将 Proposal 发给 Endorser（所操作的 Peer），调用 `ProcessProposal(ctx context.Context, in *SignedProposal, opts ...grpc.CallOption) (*ProposalResponse, error)` 方法进行处理，主要是通过配置系统链码查询本地链信息并返回。
* 命令执行成功后，客户端会收到来自 Peer 端的回复消息，从其中提取出应用通道列表信息并输出。

其中，比较重要的数据结构同样也包括 ChaincodeSpec、ChaincodeInvocationSpec、Proposal 等，注意 channel 头部类型和 ChaincodeSpec 结构中数据与加入通道的消息中略有差异。

![列出通道时的 Signed Proposal 结构](_images/channel_list_signed_proposal.png)

### 获取某区块

fetch 子命令会向排序服务进行查询，获取到指定通道的指定区块。并将收到的区块写入到本地的文件（默认为 chainID_序号.block）。

命令格式为 `peer channel fetch <newest|oldest|config|(number)> [outputfile] [flags]`。

该子命令支持选项包括：

* -c, --channelID string：所获取的通道的名称；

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

![获取区块过程](_images/channel_fetch_flow.png)

主要步骤包括：

* 客户端构造 SeekInfo 结构，该结构可以指定要获取的区块范围。这里 Start、Stop 指定为目标区块；
* 客户端利用 SeekInfo 结构，构造 Envelope 并进行签名，通过 deliverClient 经 gRPC 通道发给排序服务接口；
* 从 Orderer 获取指定通道的区块后，写到本地文件中。

其中，比较重要的数据结构包括 SeekInfo、Envelope 结构等，它们的具体结构如下图所示。

![获取区块的请求消息](_images/channel_fetch_envelope.png)

### 更新通道配置

`peer channel update` 将由相关组织签名的配置更新发给排序服务。本实验的 `make update_anchors` 会为两个组织提交锚节点配置更新，完成启动流程后无需重做。

该命令执行也需要提前创建的通道更新配置交易文件来指定配置信息。

该子命令支持选项包括：

* -c, --channelID string：所更新通道的名称；
* -f, --file string：指定更新通道所用的交易文件。

`configtxgen --outputAnchorPeersUpdate` 在 Fabric 2.5 中已弃用，在 Fabric 3.x 中已移除。下面保留的是旧网络的命令示意。新版本在获取当前配置后计算配置差异，再将差异封装为已签名的通道配置更新并提交。

```bash
$ configtxgen \
    -profile ${APP_CHANNEL_PROFILE} \
    -outputAnchorPeersUpdate ./update_anchors.tx \
    -channelID businesschannel \
    -asOrg Org1MSP
$ peer channel update \
    -c businesschannel \
    -o orderer:7050 \
    -f ./update_anchors.tx
```

更新应用通道的主要过程如下图所示。

![更新应用通道过程](_images/channel_update_flow.png)

主要步骤包括：

* 客户端读取指定的配置交易文件，构造一个更新应用通道的配置交易信封结构，确认通道头部类型为 CONFIG_UPDATE，通道 ID 存在且与命令行参数一致。
* 客户端对更新信封结构进行签名，最终构造签名信封结构，通道头部类型为 CONFIG_UPDATE。
* 客户端通过 gRPC 发送配置交易到排序服务的 Broadcast 接口。
* Orderer 收到 CONFIG_UPDATE 消息后，判断是配置消息，则进行配置相关处理：
    * 调用 ProcessConfigUpdateMsg() 尝试接受配置，计算新配置结构（封装为 CONFIG 类型的信封结构）和对应的序号；
    * Orderer 将新的配置信封结构发送给当前排序服务共识实现（如 Raft 或 Fabric 3.x 的 BFT）进行排序，并响应客户端答复；
    * 排序完成后，Orderer 将新的配置交易存放到账本结构中等待 Peer 节点获取。
* 客户端在发出请求后会接收到响应，但实际请求仍在 Orderer 端异步进行。

其中，最关键的数据结构是配置交易相关的 Envelope 结构，如下图所示。

![通道配置交易结构](_images/channel_update_tx.png)

### 获取通道基本信息

getinfo 可以向指定的 Peer 节点获取某个通道的基本信息，包括高度、当前 Hash、前导区块 Hash 等。

该子命令支持选项包括：

* -c, --channelID string：所获取信息的通道的名称。

例如，查询默认 Peer 节点上 businesschannel 通道的信息：

```bash
$ peer channel getinfo -c businesschannel
Blockchain info: {"height":7,"currentBlockHash":"bHlVT/swOzeJ8JaTXyhStu40QL4JBxZBD695FISJf2o=","previousBlockHash":"ViDfGewz/GRg3wDz68dtg4s9NNojtq3ciBB4VcpGBuk="}
```

获取通道基本信息的主要过程如下图所示。

![获取通道基本信息过程](_images/channel_getinfo_flow.png)

主要步骤包括：

* 客户端首先创建一个 ChaincodeSpec 结构，其 input 中的 Args 第一个参数是 QSCC.GetChainInfo（指定调用查询系统链码的操作），第二个参数为目标通道的名称；
* 利用 ChaincodeSpec 构造一个 ChaincodeInvocationSpec 结构；
* 利用 ChaincodeInvocationSpec，创建 Proposal 结构并进行签名，channel 头部类型为 ENDORSER_TRANSACTION。
* 客户端通过 gRPC 将 Proposal 签名后发给 Endorser（所操作的 Peer），调用 `ProcessProposal(ctx context.Context, in *SignedProposal, opts ...grpc.CallOption) (*ProposalResponse, error)` 方法进行处理，主要通过查询系统链码（QSCC）获取对应账本的基本信息并返回客户端。

其中，比较重要的数据结构包括 ChaincodeSpec、ChaincodeInvocationSpec、Proposal 等，它们的具体结构如下图所示。

![获取通道基本信息时的 Signed Proposal 结构](_images/channel_getinfo_signed_proposal.png)

### 对通道配置更新添加签名

signconfigtx 可以为本地的通道更新交易进行签名，属于客户端本地操作，不跟 Peer 或 Orderer 打交道。

该子命令支持选项包括：

* -f, --file string：指定所签名的通道配置更新交易文件。

例如，对本地的通道配置更新添加签名。

```bash
$ peer channel signconfigtx -f config_delta_env.pb
```
