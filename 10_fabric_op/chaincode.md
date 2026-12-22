## 管理链上代码（旧生命周期）

> **历史说明**：本节记录 Fabric 1.x 及未启用 `V2_0` 应用能力的 2.x 通道所用的旧链码生命周期，包括 `peer chaincode install/instantiate/upgrade/list/package/signpackage` 命令和生命周期系统链码（Lifecycle System Chaincode，LSCC）的内部流程。通道启用 `V2_0` 应用能力后，不能再用旧生命周期实例化或升级链码，已部署的链码在 2.x 中仍可调用。Fabric 3.0 移除了旧生命周期，升级前须用新生命周期重新部署全部链码。现行网络应使用 `peer lifecycle chaincode` 命令族，详见 [管理链上代码（Lifecycle）](chaincode_v2.md)。Chaguar（原 Fabric-X）是独立项目，两类命令都不能直接套用，迁移边界见[升级矩阵](upgrade.md)。

如要在本书的 Fabric 3.1.4 网络中动手，请直接从 [链码生命周期练习](chaincode_v2.md) 开始。以下的旧路径、命令和输出用于理解历史实现。

链上代码（Chaincode），简称链码，一般指的是用户编写的用来实现智能合约的应用代码。

链码由 Peer 节点启动，运行在独立的沙盒中，也可以作为外部服务运行，通过 gRPC 协议与 Peer 交互。链码被调用时，按照预定逻辑读取账本状态，计算对账本的更新（读写集合）。

启动 Fabric 网络后，可以通过命令行或 SDK 进行链码调用。

*注：用户链码有别于系统链码（System Chaincode）。系统链码运行在 Peer 进程内，负责系统配置、背书、验证等平台功能，将在后续章节予以介绍。*

### 客户端链码操作命令

旧生命周期的链码子命令包括 install、instantiate、invoke、query、upgrade、list、package、signpackage。package 和 signpackage 是本地操作，其他命令都要创建签名提案消息，发给 Peer 进行背书，获取 ProposalResponse 消息。instantiate、upgrade 和 invoke 还要根据 ProposalResponse 创建交易，发送给 Orderer 排序。

Fabric 3.x 的 `peer chaincode` 只保留 invoke 和 query，用于调用和查询已经提交的链码。

各个命令的功能总结如下表所示：

命令 | 发往组件 | 功能
-- | -- | --
install | Peer 节点 | 将链码信息打包并安装到 Peer（旧生命周期）
query | Peer 节点 | 查询链码
list | Peer 节点 | 列出旧生命周期链码信息，包括某个 Peer 上安装过的链码或通道内实例化过的链码
instantiate | Peer 节点和排序服务 | 在通道中实例化链码（旧生命周期）
invoke | Peer 节点和排序服务 | 调用链码
upgrade | Peer 节点和排序服务 | 升级链码（旧生命周期）
package | 本地操作 | 打包本地链码为部署 Spec 包（旧生命周期）
signpackage | 本地操作 | 为给定链码包添加签名（旧生命周期）

各命令的用法可通过 `peer chaincode <subcommand> --help` 查看。

这些操作管理了链码的整个生命周期，如下图所示。

![旧链码生命周期：源码或打包文件安装到 Peer 后，在通道内实例化或升级，容器停止后在下次调用时重新启动](_images/chaincode_lifecycle.svg)

*适用于 Fabric 1.x，以及未启用 `V2_0` 应用能力的 2.x 通道。*

链码先安装到 Peer 节点，再在 Peer 所属的某个通道内实例化，之后应用可以通过 invoke 或 query 调用链码。链码容器停止后，Peer 会在下次调用时重新启动它。用户还可以将链码升级到新的版本。

后面以 Fabric 1.x 源码自带的 Go 语言 example02 链码为例讲解相关命令。1.0 和 1.1 版本中，它位于 examples/chaincode/go/chaincode_example02。

### 命令选项

链码操作支持如下全局命令选项。

全局选项 | 类型 | 含义
--- | --- | ---
--connTimeout | duration | 客户端连接超时，默认为 `3s`（须带单位）
--keyfile | string | 与排序服务双向 TLS 认证时使用的私钥文件
-o, --orderer | string | 排序服务地址。invoke、instantiate、upgrade 未指定时，从通道配置中获取
--transient | string | JSON 格式的临时数据，仅供 Peer 在背书环节使用
--tls | bool | 连接到排序服务时是否启用 TLS
--cafile | string | 信任的排序服务的 TLS CA 证书，PEM 编码格式
--certfile | string | 与排序服务双向 TLS 认证时使用的证书文件
--clientauth | bool | 与排序服务通信时是否启用双向 TLS 认证
--ordererTLSHostnameOverride | string | 验证排序服务 TLS 证书时，覆盖所校验的主机名

