## 本地启动 Fabric 网络

本节逐一说明如何手动启动各组件，示例基于 Fabric 2.5.17。想直接动手的读者可以先做[容器实验](start_docker.md)。

Fabric 2.3 引入通道参与（channel participation）API，可以在没有系统通道的情况下创建应用通道；Fabric 3.x 已移除系统通道。本节采用这一流程，主要步骤如下：

* **规划初始网络拓扑**：确定联盟成员、排序服务集群和应用通道的初始成员；
* **准备网络配置**：定义组织结构并签发身份证书，生成应用通道的初始区块，并准备后续更新通道配置所需的材料；
* **启动 Orderer 节点**：排序节点使用 `BootstrapMethod: none` 启动，不再依赖系统通道初始区块；
* **启动 Peer 节点**：各组织按预定角色启动自己的 Peer 节点；
* **创建通道**：用 `osnadmin channel join` 提交应用通道的初始区块，将排序节点加入该通道；
* **加入通道**：Peer 节点使用同一个初始区块加入通道。

下图给出从准备网络配置到加入通道各步的先后和所用文件。

![不使用系统通道的网络启动步骤：身份文件用于启动节点，同一个初始区块先后用于创建通道和加入通道](_images/network_bootup.svg)

*适用于 Fabric 2.3 及以上版本。使用系统通道的旧流程还要在启动节点前生成系统通道初始区块、新建通道的交易和锚节点更新交易。*

### 规划初始网络拓扑

示例网络包括 3 个 Orderer 节点、4 个 Peer 节点和 1 个客户端节点。客户端负责生成启动文件，并在网络启动后执行管理命令。

![示例网络的拓扑：3 个排序节点两两互联，两个组织各有 2 个 Peer，都加入 businesschannel](_images/network_topology.svg)

排序服务采用 Raft，所有节点都加入 `businesschannel`。4 个 Peer 分属 Org1 和 Org2，每个组织的 peer0 担任锚节点（Anchor Peer），供其他组织的节点发现本组织的 Peer。

### 准备启动配置文件

启动网络之前，需要准备 MSP 身份文件、TLS 身份文件和应用通道初始区块等，各文件的用途如下表所示。

启动配置 | 使用者 | 依赖文件 | 主要功能
-- | -- | -- | --
MSP 相关文件 `msp/*` | Peer、Orderer、客户端 | crypto-config.yaml | 保存证书、签名私钥等代表实体身份的材料
TLS 相关文件 `tls/*` | Peer、Orderer、客户端 | crypto-config.yaml | 启用 TLS 时用于认证和加密通信
应用通道初始区块文件 `businesschannel.genesis.block` | Orderer、Peer | configtx.yaml | 用于通过 `osnadmin` 创建应用通道，并让 Peer 加入通道
通道配置更新信封（envelope） | 客户端 | 当前通道配置块 | 用于后续更新锚节点、组织、策略等通道配置

#### 生成组织关系和身份证书

Fabric 网络由多个成员组织共同维护，依靠身份完成认证和访问控制。各组织需要提前准备身份文件，并部署到自己的节点和客户端上。

证书和私钥可以由 Fabric CA、企业 PKI 或 OpenSSL 生成。测试网络还可以使用 Fabric 的 `cryptogen` 工具，根据 `crypto-config.yaml` 在本地批量生成。`cryptogen` 不适合生产环境；生产环境应通过 Fabric CA 或企业 PKI 注册、签发并轮换身份。

`crypto-config.yaml` 分为 OrdererOrgs 和 PeerOrgs 两类组织。节点可以在 `Specs` 中逐个列出，也可以用 `Template` 批量生成；`Users` 指定额外生成的普通用户数量。

以下示例定义了一个排序组织 example.com，包括 3 个节点；两个 Peer 组织 org1.example.com 和 org2.example.com，各有 2 个节点和 1 个普通用户：

```yaml
OrdererOrgs:
  - Name: Orderer
    Domain: example.com
    CA:
        Country: US
        Province: California
        Locality: San Francisco
    Specs:
      - Hostname: orderer0
      - Hostname: orderer1
      - Hostname: orderer2
PeerOrgs:
  - Name: Org1
    Domain: org1.example.com
    EnableNodeOUs: true
    CA:
        Country: US
        Province: California
        Locality: San Francisco
    Template:
      Count: 2
    Users:
      Count: 1
  - Name: Org2
    Domain: org2.example.com
    EnableNodeOUs: true
    CA:
        Country: US
        Province: California
        Locality: San Francisco
    Template:
      Count: 2
    Users:
      Count: 1
```

