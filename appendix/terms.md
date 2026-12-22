## 术语

### 通用术语

* Blockchain（区块链）：以密码学方法保证数据可信、难以篡改的数据结构，以及基于它的分布式记账技术；
* Byzantine Failure（拜占庭错误）：节点出现任意行为的错误，包括篡改消息、不按协议处理、向不同节点发送矛盾信息等，不限于宕机或消息延迟、丢失；
* CBDC：Central Bank Digital Currency，央行数字货币，由中央银行发行的数字形式的法定货币；
* CDN：Content Delivery Network，内容分发网络。在多个地理位置预先配置缓存服务器，由距离较近的服务器响应请求，以加快资源分发；
* Consensus（共识）：分布式系统中多个参与方对某个信息达成一致，多数情况下是对事件发生的顺序达成一致；
* Decentralization（去中心化）：不依赖独立的第三方中心机构，有时也叫多中心化；
* Distributed（分布式）：由多个节点协同工作，对外呈现统一的服务；
* Distributed Ledger（分布式账本）：由多方共同维护的去中心化（或多中心化）账本；
* DLT：Distributed Ledger Technology，分布式账本技术。实现分布式账本所用的技术，包括区块链、权限管理等；
* DTCC：Depository Trust and Clearing Corporation，美国证券集中保管结算公司，为美国证券市场提供清算、结算和托管等交易后服务；
* Fintech：Financial Technology，金融科技，即应用于金融领域的信息技术；
* Genesis Block（创世区块）：区块链的第一个区块，用于初始化。通常不含用户交易，但带有 coinbase 交易或配置交易，如比特币创世区块的 coinbase 交易中写入了《泰晤士报》的标题；
* Gossip：P2P 网络中节点之间同步数据的一类协议，例如随机选择邻居节点进行转发；
* LDAP：Lightweight Directory Access Protocol，轻量级目录访问协议，用于访问目录服务，常用来集中管理用户、组织等信息。目录服务通常针对查询优化，适合读多写少的场景；
* Market Depth（市场深度）：衡量市场承受大额交易而价格不出现大幅波动的能力；
* MTBF：Mean Time Between Failures，平均故障间隔时间，即系统可以无故障运行的预期时间；
* MTTR：Mean Time to Repair，平均修复时间，即发生故障后，系统可以恢复到正常运行的预期时间；
* MVCC：Multi-Version Concurrency Control，多版本并发控制。数据库为数据保留多个版本，使读操作和写操作互不阻塞。Fabric 借用了其中的版本检查：提交交易时，如果读集中的版本与当前状态不一致，则判定交易无效；
* Non-validating Peer（非验证节点）：Fabric 0.6 时代的历史术语。不参与账本维护，仅作为交易代理响应客户端的请求，并对交易进行一些基本的有效性检查，之后转发给验证节点。现行架构中已不再使用；
* P2P：Peer-to-Peer，点对点网络，各节点地位对等，不存在中心化的控制机制；
* SLA/SLI/SLO：Service Level Agreement/Indicator/Objective，分别指对用户的服务水平承诺、衡量服务水平的指标和该指标的目标值；
* SWIFT：Society for Worldwide Interbank Financial Telecommunication，环球同业银行金融电讯协会，运营世界金融电文网络，服务银行和金融机构；
* Turing-complete（图灵完备）：能够模拟图灵机（现代通用计算机的理论模型）。所有图灵完备的机器在可计算性上等价；
* Validating Peer（验证节点）：Fabric 0.6 时代的历史术语。维护账本的核心节点，参与一致性维护、对交易的验证和执行。现行架构中已由 Endorser、Committer 等角色取代。

### 密码学与安全相关