此外，不同子命令还支持一些子选项，常用的如下表所示。

子命令选项 | 类型 | 含义
--- | --- | ---
--collections-config | string | 私有数据集合配置文件（JSON 格式），用于 instantiate 和 upgrade
--connectionProfile | string | 指定连接配置（Connection Profile）文件
-C, --channelID | string | 所面向的通道（无默认值）
-c, --ctor  | string | 指定链码命令的参数信息，JSON 格式，默认为 `{}`
-E, --escc  | string | 指定所用背书系统链码的名称，默认为 `escc`
-l, --lang  | string | 链码实现语言，默认为 `golang`
-n, --name  | string | 链码名称
--peerAddresses | string list | Peer 节点地址；只有 invoke 可以指定多个
--tlsRootCertFiles | string list | 采用 TLS 时，信任的 Peer 的根证书列表，需要跟 Peer 节点地址列表给出的顺序一致
-p, --path  | string | 所操作链码的本地路径，如果是 Go 语言为包路径（相对于 $GOPATH/src），如果是其他语言则为绝对路径
-P, --policy | string  | 链码所关联的背书策略，例如 `-P "OR ('Org1MSP.member','Org2MSP.member')"`
-v, --version | string | install、instantiate、upgrade、package 命令中指定的版本信息
-V, --vscc  | string | 指定所使用验证系统链码的名称，默认为 `vscc`
--waitForEvent | bool | invoke 是否等待交易提交到账本后再返回，默认为 `false`

不同子命令支持的参数如下表所示。

命令 |-C 通道| -c 链码参数| -E escc | -l 语言 | -n 名称 | -o Orderer | -p 路径 | -P policy | -v 版本 | -V vscc |
-- | -- | -- | -- | -- | -- | -- | -- | -- | -- | -- |
install    |不支持| 支持 |不支持 | 支持 |必需|不支持|必需|不支持| 必需 | 不支持 |
instantiate|必需| 必需 |支持 | 支持 |必需|支持|不支持|支持|必需 | 支持 |
invoke     |必需| 必需 |不支持 | 不支持 |必需|支持|不支持|不支持|不支持|不支持 |
query      |必需| 必需 |不支持 | 不支持 |必需|不支持|不支持|不支持|不支持|不支持 |
upgrade    |必需| 必需 |支持 | 支持 |必需|支持|支持|支持| 必需| 支持 |
list      |支持| 不支持 |不支持 | 不支持 |不支持|不支持|不支持|不支持|不支持|不支持 |
package    |不支持| 支持 |不支持 | 支持 |必需|不支持|必需|不支持|必需 | 不支持|
signpackage |不支持| 不支持 |不支持 | 不支持 |不支持|不支持|不支持|不支持|不支持 | 不支持|

其中，“支持”表示可以使用，不指定时采用默认值或自动获取；“不支持”表示该参数对命令不起作用或会报错。install 直接安装打包文件时，无需指定名称、路径和版本；list 查询实例化信息时，必须指定通道；signpackage 只接受输入和输出两个文件名。

### 安装链码

旧生命周期的 install 命令将链码的源码和环境等内容封装为一个链码安装打包文件（Chaincode Install Package，CIP），并传输到指定的 Peer 节点。

此过程只需要跟 Peer 节点打交道，不修改账本状态，也不产生交易。只有安装过链码的节点才能执行链码并进行背书。默认情况下，执行者需要为该 Peer 节点的管理员角色。

例如，采用如下命令可以将 test_cc 链码的 1.0 版本安装到指定的 Peer 节点。

```bash
$ export CORE_PEER_ADDRESS=peer.your_domain.com:7051 # 设置默认的 Peer 地址
$ peer chaincode install \
	-n test_cc \
	-v 1.0 \
	-p github.com/hyperledger/fabric/examples/chaincode/go/chaincode_example02
```

Peer 节点收到请求，检查和解析后将 CIP 文件保存在 `${CORE_PEER_FILESYSTEMPATH}/chaincodes/` 目录下（以 cc_name.version 格式命名，如 /var/hyperledger/production/chaincodes/test_cc.1.0），供后续操作（如重新创建和启动链码容器）使用。