执行如下命令生成身份文件，存放到 `crypto-config` 目录：

```bash
$ cryptogen generate \
    --config=./crypto-config.yaml \
    --output ./crypto-config
```

修改配置后，可以用 `extend` 子命令补充新增的身份：

```bash
$ cryptogen extend \
    --config=./crypto-config.yaml \
    --input ./crypto-config
```

生成的目录结构如下，其中 org2.example.com 与 org1.example.com 相同，此处略去：

```bash
$ tree -L 4 crypto-config
crypto-config
|-- ordererOrganizations
|   `-- example.com
|       |-- ca
|       |   |-- ca.example.com-cert.pem
|       |   `-- priv_sk
|       |-- msp
|       |   |-- admincerts
|       |   |-- cacerts
|       |   `-- tlscacerts
|       |-- orderers
|       |   |-- orderer0.example.com
|       |   |-- orderer1.example.com
|       |   `-- orderer2.example.com
|       |-- tlsca
|       |   |-- priv_sk
|       |   `-- tlsca.example.com-cert.pem
|       `-- users
|           `-- Admin@example.com
`-- peerOrganizations
    |-- org1.example.com
    |   |-- ca
    |   |   |-- ca.org1.example.com-cert.pem
    |   |   `-- priv_sk
    |   |-- msp
    |   |   |-- admincerts
    |   |   |-- cacerts
    |   |   |-- config.yaml
    |   |   `-- tlscacerts
    |   |-- peers
    |   |   |-- peer0.org1.example.com
    |   |   `-- peer1.org1.example.com
    |   |-- tlsca
    |   |   |-- priv_sk
    |   |   `-- tlsca.org1.example.com-cert.pem
    |   `-- users
    |       |-- Admin@org1.example.com
    |       `-- User1@org1.example.com
    `-- org2.example.com
        `-- ...
```

每个节点和用户的目录下都有 `msp` 和 `tls` 两个子目录，分别存放成员身份材料和 TLS 证书、私钥。启用 NodeOUs 的组织通过 `config.yaml` 按证书中的组织单元识别管理员、Peer 和客户端角色，`admincerts` 目录为空。

接下来把身份文件分发到对应位置：

* Orderer 节点：将 `ordererOrganizations/example.com/orderers/ordererX.example.com` 下的 `msp` 和 `tls` 复制到该节点的配置路径（默认为 `/etc/hyperledger/fabric`）；
* Peer 节点：以 Org1 的 peer0 为例，将 `peerOrganizations/org1.example.com/peers/peer0.org1.example.com` 下的 `msp` 和 `tls` 复制到该节点的配置路径（默认同上）；
* 客户端：复制对应用户的目录，例如 Org1 管理员使用 `peerOrganizations/org1.example.com/users/Admin@org1.example.com/`。

#### 生成应用通道初始区块

每个应用通道都有自己的初始区块，其中包括排序服务、应用组织、策略和能力等通道配置。`configtxgen` 工具根据 `configtx.yaml` 生成该区块。

以下配置参考官方示例 `sampleconfig/configtx.yaml` 编写。`MSPDir` 和证书的相对路径以 `configtx.yaml` 所在目录为基准，因此该文件应与 `crypto-config` 放在同一目录：