* ASN.1：Abstract Syntax Notation One，用于描述数据结构及其编码、传输和解码方式的一套标准，广泛应用于计算机、通信和安全领域；
* CA：Certification Authority，证书颁发机构，负责证书的签发和撤销，是 PKI 体系的核心角色；
* CRL：Certificate Revocation List，证书吊销列表，列出已被撤销的证书；
* CSR：Certificate Signing Request，证书签名申请，包含申请者的名称、公钥和可选的扩展属性，并用对应的私钥签名，提交给 CA 以获取证书；
* DER：Distinguished Encoding Rules，ASN.1 的一种二进制编码规则，可用于保存证书或密钥；
* Hash：将任意长度的二进制值映射为较短的固定长度二进制值的算法；
* IES：Integrated Encryption Scheme，集成加密机制，一种混合加密机制，可以抵御选择明文攻击和选择密文攻击。常见变体包括 DLIES（基于离散对数）和 ECIES（基于椭圆曲线）；
* Nonce：只使用一次的数，用于防止重放或保证结果不重复，可以是随机数，也可以是计数器。在比特币区块头中，它是矿工不断尝试的字段；在以太坊账户中，它是交易计数；
* OCSP：Online Certificate Status Protocol，在线证书状态协议，用于在线查询证书的状态（如是否已撤销），由 RFC 6960 定义；
* PEM：Privacy Enhanced Mail，保存证书和密钥的一种文本编码格式，源自 RFC 1421~1424 定义的安全邮件标准，现行格式由 RFC 7468 描述；
* PKCS：Public-Key Cryptography Standards，公钥密码标准，RSA 实验室自 1991 年起制定的系列规范，编号从 PKCS #1 到 PKCS #15。此后各规范独立演进，部分已交由其他组织维护，例如密码令牌接口 PKCS #11 现由 OASIS 维护；
* PKI：Public Key Infrastructure，公钥基础设施，用数字证书管理公钥及其所有者身份的体系；
* SM：ShangMi，国家密码管理局公布的系列商用密码算法，主要包括 SM2（椭圆曲线公钥密码算法）、SM3（Hash 算法）、SM4（分组对称加密算法）和 SM9（基于标识的密码算法）。其中，SM2 与 SM9 的数字签名算法已纳入国际标准 ISO/IEC 14888-3:2018；
* ZKP：Zero-Knowledge Proof，零知识证明。在不泄露其他信息的前提下，证明某个论断成立。

### 比特币、以太坊相关术语

* Account Abstraction（账户抽象）：让用户账户可以由合约代码自定义验证和执行逻辑，支持社交恢复、Gas 代付等功能。以太坊的相关标准包括 ERC-4337 和 EIP-7702；
* Bitcoin（比特币）：中本聪提出并实现的首个基于区块链的数字货币；
* BLS：Boneh-Lynn-Shacham 签名，支持签名聚合的密码学方案，广泛用于 PoS 共识中的验证者签名；
* DAO：Decentralized Autonomous Organization，去中心化自治组织，成员通过智能合约和代币协调决策、管理共同资源；
* DApp：Decentralized Application，去中心化应用，核心逻辑由区块链上的智能合约实现的应用；
* DeFi：Decentralized Finance，去中心化金融。利用智能合约构建的无需许可的金融应用；
* DePIN：Decentralized Physical Infrastructure Network，去中心化物理基础设施网络，通过代币激励来建设和维护现实世界的物理设施；
* EIP-4844（Proto-Danksharding）：以太坊在 Dencun 升级中启用的提案，新增携带 Blob 数据的交易类型，大幅降低了 Layer 2 的数据发布成本；
* Flash Loan（闪电贷）：DeFi 中无需抵押的即时贷款，必须在同一交易内完成借还；
* Front-running（抢先交易）：看到待确认的交易后，以更高的费用等手段使自己的交易先执行，从中获利；
* Layer 2（二层网络）：构建在 Layer 1（主链）之上的扩展方案，用于提高交易吞吐量并降低成本，如 Rollup；
* Lightning Network（闪电网络）：通过链下的微支付通道来提高比特币交易吞吐量的技术；
* MEV：Maximal Extractable Value，最大可提取价值，区块构建者、验证者或搜索者通过插入、排除或重排交易获取的额外利润；
* Miner（矿工）：参与挖矿的人或组织；
* Mining（挖矿）：不断尝试不同的随机数，使区块头的 Hash 值满足特定条件（例如小于某个目标值）。最先找到的矿工可以发布新区块，并获得系统奖励和交易手续费；
* Mining Machine（矿机）：用于挖矿的计算设备，先后经历了 CPU、GPU、FPGA 和专用芯片（ASIC）几代；
* Mining Pool（矿池）：矿工联合算力共同挖矿，并按贡献分配收益的组织方式；
* NFT：Non-Fungible Token，非同质化代币。用于标识和记录独一无二的数字资产，链上持有不等于取得作品的著作权；
* PoS：Proof of Stake，权益证明，验证者按质押权益和协议规则参与出块、证明或投票，不再依赖 PoW 式算力挖矿；
* PoW：Proof of Work，工作量证明，要求参与者完成一定难度的计算才能提议区块，例如比特币使用的 SHA-256 Hash 难题；
* Rollup：一种 Layer 2 方案，在链下批量执行交易，再将压缩后的交易数据和执行结果提交到主链；
* RWA：Real World Assets，现实世界资产，如债券、房地产。常指把这类资产代币化后在区块链上发行和流通；
* SBT：Soulbound Token，灵魂绑定代币，一种不可转让的代币，用于表示身份、资质等；
* Smart Contract（智能合约）：部署在区块链上，按预先约定的条件自动执行的程序；
* Sybil Attack（女巫攻击）：攻击者伪造大量身份，以少数节点冒充众多节点，从而破坏分布式系统；
* TVL：Total Value Locked，总锁定价值，衡量 DeFi 协议中锁定资产规模的指标；
* VRF：Verifiable Random Function，可验证随机函数，其输出为伪随机数，并附有可供他人验证的证明；
* Web3：基于区块链的下一代互联网，强调用户对数据和资产的拥有权；
* ZKML：Zero-Knowledge Machine Learning，零知识机器学习，利用 ZKP 验证 ML 模型推理的正确性。

