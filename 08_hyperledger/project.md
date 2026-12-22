## 顶级项目介绍

超级账本项目的代码主要托管在 [GitHub 的 hyperledger 组织](https://github.com/hyperledger/)和相关 LFDT 组织下，完整清单见 [LFDT 项目目录](https://www.lfdecentralizedtrust.org/projects)。下表按进入社区的时间列出本章介绍的项目及其现状。

| 项目 | 定位 | 进入社区 | 现状 |
|---|---|---|---|
| [Fabric](https://github.com/hyperledger/fabric) | 许可型分布式账本平台 | 2016 年 3 月 | 已毕业 |
| [Sawtooth](https://github.com/hyperledger-archives/sawtooth-core) | 分布式账本平台 | 2016 年 4 月 | 已归档 |
| [Explorer](https://github.com/hyperledger-labs/blockchain-explorer) | 区块链浏览器 | 2016 年 8 月 | 转入 Labs 后仓库已归档 |
| [Iroha](https://github.com/hyperledger-iroha/iroha) | 分布式账本平台 | 2016 年 10 月 | 已毕业 |
| [Cello](https://github.com/hyperledger-cello/cello) | 区块链网络部署与管理 | 2017 年 1 月 | 2025 年 5 月转入 Labs |
| [Indy](https://github.com/hyperledger-indy/indy) | 去中心化身份账本 | 2017 年 3 月 | 已毕业 |
| [Composer](https://github.com/hyperledger/composer) | Fabric 应用开发框架 | 2017 年 3 月 | 已归档 |
| [Burrow](https://github.com/hyperledger-archives/burrow) | 支持以太坊虚拟机的许可链 | 2017 年 4 月 | 已归档 |
| [Quilt](https://github.com/hyperledger-archives/quilt) | Interledger 协议的 Java 实现 | 2017 年 10 月 | 已归档 |
| [Caliper](https://github.com/hyperledger-caliper/caliper) | 性能测试工具 | 2018 年 3 月 | 已转入 Labs |
| [Ursa](https://github.com/hyperledger-archives/ursa) | 密码学组件库 | 2018 年 11 月 | 已归档 |
| [Grid](https://github.com/hyperledger-archives/grid) | 供应链应用框架 | 2018 年 12 月 | 已归档 |
| [Transact](https://github.com/hyperledger-archives/transact) | 交易执行引擎 | 2019 年 5 月 | 已归档 |
| [Aries](https://www.lfdecentralizedtrust.org/projects/aries) | 数字身份客户端组件 | 2019 年 5 月 | 已归档 |
| [Besu](https://github.com/besu-eth/besu) | 以太坊客户端 | 2019 年 8 月 | 已毕业 |
| [Avalon](https://github.com/hyperledger-archives/avalon) | 链下可信计算 | 2019 年 9 月 | 已归档 |

下图沿用早期的分类方式，把这些项目分为平台框架、工具和类库三类，并按现状排列。4 个已毕业的项目都是平台框架，转入 Labs 的 3 个都是工具，类库已全部归档。

![Hyperledger 项目的分类与现状：已毕业 4 个、转入 Labs 3 个、已归档 9 个](_images/top_projects.svg)

LFDT 的[项目生命周期](https://lf-decentralized-trust.github.io/governance/governing-documents/project-lifecycle/)包括四种状态：

* 孵化（Incubation）：新项目向 LFDT 技术咨询委员会（Technical Advisory Council，TAC）提交提案，说明目的、范围、维护者和开发计划，评审通过后进入孵化；
* 毕业（Graduated）：满足孵化退出条件后，可以申请毕业；
* 休眠（Dormant）：正常开发暂停、放缓，或项目准备弃用。休眠满 6 个月自动归档，恢复开发则重新进入孵化；
* 归档（Archived）：不再开发。如需恢复，须重新提交提案，并从孵化开始。

TAC 在年度评审中决定项目维持、升级还是降级；如果项目难以满足当前状态的要求，年中更新时也会重新评估。LFDT Labs 用于承载实验性项目，不在上述四种状态之内。

### Fabric 项目

<img src="_images/fabric.png" width="220" alt="Hyperledger Fabric 标志">

[Fabric](https://github.com/hyperledger/fabric) 的初始代码主要来自 IBM 和 Digital Asset，2016 年 3 月底获准进入孵化，是最早加入超级账本的项目。

Fabric 是较早面向联盟链的开源平台，使用 Go 语言实现。它采用可插拔、可扩展的架构，参与组织可以通过权限管理控制对共享账本的访问。项目还包括 [Fabric CA](https://github.com/hyperledger/fabric-ca)、[Fabric Gateway](https://github.com/hyperledger/fabric-gateway) 和多语言客户端库等子项目。

Fabric 2.5.x 是长期支持版本线；3.x 是主要的功能版本线，其中 3.0 引入拜占庭容错（BFT）排序服务，并移除了系统通道等在 2.x 中已弃用的机制。两条线都在发布维护版本，生产网络应根据官方发布说明和升级文档选择。

### Sawtooth 项目

<img src="_images/sawtooth.png" width="220" alt="Hyperledger Sawtooth 标志">

[Sawtooth](https://github.com/hyperledger-archives/sawtooth-core) 由 Intel 等企业于 2016 年 4 月提交到社区，是以 Python 为主实现的分布式账本平台。

它支持多种共识算法，其中时间流逝证明（Proof of Elapsed Time，PoET）利用 Intel 芯片的可信执行环境，以较低能耗选出出块节点。开发者可以用交易族（Transaction Family）定义应用逻辑。

应维护者请求，Sawtooth 于 2024 年 2 月归档，后续维护转到 [Splinter 社区](https://github.com/splintercommunity/sawtooth-core/)。

### Iroha 项目

<img src="_images/iroha.png" width="220" alt="Hyperledger Iroha 标志">

[Iroha](https://github.com/hyperledger-iroha/iroha) 由 Soramitsu 等企业于 2016 年 10 月提交到社区，是面向许可链和联盟链的账本平台，提供账户与资产管理、链上权限和智能合约。

第一代 Iroha 1 使用 C++ 实现，主仓库现已改用 Rust。同一套代码支持两种部署：Iroha 2 用于自建的许可链或联盟链，Iroha 3 面向 SORA Nexus 网络。仓库同时提供 Swift 和 Android SDK，延续了对移动端的支持。

### Explorer 项目

<img src="_images/explorer.png" width="220" alt="Hyperledger Explorer 标志">

Explorer 由 Intel、DTCC、IBM 等企业于 2016 年 8 月提交到社区，是基于 Node.js 的区块链浏览器。用户可以在 Web 界面查看底层区块链的区块个数、交易情况和网络状况。

项目后来转入 LFDT Labs，[代码仓库](https://github.com/hyperledger-labs/blockchain-explorer)已于 2026 年 2 月归档，仅供只读访问。

### Cello 项目

<img src="_images/cello.png" width="220" alt="Hyperledger Cello 标志">

[Cello](https://github.com/hyperledger-cello/cello) 由笔者领导的 IBM 技术团队于 2017 年 1 月贡献到社区，定位为区块链网络的操作系统，用于自动化部署和运行时管理。应用开发者无需自行搭建和维护底层平台，已有企业基于它构建了区块链即服务（Blockchain-as-a-Service，BaaS）平台。

Cello 主要使用 Python 和 JavaScript 开发，支持裸机、虚拟机、容器云（包括 Swarm、Kubernetes）等基础设施。2025 年 5 月，TAC 投票决定将 Cello 转入 LFDT Labs；早期的数据分析仓库 [cello-analytics](https://github.com/hyperledger-cello/cello-analytics) 已归档。

### Indy 项目

<img src="_images/indy.png" width="220" alt="Hyperledger Indy 标志">

[Indy](https://github.com/hyperledger-indy/indy) 由 Sovrin 基金会发起，2017 年 3 月底加入超级账本。它是为去中心化身份设计的分布式账本，用于登记去中心化标识符（DID），并支持保护隐私的可验证凭证。

项目主要使用 Python 开发，核心仓库包括账本节点 indy-node、共识实现 indy-plenum 和账本访问库 indy-vdr。早期的 indy-sdk、indy-crypto 和 indy-agent 已归档。

### Composer 项目

<img src="_images/composer.png" width="220" alt="Hyperledger Composer 标志">

[Composer](https://github.com/hyperledger/composer) 由 IBM 团队于 2017 年 3 月底贡献到社区，用于辅助开发 Fabric 应用。开发者使用 JavaScript 定义应用逻辑，再加上资源、参与者、交易等模型和访问规则，即可生成 Fabric 链码。

项目主要使用 Node.js 开发，2019 年 8 月起不再开发新功能，仓库后来归档。

### Burrow 项目

<img src="_images/burrow.png" width="220" alt="Hyperledger Burrow 标志">

[Burrow](https://github.com/hyperledger-archives/burrow) 由 Monax、Intel 等企业于 2017 年 4 月提交到社区，前身为 eris-db，使用 Go 语言实现，现已归档。

Burrow 是支持以太坊虚拟机的许可型智能合约平台，采用 Tendermint 共识，并提供权限管理。

### Quilt 项目

<img src="_images/quilt.png" width="220" alt="Hyperledger Quilt 标志">

[Quilt](https://github.com/hyperledger-archives/quilt) 由 NTT、Ripple 等企业于 2017 年 10 月提交到社区。它是 Interledger 协议的 Java 实现，用于在不同账本之间转账。项目已于 2022 年归档。

### Caliper 项目

<img src="_images/caliper.png" width="220" alt="Hyperledger Caliper 标志">

[Caliper](https://github.com/hyperledger-caliper/caliper) 由华为于 2018 年 3 月提交到社区，是基于 Node.js 的区块链性能测试工具，可以测量吞吐量、延迟、成功率和资源使用率。

Caliper 早期支持 Fabric、Sawtooth、Burrow 等多个平台，当前版本仅列出对 Fabric 2.x 的支持。TAC 在 2026 年 1 月的会议纪要中记录，项目已转入 LFDT Labs。

### Ursa 项目

<img src="_images/ursa.png" width="220" alt="Hyperledger Ursa 标志">

[Ursa](https://github.com/hyperledger-archives/ursa) 是由 Fujitsu、Sovrin、Intel、DFINITY、State Street、IBM、Bitwise IO 等机构的开发者共同发起的密码学软件库，2018 年 11 月加入社区。它主要使用 Rust 开发，包括密码学原语库 Libursa 和零知识证明库 Libzmix。

项目于 2023 年 4 月终止，仍在使用的组件转入其他项目：CL 签名转到 AnonCreds，BBS+ 签名转到 Aries，BLS 签名转到 Indy。

### Grid 项目

<img src="_images/grid.png" width="220" alt="Hyperledger Grid 标志">

[Grid](https://github.com/hyperledger-archives/grid) 由 Cargill、Intel 和 Bitwise IO 于 2018 年 12 月提交到社区，为供应链应用提供智能合约、数据模型、领域模型和样例应用。

项目主要使用 Rust 开发，通过基于 WebAssembly（WASM）的智能合约引擎 Sabre 运行合约。项目现已归档，代码转到 Splinter 社区。

### Transact 项目

<img src="_images/transact.png" width="220" alt="Hyperledger Transact 标志">

[Transact](https://github.com/hyperledger-archives/transact) 由 Bitwise IO、Cargill、Intel、IBM、HACERA 等企业于 2019 年 5 月提交到社区，是独立于具体平台的交易执行库。其他账本框架可以用它管理交易的执行过程和状态，并运行 EVM、WebAssembly 等类型的合约。

项目现已归档，后续由 [Splinter 社区](https://github.com/splintercommunity/transact)维护。

### Aries 项目

<img src="_images/aries.png" width="220" alt="Hyperledger Aries 标志">

[Aries](https://www.lfdecentralizedtrust.org/projects/aries) 由 Sovrin、C3I 和 Evernym 等机构于 2019 年 5 月提交到社区，为数字身份客户端提供共享的密码学钱包、可复用代理框架和链下消息协议。

项目现已归档。官方页面说明，核心组件已迁移到 ACA-Py、Bifold Wallet、Credo-TS、VCX、DIF Aries RFCs、Aries Agent Test Harness 和若干 LFDT Labs 仓库，使用者应直接跟踪这些新位置。

### Besu 项目

<img src="_images/besu.png" width="220" alt="Hyperledger Besu 标志">

[Besu](https://github.com/besu-eth/besu) 由 Consensys、HACERA、J.P. Morgan 和 Red Hat 等企业于 2019 年 8 月贡献到社区，是使用 Java 实现的以太坊客户端。

Besu 可以作为以太坊主网的执行客户端，此时需要与共识客户端配合运行；也可以搭建许可型私有网络，采用 QBFT 或 IBFT 2.0 共识。

### Avalon 项目

<img src="_images/avalon.png" width="220" alt="Hyperledger Avalon 标志">

[Avalon](https://github.com/hyperledger-archives/avalon) 由 Intel、IEX、IBM 和 Consensys 等企业于 2019 年 9 月贡献到社区。它把计算密集或涉及隐私的处理移到链下可信环境，再由区块链执行策略并留存审计记录。项目现已归档。