CIP 文件中主要包括如下数据。

* `ChaincodeDeploymentSpec`：链码的源码和一些关联环境，如名称和版本。
* 链码实例化策略。未指定时，默认为通道内任意组织的 MSP 管理员均可实例化。
* 拥有这个链码的实体的证书和签名，可以为空。

其中，ChaincodeDeploymentSpec（CDS）结构最为核心，主要包括 ChaincodeSpec（CS）数据结构（链码部署信息）和 CodePackage（链码源代码相关数据）。实例化和升级命令也使用这两个结构。

链码安装的整体实现流程如下图所示。

![安装链码：客户端把部署规范放进调用 LSCC 的签名提案，Peer 检查后保存到本地，排序节点不参与](_images/chaincode_install_flow.svg)

*适用于 Fabric 1.x，以及未启用 `V2_0` 应用能力的 2.x 通道。*

主要步骤包括：

* 首先是构造带签名的提案结构（SignedProposal）。
    * 调用 `InitCmdFactory()` 方法，初始化 EndorserClient（跟 Peer 通信）、BroadcastClient（跟 Orderer 通信）、Signer（签名操作）等辅助结构体。所有链码子命令都会执行该过程，根据需求初始化不同的结构。
    * 解析命令行参数，判断是从传入的打包文件直接读取 ChaincodeDeploymentSpec（CDS）结构，还是从本地链码源代码构造。
    * 从源代码构造时，先根据命令行中传入的路径、名称等信息生成 ChaincodeSpec（CS）结构，再结合链码包数据生成 ChaincodeDeploymentSpec 结构，传给本地的 `install()` 方法。
    * install 方法构造一个对 LSCC 调用的 ChaincodeSpec 结构，其中，Type 为 ChaincodeSpec_GOLANG，ChaincodeId.Name 为“lscc”，Input 为“install”+ChaincodeDeploymentSpec，再将其封装为 ChaincodeInvocationSpec（CIS）结构。
    * 为 ChaincodeInvocationSpec 添加头部，生成提案（Proposal）结构。通道头部中类型为 ENDORSER_TRANSACTION，通道 ID 为空，TxID 为随机数与签名实体拼接后的哈希值。
    * 对 Proposal 进行签名，转化为一个签名后的提案消息结构 SignedProposal。
* 将带签名的提案结构通过 EndorserClient 经由 gRPC 通道发送给 Peer 的 `ProcessProposal()` 接口。
* Peer 执行 LSCC 的安装逻辑，检查格式、签名和权限等，通过则将链码包保存到本地文件系统。

下图给出了链码安装过程中的 SignedProposal 数据结构。大部分链码操作命令的结构与此类似，差异在于 ChannelHeader 和 ChaincodeSpec 中的参数，即图中的蓝色部分。外框上的粗体是结构类型，灰字是它所在的字段。

![SignedProposal 的嵌套结构，以 install 为例：通道 ID、链码名称和参数随命令而变](_images/chaincode_install_structure.svg)

*适用于 Fabric 1.x，以及未启用 `V2_0` 应用能力的 2.x 通道。*

各命令的取值如下表所示，头部类型均为 ENDORSER_TRANSACTION。

命令 | 通道 ID | 链码名称 | 参数
-- | -- | -- | --
install | 空 | lscc | install、CDS
instantiate | 目标通道 | lscc | deploy、通道 ID、CDS、背书策略、escc、vscc、集合配置
upgrade | 目标通道 | lscc | upgrade，其余与 instantiate 相同
`list --installed` | 空 | lscc | getinstalledchaincodes
`list --instantiated` | 目标通道 | lscc | getchaincodes
invoke、query | 目标通道 | 用户链码 | `-c` 指定的参数

### 实例化链码

旧生命周期的 instantiate 命令通过构造 LSCC 的交易，将安装过的链码在指定通道上实例化，在节点上启动链码容器，并执行初始化操作。实例化链码需要同时跟 Peer 和 Orderer 打交道。

执行 instantiate 命令的用户身份必须满足实例化策略，并且在所指定的通道上拥有写（Write）权限。`-P` 参数指定链码的背书策略（Endorsement Policy），Peer 在提交阶段据此检查链码的交易。

本节不再给出可复制的 `peer chaincode instantiate` 命令。现行网络应按 [管理链上代码（Lifecycle）](chaincode_v2.md) 批准并提交链码定义。