```yaml
Organizations:
    - &OrdererOrg
        Name: OrdererOrg
        SkipAsForeign: false
        ID: OrdererMSP
        MSPDir: crypto-config/ordererOrganizations/example.com/msp
        Policies:
            Readers:
                Type: Signature
                Rule: "OR('OrdererMSP.member')"
            Writers:
                Type: Signature
                Rule: "OR('OrdererMSP.member')"
            Admins:
                Type: Signature
                Rule: "OR('OrdererMSP.admin')"
        OrdererEndpoints:
            - "orderer0.example.com:7050"
            - "orderer1.example.com:7050"
            - "orderer2.example.com:7050"

    - &Org1
        Name: Org1MSP
        SkipAsForeign: false
        ID: Org1MSP
        MSPDir: crypto-config/peerOrganizations/org1.example.com/msp
        Policies:
            Readers:
                Type: Signature
                Rule: "OR('Org1MSP.admin', 'Org1MSP.peer', 'Org1MSP.client')"
            Writers:
                Type: Signature
                Rule: "OR('Org1MSP.admin', 'Org1MSP.client')"
            Admins:
                Type: Signature
                Rule: "OR('Org1MSP.admin')"
            Endorsement:
                Type: Signature
                Rule: "OR('Org1MSP.member')"
        AnchorPeers:
            - Host: peer0.org1.example.com
              Port: 7051
    - &Org2
        Name: Org2MSP
        SkipAsForeign: false
        ID: Org2MSP
        MSPDir: crypto-config/peerOrganizations/org2.example.com/msp
        Policies:
            Readers:
                Type: Signature
                Rule: "OR('Org2MSP.admin', 'Org2MSP.peer', 'Org2MSP.client')"
            Writers:
                Type: Signature
                Rule: "OR('Org2MSP.admin', 'Org2MSP.client')"
            Admins:
                Type: Signature
                Rule: "OR('Org2MSP.admin')"
            Endorsement:
                Type: Signature
                Rule: "OR('Org2MSP.member')"
        AnchorPeers:
            - Host: peer0.org2.example.com
              Port: 7051
Capabilities:
    Channel: &ChannelCapabilities
        V2_0: true
    Orderer: &OrdererCapabilities
        V2_0: true
    Application: &ApplicationCapabilities
        V2_5: true
Application: &ApplicationDefaults
    ACLs: &ACLsDefault
        _lifecycle/CheckCommitReadiness: /Channel/Application/Writers
        _lifecycle/CommitChaincodeDefinition: /Channel/Application/Writers
        _lifecycle/QueryChaincodeDefinition: /Channel/Application/Writers
        _lifecycle/QueryChaincodeDefinitions: /Channel/Application/Writers
        lscc/ChaincodeExists: /Channel/Application/Readers
        lscc/GetDeploymentSpec: /Channel/Application/Readers
        lscc/GetChaincodeData: /Channel/Application/Readers
        lscc/GetInstantiatedChaincodes: /Channel/Application/Readers
        qscc/GetChainInfo: /Channel/Application/Readers
        qscc/GetBlockByNumber: /Channel/Application/Readers
        qscc/GetBlockByHash: /Channel/Application/Readers
        qscc/GetTransactionByID: /Channel/Application/Readers
        qscc/GetBlockByTxID: /Channel/Application/Readers
        cscc/GetConfigBlock: /Channel/Application/Readers
        cscc/GetChannelConfig: /Channel/Application/Readers
        peer/Propose: /Channel/Application/Writers
        peer/ChaincodeToChaincode: /Channel/Application/Writers
        event/Block: /Channel/Application/Readers
        event/FilteredBlock: /Channel/Application/Readers
    Organizations:
    Policies:
        LifecycleEndorsement:
            Type: ImplicitMeta
            Rule: "MAJORITY Endorsement"
        Endorsement:
            Type: ImplicitMeta
            Rule: "MAJORITY Endorsement"
        Readers:
            Type: ImplicitMeta
            Rule: "ANY Readers"
        Writers:
            Type: ImplicitMeta
            Rule: "ANY Writers"
        Admins:
            Type: ImplicitMeta
            Rule: "MAJORITY Admins"
    Capabilities:
        <<: *ApplicationCapabilities
Orderer: &OrdererDefaults
    OrdererType: etcdraft
    BatchTimeout: 2s
    BatchSize:
        MaxMessageCount: 500
        AbsoluteMaxBytes: 10 MB
        PreferredMaxBytes: 2 MB
    MaxChannels: 0
    EtcdRaft:
        Consenters:
            - Host: orderer0.example.com
              Port: 7050
              ClientTLSCert: crypto-config/ordererOrganizations/example.com/orderers/orderer0.example.com/tls/server.crt
              ServerTLSCert: crypto-config/ordererOrganizations/example.com/orderers/orderer0.example.com/tls/server.crt
            - Host: orderer1.example.com
              Port: 7050
              ClientTLSCert: crypto-config/ordererOrganizations/example.com/orderers/orderer1.example.com/tls/server.crt
              ServerTLSCert: crypto-config/ordererOrganizations/example.com/orderers/orderer1.example.com/tls/server.crt
            - Host: orderer2.example.com
              Port: 7050
              ClientTLSCert: crypto-config/ordererOrganizations/example.com/orderers/orderer2.example.com/tls/server.crt
              ServerTLSCert: crypto-config/ordererOrganizations/example.com/orderers/orderer2.example.com/tls/server.crt
        Options:
            TickInterval: 500ms
            ElectionTick: 10
            HeartbeatTick: 1
            MaxInflightBlocks: 5
            SnapshotIntervalSize: 16 MB
    Organizations:
    Policies:
        Readers:
            Type: ImplicitMeta
            Rule: "ANY Readers"
        Writers:
            Type: ImplicitMeta
            Rule: "ANY Writers"
        Admins:
            Type: ImplicitMeta
            Rule: "MAJORITY Admins"
        BlockValidation:
            Type: ImplicitMeta
            Rule: "ANY Writers"
    Capabilities:
        <<: *OrdererCapabilities
Channel: &ChannelDefaults
    Policies:
        Readers:
            Type: ImplicitMeta
            Rule: "ANY Readers"
        Writers:
            Type: ImplicitMeta
            Rule: "ANY Writers"
        Admins:
            Type: ImplicitMeta
            Rule: "MAJORITY Admins"
    Capabilities:
        <<: *ChannelCapabilities
Profiles:
    TwoOrgsApplicationGenesis:
        <<: *ChannelDefaults
        Capabilities:
            <<: *ChannelCapabilities
        Orderer:
            <<: *OrdererDefaults
            Organizations:
                - *OrdererOrg
            Capabilities:
                <<: *OrdererCapabilities
        Application:
            <<: *ApplicationDefaults
            Organizations:
                - *Org1
                - *Org2
            Capabilities:
                <<: *ApplicationCapabilities
```

