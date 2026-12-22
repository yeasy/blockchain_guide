## DAO 组织形式

DAO（Decentralized Autonomous Organization，去中心化自治组织）用**智能合约**和**代币（Token）** 协调决策、管理共同资源并执行决议，可以承担传统公司中董事会和管理层的部分职能。

### 什么是 DAO

DAO 是把部分规则和决策记录在区块链上的社区，名称的三个部分各对应一项特征。
*   **Decentralized（去中心化）**：成员分享决策权，分散程度取决于投票权的分布。
*   **Autonomous（自治）**：投票逻辑、资金分配等规则写入智能合约，提案满足执行条件后由代码自动执行。
*   **Organization（组织）**：成员为共同目标（投资、开发产品、收藏艺术品等）聚集在一起。

### 核心要素

#### 1. 治理代币（Governance Token）

UNI、COMP、SKY 等治理代币赋予持有者**投票权**，常见规则是“一币一票”。这种权利类似股东投票权，但代币本身不代表股权。

#### 2. 提案与投票（Proposal & Voting）

符合规则的成员可以发起提案，如“从国库拨款 100 万美元用于市场推广”或“修改协议手续费率”，其他成员在规定时间内进行链上投票或链下投票（如 Snapshot）。

#### 3. 国库（Treasury）

国库是 DAO 的公共资金池。提案通过后，资金由多重签名钱包（Multi-sig Wallet）的签名人转出，或由合约自动执行。采用多签时，成员需要信任签名人会遵守投票结果。

### DAO 的类型

*   **协议 DAO (Protocol DAO)**：管理 DeFi 协议的参数和升级，如 **Sky**（原 MakerDAO，管理 DAI 和 USDS 的利率）、**Uniswap DAO**。
*   **投资 DAO (Investment DAO)**：汇集资金联合投资，如 **The LAO**、**BitDAO**（2023 年经 BIP-21 提案并入 Mantle 生态，现名 Mantle）。
*   **社交 DAO (Social DAO)**：以社交和俱乐部为目的，如 **FWB（Friends With Benefits）**。
*   **资助 DAO (Grants DAO)**：资助公共产品开发，如 **Gitcoin DAO**。

### 面临的挑战

*   **投票权集中与治理攻击**：巨鲸（持有大量代币的成员）可以左右投票结果。2022 年 4 月，攻击者用闪电贷临时取得 **Beanstalk Farms** 的多数投票权，强行通过恶意提案，造成约 1.8 亿美元损失。
*   **效率低下**：全员投票决策慢。有的 DAO 设立 **SubDAO**（子 DAO），把具体事务授权给小团队；也有的放弃 DAO 形式，如 ApeCoin DAO 于 2025 年 6 月[投票通过](https://snapshot.org/#/apecoin.eth/proposal/0x8c9d5d3c920498a36d780b1f219333b667fc48e453ad5a80d429c84c35933d71)解散，改由 ApeCo 公司运营。
*   **法律风险**：在没有专门立法的司法辖区，DAO 成员可能承担连带责任。美国 Wyoming 州自 2021 年 7 月起允许 DAO 注册为有限责任公司，2024 年 7 月又以 [DUNA 法案](https://www.wyoleg.gov/2024/Enroll/SF0050.pdf)设立“去中心化非法人非营利协会”。Uniswap DAO 于 2025 年 9 月[通过提案](https://vote.uniswapfoundation.org/proposals/90)采用后一种形式。

### 工具栈

*   **Snapshot**：链下投票工具，投票数据保存在 IPFS，投票者无需支付 Gas。
*   **Safe**（原 Gnosis Safe，2022 年更名）：多重签名钱包，用于管理国库资金。
*   **Cactus**（原 Tally，2026 年 6 月[更名](https://docs.tally.xyz/tally-is-now-cactus/)）：链上治理平台，用于查看提案、投票和委托投票权。

贡献者可以同时为多个 DAO 工作，按贡献获得代币，工作方式接近自由职业者。