instantiate 命令可以通过 `--collections-config` 参数指定私有数据集合（Private Data Collection），在同一通道内的部分组织之间共享私有数据。该特性在 Fabric 1.1 中为实验特性，1.2 起正式支持。现行生命周期同样使用 `--collections-config`，集合配置随链码定义批准和提交。未配置集合时，写入的状态对通道内所有成员可见。

集合配置文件的一个示例如下所示。注释仅作说明，实际文件须为不含注释的 JSON。

```jsonc
[
	{
		"name": "public", // 集合名称
		"policy": "OR('Org1MSP.member', 'Org2MSP.member')", // 集合成员
		"requiredPeerCount": 1, // 背书节点签名前，至少要把私有数据分发到几个其他节点
		"maxPeerCount": 3, // 最多分发到几个其他节点
		"blockToLive": 99999, // 私有数据保留多少个区块，0 表示永久保留
		"memberOnlyRead": true // 是否只允许集合成员组织的客户端读取私有数据
	},
	{
		"name": "private",
		"policy": "OR('Org1MSP.member')",
		"requiredPeerCount": 1,
		"maxPeerCount": 3,
		"blockToLive": 3,
		"memberOnlyRead": false
	}
]
```

其中定义了 public 和 private 两个集合，分别包括两个组织和单个组织。只有集合成员组织的 Peer 会保存私有数据明文，通道内其他 Peer 只保存哈希值。policy 只支持 OR 语法。memberOnlyRead 为 `false` 时，Peer 不限制客户端读取，需要由链码自行控制访问。

链码实例化实现的整体流程如下图所示。

![实例化链码：一个 Peer 启动链码并背书，客户端组装交易提交排序，各 Peer 验证提交后链码在通道内生效](_images/chaincode_instantiate_flow.svg)

*适用于 Fabric 1.x，以及未启用 `V2_0` 应用能力的 2.x 通道。*

主要步骤包括：

* 首先，类似链码安装命令，创建一个 SignedProposal 消息。LSCC 的 ChaincodeSpec 结构中，Input 包括类型（“deploy”）、通道 ID、ChaincodeDeploymentSpec 结构、背书策略、escc、vscc 和集合配置。
* 调用 EndorserClient，将签名后的 Proposal 发给指定的 Peer 节点（Endorser）的 `ProcessProposal()` 接口进行背书。Peer 模拟运行 LSCC 的调用交易，启动链码容器，成功后返回带有背书签名的 ProposalResponse 消息。
* 根据 ProposalResponse 消息，创建一个 SignedTX（Envelope 结构的交易，带有签名）。
* 使用 BroadcastClient 将交易发给 Orderer。Orderer 在通道内排序并生成区块，由 Peer 获取、验证和提交。

SignedProposal 的结构和取值见上文“安装链码”中的结构图和表。

交易 Envelope 结构如下图所示，蓝色部分取自 Peer 返回的 ProposalResponse，头部和提案载荷取自原提案。invoke 提交的交易也采用这一结构。

![交易的 Envelope：头部和提案载荷取自原提案，执行结果和背书签名取自 ProposalResponse](_images/chaincode_instantiate_Envelope.svg)

Peer 返回的 ProposalResponse 消息定义如下。

```go
type ProposalResponse struct {
	// 消息协议版本
	Version int32 `protobuf:"varint,1,opt,name=version" json:"version,omitempty"`
	// 消息创建时的时间戳
	Timestamp *google_protobuf1.Timestamp `protobuf:"bytes,2,opt,name=timestamp" json:"timestamp,omitempty"`
	// 返回消息，包括状态、消息、元数据载荷等
	Response *Response `protobuf:"bytes,4,opt,name=response" json:"response,omitempty"`
	// 数据载荷，包括提案的哈希值和扩展的行动等
	Payload []byte `protobuf:"bytes,5,opt,name=payload,proto3" json:"payload,omitempty"`
	// 背书信息，包括背书者的证书，以及其对“载荷+背书者证书”的签名
	Endorsement *Endorsement `protobuf:"bytes,6,opt,name=endorsement" json:"endorsement,omitempty"`
}
```

*注：instantiate 命令不能指定实例化策略，该策略在打包时通过 `package` 命令的 `-i` 参数写入链码包。*

### 调用链码

通过 invoke 命令可以调用运行中的链码的方法。`-c` 参数指定的函数名和参数会被传入到链码的 Invoke() 方法进行处理。调用链码操作需要同时跟 Peer 和 Orderer 打交道。