`V2_5` 应用能力要求通道内所有 Peer 都运行 Fabric 2.5 或更高版本。排序节点地址在排序组织的 `OrdererEndpoints` 中配置；官方已不推荐全局的 `Orderer.Addresses`，启用 `V3_0` 通道能力后也不能再使用它。

使用其中的 `TwoOrgsApplicationGenesis` 模板生成应用通道的初始区块：

```bash
$ export APP_CHANNEL=businesschannel
$ export APP_CHANNEL_PROFILE=TwoOrgsApplicationGenesis
$ export APP_CHANNEL_GENESIS_BLOCK=${APP_CHANNEL}.genesis.block
$ configtxgen \
    -configPath ./ \
    -channelID ${APP_CHANNEL} \
    -profile ${APP_CHANNEL_PROFILE} \
    -outputBlock ${APP_CHANNEL_GENESIS_BLOCK}
```

将初始区块分发给排序节点管理员和需要加入通道的 Peer 管理员。排序节点启动时不加载该文件，启动后再通过 `osnadmin channel join` 加入通道。

*注：通道名称只能包括小写 ASCII 字母、数字、点和中划线，首字符必须为字母，长度不超过 249 个字符。*

#### 准备锚节点配置更新

锚节点用于通道内跨组织的节点发现。初始锚节点直接在 `configtx.yaml` 的 `AnchorPeers` 中声明；后续修改时，按通道配置更新流程生成更新信封，再用 `peer channel update` 提交，步骤见本节末尾。`configtxgen --outputAnchorPeersUpdate` 已在 Fabric 3.x 中移除，新流程不应依赖它。

### 启动 Orderer 节点

首先，检查配置路径（默认为 `/etc/hyperledger/fabric`）下相关文件是否就绪：

* 节点配置文件 `orderer.yaml`，可参考 `sampleconfig/orderer.yaml`；
* 存放身份信息的 `msp` 和 `tls` 目录；
* 管理端点所需的服务端 TLS 证书，以及调用 `osnadmin` 的客户端 TLS 证书。

排序节点可以通过配置文件或环境变量配置，常见配置如下表所示。