### 超级账本相关术语

* Anchor Peer（锚节点）：组织对外公开的 Peer 节点，供其他组织的节点发现本组织成员，建立跨组织的 Gossip 通信；
* Auditability（可审计性）：经授权的一方可以对链上的交易进行审计和检查；
* Block（区块）：一批经过排序的交易，附带前一区块的 Hash 值等元数据；
* Blockchain（区块链）：由多个区块链接而成的链表结构，除了初始区块，每个区块头部都包括前继区块内容的 Hash 值；
* Bootstrap Peer（启动节点）：Peer 启动时最先连接的节点，用于获取网络中其他节点的信息，必须与该 Peer 属于同一组织；
* Chaincode（链码）：Fabric 中的链上应用代码，对应“智能合约”概念，支持 Go、Java、Node.js 等语言；
* Channel（通道）：Fabric 网络中的隔离机制。通道中的链码和交易只对加入该通道的节点可见。一个节点可以加入多个通道，并为每个通道单独维护账本；
* Commitment（提交）：提交节点验证排序后的交易，将区块写入账本并更新世界状态的过程；
* Committer（提交节点）：Peer 节点的一种角色，检查排序后交易的背书策略和读集版本，将区块写入账本，并用其中的有效交易更新世界状态。它不重新执行链码；
* Confidentiality（保密）：交易内容只对相关方可见，其他人未经授权无法查看；
* Consenter Set（共识组）：参与某个通道共识的排序节点集合，由通道配置指定；
* Endorsement（背书）：背书节点模拟执行交易提案，并对结果签名的过程。收集到满足背书策略的签名后，才能组装交易（通常由 Gateway 完成），经客户端签名后提交排序；
* Endorser（背书节点）：Peer 节点的一种角色，负责检查和模拟执行交易提案，并对结果签名；
* Invoke（调用）：一种交易类型，调用链码中的某个方法，一般需要指定方法名和参数；
* Ledger（账本）：由区块链（包含所有交易信息）和当前的世界状态（World State）组成；
* Member（成员）：网络中拥有独立根证书的实体，通常对应一个组织。节点和应用都必须属于某个成员。同一成员可以在一个通道中拥有多个 Peer 节点，也可以指定其中一个或多个作为领导节点（Leader Peer），代表成员从排序节点获取区块，再分发给其他节点；
* MSP（Membership Service Provider，成员服务提供者）：对成员服务（身份验证、证书管理等）的抽象，支持以可插拔的方式接入不同的实现；
* Orderer（排序节点）：对收到的交易进行全局排序并打包成区块的节点，又叫 Ordering Service Node（OSN）；
* Permissioned Ledger（许可账本）：节点必须经过许可才能加入网络的账本；
* Privacy（隐私保护）：交易者可以隐藏身份，其他成员在没有特殊权限时只能验证交易，无法获知交易者的身份；
* Private Data（私有数据）：原文只对通道内部分组织可见的数据，不会泄露给其他组织或排序节点；
* System Chain（系统链）：由配置区块组成，记录联盟成员和网络配置，由系统通道维护。Fabric 3.0 起已移除系统通道，应用通道改由通道参与（Channel Participation）API 管理；
* Transaction（交易）：调用链码中的方法，或者部署、更新链码的操作；
* Transactor（交易者）：发起交易调用的客户端；
* World State（世界状态）：账本中各个键的最新值，由历史交易依次执行得到，可以用键值数据库或文档数据库存储。