例如，在 peer0 容器中执行如下操作，由 `a` 向 `b` 转账 10 元。命令成功时，日志会显示 `Chaincode invoke successful. result: status:200`。

```bash
$ peer chaincode invoke \
	-o orderer0:7050 \
	-n test_cc \
	-C ${APP_CHANNEL} \
	-c '{"Args":["invoke","a","b","10"]}' \
	--tls \
	--cafile ${ORDERER_TLS_CA}
```

invoke 命令不支持指定链码版本，所调用的版本由通道当前的链码定义决定。

实现上，基本过程如下图所示。

![调用链码：Peer 模拟执行并背书，query 到此结束；invoke 继续组装交易、提交排序，由 Peer 验证后更新世界状态](_images/chaincode_invoke_flow.svg)

*Fabric 2.x 和 3.x 的 `peer chaincode invoke` 和 `query` 沿用这一流程。*

主要步骤包括：

* 首先，创建一个 SignedProposal 消息。根据传入的参数生成 ChaincodeSpec 结构（其中，Input 为传入的调用参数），封装为 ChaincodeInvocationSpec 结构，再结合通道 ID、签名实体等生成 Proposal 结构（通道头部中类型为 ENDORSER_TRANSACTION），并进行签名。
* 调用 EndorserClient，将签名后的 Proposal 发给指定的 Peer 节点（Endorser）的 `ProcessProposal()` 接口进行背书。Peer 模拟运行链码调用交易，成功后返回带有背书签名的 ProposalResponse 消息。指定多个 Peer 时，客户端会检查各响应的载荷是否一致。
* 根据 ProposalResponse 消息，创建一个 SignedTX（Envelope 结构的交易，带有签名）。
* 调用 BroadcastClient 将交易发给 Orderer 排序，由 Peer 获取、验证和提交区块。

在此过程中，发给 Peer 节点的交易提案见“安装链码”中的结构图和表，发给排序服务的交易见“实例化链码”中的 Envelope 结构图。两者的结构不变，只是 ChaincodeSpec 中填写用户链码的名称和调用参数。

invoke 默认在排序服务接受交易后返回，不等待 Peer 验证。未通过验证的交易仍会留在区块中，但不更新世界状态。要确认交易是否生效，可以加上 `--waitForEvent` 参数，或在之后查询状态。

### 查询链码

query 子命令用来查询 Peer 上的账本状态（需要链码支持查询逻辑）。它把签名后的 Proposal 发给指定 Peer 节点的 `ProcessProposal()` 接口，由链码的 `Invoke()` 方法处理 `-c` 指定的参数，再打印返回结果中 proposalResp.Response.Payload 的内容。与 invoke 不同，query 不创建 SignedTX，也不需要与 Orderer 打交道。

例如，实例化时将 `a`、`b` 的余额分别设为 100 和 200。在转账前执行如下命令，查询 `a` 的余额，返回初始值 100。

```bash
$ peer chaincode query \
	-n test_cc \
	-C ${APP_CHANNEL} \
	-c '{"Args":["query","a"]}'
100
```

执行完 a 向 b 转账 10 的交易后，再次查询 `a` 和 `b` 的余额，结果分别为 90 和 210。

### 升级链码

当需要修复链码漏洞或扩展功能时，可以将链码升级到新的版本。旧生命周期先把新版本链码安装到 Peer，再通过 `peer chaincode upgrade` 在通道上启用。升级时会执行新版本的 Init() 方法，需要避免意外改写已有状态。

Fabric 2.5 LTS 和 3.x 则重新打包、安装链码，由各组织批准序列号递增后的新定义，再提交到通道，见 [升级链码](chaincode_v2.md)。

升级的流程与实例化相同，见上文“实例化链码”中的流程图，只是 LSCC 的 ChaincodeSpec 结构中，Input 的类型为“upgrade”。

### 查询链码安装和实例化信息（旧生命周期）

旧生命周期的 list 子命令支持查询某个节点上已经安装的链码信息（--installed）或某个通道内已经实例化的链码信息（--instantiated）。请求发送到 Peer 节点，调用 LSCC 系统链码提供的接口进行查询。现行生命周期中，对应的命令是 `peer lifecycle chaincode queryinstalled` 和 `querycommitted`。

例如，如下命令查询默认 Peer 上安装的链码情况，返回结果显示已安装链码 exp02 的 1.0 版本。