配置（以环境变量为例） | 功能 | 说明
-- | -- | --
`FABRIC_LOGGING_SPEC=info:orderer.common.blockcutter,orderer.operations=warning:orderer.common.cluster=debug`  | 输出日志的级别 | 建议至少为 INFO。可按模块指定，用冒号分隔
ORDERER_GENERAL_LISTENADDRESS=0.0.0.0 | 服务监听的地址 | 默认为 127.0.0.1，只接受本机连接
ORDERER_GENERAL_LISTENPORT=7050 | 服务监听的端口 | 默认为 7050
ORDERER_GENERAL_BOOTSTRAPMETHOD=none | 初始区块的提供方式 | 2.5 默认为 file，须显式设为 none；3.x 默认为 none
ORDERER_CHANNELPARTICIPATION_ENABLED=true | 是否启用通道参与 API | 2.5 默认关闭，使用 `osnadmin` 前须开启；3.x 默认开启
ORDERER_ADMIN_LISTENADDRESS=0.0.0.0:7053 | 管理端点监听地址 | 供 `osnadmin` 连接，默认为 127.0.0.1:9443。不要与业务端口冲突
ORDERER_ADMIN_TLS_ENABLED=true | 是否为管理端点启用 TLS | 建议开启
ORDERER_ADMIN_TLS_PRIVATEKEY=/etc/hyperledger/fabric/admin-tls/server.key | 管理端点 TLS 私钥 | 建议使用独立管理端点证书
ORDERER_ADMIN_TLS_CERTIFICATE=/etc/hyperledger/fabric/admin-tls/server.crt | 管理端点 TLS 证书 | 与 `--ca-file` 信任链匹配
ORDERER_ADMIN_TLS_CLIENTAUTHREQUIRED=true | 是否要求客户端证书 | 管理端点启用 TLS 时必须设为 true
ORDERER_ADMIN_TLS_CLIENTROOTCAS=[/etc/hyperledger/fabric/admin-tls/client-ca.crt] | 管理客户端 TLS 根证书 | 用于验证 `osnadmin` 客户端证书
ORDERER_GENERAL_LOCALMSPID=OrdererMSP | MSP 的 ID | 建议根据实际情况更新
ORDERER_GENERAL_LOCALMSPDIR=/etc/hyperledger/fabric/msp | MSP 文件路径 | 需与 Fabric CA、企业 PKI 或测试用 cryptogen 生成路径一致
ORDERER_GENERAL_TLS_ENABLED=true | 是否启用 TLS | 建议开启，提高安全
ORDERER_GENERAL_TLS_PRIVATEKEY=/etc/hyperledger/fabric/tls/server.key | TLS 开启时指定签名私钥位置 | 需与实际证书路径一致
ORDERER_GENERAL_TLS_CERTIFICATE=/etc/hyperledger/fabric/tls/server.crt| TLS 开启时指定身份证书位置 | 需与实际证书路径一致
ORDERER_GENERAL_TLS_ROOTCAS=[/etc/hyperledger/fabric/tls/ca.crt] | TLS 开启时指定信任的根 CA 证书位置 | 需与实际证书路径一致
ORDERER_GENERAL_CLUSTER_CLIENTPRIVATEKEY=/etc/hyperledger/fabric/tls/server.key | 与其他排序节点进行双向 TLS 认证时的客户端私钥 | 用于 Raft 和 BFT 等集群共识
ORDERER_GENERAL_CLUSTER_CLIENTCERTIFICATE=/etc/hyperledger/fabric/tls/server.crt | 与其他排序节点进行双向 TLS 认证时的客户端证书 | 须与 `configtx.yaml` 中的 `ClientTLSCert` 一致
ORDERER_GENERAL_CLUSTER_ROOTCAS=[/etc/hyperledger/fabric/tls/ca.crt] | 与其他排序节点进行双向 TLS 认证时信任的服务端根证书 | 用于 Raft 和 BFT 等集群共识
ORDERER_OPERATIONS_LISTENADDRESS=127.0.0.1:8443 | 运营管理 REST 服务的监听地址 | 本机调试可开启；远程监控应绑定受控内网地址并启用 operations TLS 与客户端证书
ORDERER_METRICS_PROVIDER=prometheus | 指标的采集方式 | statsd、prometheus 或 disabled

运营管理服务使用独立的监听端口，提供日志级别、指标和健康检查等接口。启用 TLS 后，访问日志和指标接口需要有效的客户端证书；生产环境应由独立 CA 签发这些证书。

执行如下命令启动 Orderer 节点。启动后，节点等待管理员通过 `osnadmin` 将其加入应用通道：

```bash
$ orderer start
...
... Registrar initializing without a system channel, number of application channels: 0, with 0 consensus.Chain(s) and 0 follower.Chain(s)
...
... Beginning to serve requests
```