```bash
$ peer chaincode list \
		--installed

Get installed chaincodes on peer:
Name: exp02, Version: 1.0, Path: examples/chaincode/go/chaincode_example02, Id: 08ca675c39a8bae2631847a521fc92e12969fe122bd4a9df0a707cf1059e8730
```

如下命令查询通道 ${APP_CHANNEL} 内实例化的链码情况，返回结果显示已实例化链码 exp02 的 1.0 版本。

```bash
$ peer chaincode list \
		--instantiated \
		-C ${APP_CHANNEL}

Get instantiated chaincodes on channel businesschannel:
Name: exp02, Version: 1.0, Path: examples/chaincode/go/chaincode_example02, Escc: escc, Vscc: vscc
```

实现流程如下图所示。

![查询链码：LSCC 按选项返回本 Peer 已安装的链码或通道内已实例化的链码，排序节点不参与](_images/chaincode_list_flow.svg)

*适用于 Fabric 1.x，以及未启用 `V2_0` 应用能力的 2.x 通道。*

* 首先，根据输入参数创建一个 LSCC 的链码调用规范。LSCC 的 ChaincodeSpec 结构中，Input 参数根据查询类型设置为 getinstalledchaincodes 或 getchaincodes。
* 将调用规范封装为一个 Proposal 结构，头部类型为 ENDORSER_TRANSACTION，通道 ID 设置为空（查询安装信息）或给定的通道（查询实例化信息）。
* 调用 EndorserClient，将签名后的 Proposal 发给指定的 Peer 节点（Endorser）的 `ProcessProposal()` 接口。Peer 运行 LSCC 的相应逻辑，返回 ProposalResponse 消息。
* 客户端解析 ProposalResponse 消息，如果成功则打印查询结果。

### 打包链码和签名

旧生命周期可以将链码相关的数据打包，并由多个拥有者签名。现行生命周期使用 `peer lifecycle chaincode package` 生成 `.tar.gz` 链码包，没有对应的签名命令。

package 命令支持三个特定参数：

* -s, --cc-package：创建可供多方签名的完整打包格式，而不是仅打包 ChaincodeDeploymentSpec 结构。
* -S, --sign：配合 `-s` 使用，用本地的 MSP（core.yaml 中的 `peer.localMspId` 指定）对打包的文件签名。打包时未签名的文件，不能再用 signpackage 添加签名。
* -i, --instantiate-policy string：指定实例化策略，配合 `-s` 使用。未指定时，默认为本地 MSP 的管理员。

例如，通过如下命令创建一个本地的打包文件 ccpack.out。

```bash
$ peer chaincode package \
	-n test_cc -p github.com/hyperledger/fabric/examples/chaincode/go/chaincode_example02 \
	-v 1.0 \
	-s \
	-S \
	-i "AND('Org1MSP.admin')" \
	ccpack.out
```

打包后的文件，也可以直接用于 install 操作，如

```bash
$ peer chaincode install ccpack.out
```

signpackage 命令将当前 MSP 的签名添加到打包文件的签名列表中。

```bash
$ peer chaincode signpackage ccpack.out signedccpack.out
```

使用 `-s` 参数时，打包文件主要包括三部分的信息：

* ChaincodeDeploymentSpec 结构；
* 实例化策略信息；
* 拥有者的签名列表。

实现的整体流程如下：

* 首先会调用 `InitCmdFactory()` 方法初始化 Signer 等结构。打包是本地操作，不需要连接 Endorser 和 Orderer。
* 调用 `getChaincodeSpec()` 方法，解析命令行参数，生成 ChaincodeSpec 结构。
* 根据 ChaincodeSpec 结构，结合链码相关数据构造 ChaincodeDeploymentSpec 结构，并传入 `getChaincodeInstallPackage()` 方法。
* `getChaincodeInstallPackage()` 方法为 ChaincodeDeploymentSpec 结构添加实例化策略和签名信息等，生成一个 SignedChaincodeDeploymentSpec，并进一步作为 Data 生成一个 Envelope 结构，其中 ChannelHeader 指定为 CHAINCODE_PACKAGE。
* 将 Envelope 结构序列化，写到指定的本地文件。

其中，Envelope 结构如下图所示，拥有者的签名写在 OwnerEndorsements 列表中。

![链码打包文件的 Envelope：包含部署规范、实例化策略和拥有者签名列表](_images/chaincode_package_Envelope.svg)

*适用于 Fabric 1.x，以及未启用 `V2_0` 应用能力的 2.x 通道。*