### 启动 Peer 节点

首先，检查配置路径（默认为 `/etc/hyperledger/fabric`）下相关文件是否就绪：

* 节点配置文件 `core.yaml`，可参考 `sampleconfig/core.yaml`；
* 存放身份信息的 `msp` 和 `tls` 目录。

Peer 节点可以通过配置文件或环境变量配置，常见配置如下表所示。

配置（以环境变量为例） | 功能 | 说明
-- | -- | --
`FABRIC_LOGGING_SPEC=info:msp,gossip=warning:chaincode=debug` | 输出日志的级别 | 建议至少为 INFO。可按模块指定，用冒号分隔
CORE_PEER_ID=peer0.org1.example.com | Peer 的 ID | 不同节点分别指定唯一的 ID
CORE_PEER_LISTENADDRESS=0.0.0.0:7051 | 本地监听服务地址 | 可指定只从某网络地址监听
CORE_PEER_ADDRESS=peer0.org1.example.com:7051 | 供组织内其他节点连接的地址 | 默认为 0.0.0.0:7051，须按节点修改
CORE_PEER_GOSSIP_EXTERNALENDPOINT=peer0.org1.example.com:7051 | 对组织外节点发布的地址 | 不同节点分别指定。不指定时，组织外的节点不会发现该节点
CORE_PEER_GOSSIP_USELEADERELECTION=false | 是否自动选举代表节点 | 默认关闭。不能与 `ORGLEADER` 同时设为 true，否则 Peer 会退出
CORE_PEER_GOSSIP_ORGLEADER=true | 是否作为组织代表节点从排序服务拉取区块 | 默认开启，建议各 Peer 都直接从排序服务接收区块
CORE_PEER_LOCALMSPID=Org1MSP | 所属组织 MSP 的 ID | 不同节点分别指定，根据实际情况更新
CORE_PEER_MSPCONFIGPATH=msp | msp 文件所在的相对路径 | 需与 Fabric CA、企业 PKI 或测试用 cryptogen 生成路径一致
CORE_VM_ENDPOINT=unix:///var/run/docker.sock | Docker 服务地址 | 根据实际情况配置
CORE_VM_DOCKER_HOSTCONFIG_NETWORKMODE=host | 链码容器使用的网络方式 | 链码容器必须能连接到 Peer
CORE_PEER_TLS_ENABLED=true | 是否启用服务端的 TLS | 建议开启，提高安全
CORE_PEER_TLS_CERT_FILE=/etc/hyperledger/fabric/tls/server.crt | TLS 开启时指定服务端身份证书位置 | 需与实际证书路径一致
CORE_PEER_TLS_KEY_FILE=/etc/hyperledger/fabric/tls/server.key | TLS 开启时指定服务端签名私钥位置 | 需与实际证书路径一致
CORE_PEER_TLS_ROOTCERT_FILE=/etc/hyperledger/fabric/tls/ca.crt | TLS 开启时指定信任的服务端根 CA 证书位置 | 需与实际证书路径一致
CORE_OPERATIONS_LISTENADDRESS=127.0.0.1:9443 | 运营管理 REST 服务的监听地址 | 本机调试可开启；远程监控应绑定受控内网地址并启用 operations TLS 与客户端证书
CORE_METRICS_PROVIDER=prometheus | 指标的采集方式 | statsd、prometheus 或 disabled

Peer 的运营管理服务同样使用独立端口，不通过通道 MSP 做访问控制。启用 Prometheus 后，指标由该服务的 `/metrics` 路径提供。

配置完成后，在各服务器上执行如下命令启动 Peer，启动成功后的日志类似于：

```bash
$ peer node start
... Starting peer:
 Version: v2.5.17
 Commit SHA: 432ca1e
 Go version: go1.27.5
 OS/Arch: linux/amd64
 Chaincode:
  Base Docker Label: org.hyperledger.fabric
  Docker Namespace: hyperledger
...
... Started peer with ID=[peer0.org1.example.com], network ID=[dev], address=[peer0.org1.example.com:7051]
```

Peer 启动后会尝试通过 gossip 发现邻居节点，但尚未加入应用通道。

### 创建通道

创建通道就是让排序节点通过管理端点加入应用通道。旧的 `peer channel create` 命令向系统通道提交创建交易，只适用于仍运行系统通道的 Fabric 2.x 网络，在 3.x 中已弃用。

每个排序节点管理员使用 `osnadmin channel join` 将节点加入通道。以下示例先加入 `orderer0`，再按相同方式加入其他排序节点：

```bash
$ APP_CHANNEL=businesschannel
$ APP_CHANNEL_GENESIS_BLOCK=${APP_CHANNEL}.genesis.block
$ OSN_TLS_CA_ROOT_CERT=/etc/hyperledger/fabric/admin-tls/tls-ca.crt
$ ADMIN_TLS_SIGN_CERT=/etc/hyperledger/fabric/admin-tls/client.crt
$ ADMIN_TLS_PRIVATE_KEY=/etc/hyperledger/fabric/admin-tls/client.key

$ osnadmin channel join \
    --channelID ${APP_CHANNEL} \
    --config-block ${APP_CHANNEL_GENESIS_BLOCK} \
    -o orderer0.example.com:7053 \
    --ca-file ${OSN_TLS_CA_ROOT_CERT} \
    --client-cert ${ADMIN_TLS_SIGN_CERT} \
    --client-key ${ADMIN_TLS_PRIVATE_KEY}
```

Raft 配置包含 3 个共识节点（consenter）时，至少要有 2 个加入，通道才能处理交易。可使用如下命令查看排序节点上的通道状态：

```bash
$ osnadmin channel list \
    --channelID ${APP_CHANNEL} \
    -o orderer0.example.com:7053 \
    --ca-file ${OSN_TLS_CA_ROOT_CERT} \
    --client-cert ${ADMIN_TLS_SIGN_CERT} \
    --client-key ${ADMIN_TLS_PRIVATE_KEY}
```

### 加入通道

在客户端分别使用 Org1 和 Org2 的管理员身份，依次让两个组织的 Peer 加入应用通道。每次操作都要指定目标 Peer 的地址和应用通道初始区块。以 Org1 的 peer0 为例：

```bash
$ CORE_PEER_LOCALMSPID="Org1MSP" \
    CORE_PEER_MSPCONFIGPATH=/etc/hyperledger/fabric/crypto-config/peerOrganizations/org1.example.com/users/Admin@org1.example.com/msp \
    CORE_PEER_ADDRESS=peer0.org1.example.com:7051 \
    CORE_PEER_TLS_ENABLED=true \
    CORE_PEER_TLS_ROOTCERT_FILE=/etc/hyperledger/fabric/crypto-config/peerOrganizations/org1.example.com/peers/peer0.org1.example.com/tls/ca.crt \
    peer channel join \
    -b ${APP_CHANNEL_GENESIS_BLOCK}
...
... Successfully submitted proposal to join channel
```

加入后，Peer 会连接到通道配置中的排序服务，开始接收区块。通过 gossip 分发区块的方式已被弃用，未来版本可能移除。生产环境建议让每个 Peer 直接从排序服务接收区块，即在 `core.yaml` 中设置：

```yaml
peer:
  gossip:
    useLeaderElection: false
    orgLeader: true
    state:
      enabled: false
  deliveryclient:
    blockGossipEnabled: false
```

其中 `blockGossipEnabled` 在 2.5 中默认为 true，需要显式关闭。

### 更新锚节点配置

通道配置记录了各组织的锚节点列表。Peer 通过访问其他组织的锚节点，获取这些组织的 Peer 信息。

组织管理员修改锚节点时，先获取最新配置块并解码为 JSON，修改 `Application` 组内本组织的 `AnchorPeers`，再计算配置更新，封装为更新信封并提交。例如，生成 `${UPDATE_ANCHOR_ORG1_TX}` 后执行：

```bash
$ CORE_PEER_LOCALMSPID="Org1MSP" \
    CORE_PEER_MSPCONFIGPATH=/etc/hyperledger/fabric/crypto-config/peerOrganizations/org1.example.com/users/Admin@org1.example.com/msp \
    peer channel update \
    -o orderer0.example.com:7050 \
    -c ${APP_CHANNEL} \
    -f ${UPDATE_ANCHOR_ORG1_TX} \
    --tls \
    --cafile /etc/hyperledger/fabric/crypto-config/ordererOrganizations/example.com/orderers/orderer0.example.com/msp/tlscacerts/tlsca.example.com-cert.pem
```

更新生效后，同一通道内不同组织的 Peer 可以通过 gossip 相互发现和通信。
