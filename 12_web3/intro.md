## Web3 概念与架构

Web3 希望把数字资产的所有权和数据的控制权从平台交还给用户。它与 Web1、Web2 的区别，在于用户能做什么，以及由谁控制底层资源。

### 从 Web1 到 Web3

#### Web1 (1990-2005): Read（只读）

Web1 以静态页面为主，如早期的 Yahoo、新浪门户。
*   **特征**：底层采用 HTTP、SMTP 等开放协议，内容主要由公司制作，用户以阅读为主。
*   **模式**：平台 -> 用户。

#### Web2 (2005-2020): Read-Write（读写）

Web2 以社交网络和平台经济为代表，如 Facebook、Twitter、微信。
*   **特征**：用户创造内容（UGC），交互性强，但数据及其收益主要由平台控制。
*   **模式**：用户 <-> 平台 <-> 用户。
*   **痛点**：隐私泄露、数据垄断、算法杀熟、平台审查。

#### Web3（2020-至今）: Read-Write-Own（读写拥有）

Web3 用区块链记录和转移价值。
*   **特征**：用户凭私钥控制账户、授权数据访问，并持有代币（Token）和 NFT 等资产。
*   **核心理念**：**无需许可（Permissionless）**、**抗审查（Censorship Resistant）**、**用户主权（User Sovereignty）**。

### Web3 技术架构

Web3 的技术栈通常划分为四层。

#### 1. 基础设施层（Layer 0 & Layer 1）

*   **Layer 0**：提供跨链通信或共享安全性，如 **Polkadot** 的中继链（Relay Chain）和 **Cosmos** 的跨链通信协议 IBC。
*   **Layer 1**：基础公链，负责共识、账本维护和交易执行，如 **Ethereum**、**Solana**、**Bitcoin**。

#### 2. 扩展层（Layer 2）

在 Layer 1 之外处理交易，以提高吞吐量、降低执行成本，详见[以太坊章节](../07_ethereum/layer2.md)。主要技术是 Optimistic Rollup（如 Optimism）和 ZK Rollup。

#### 3. 中间件与协议层

连接底层区块链与上层应用。
*   **去中心化存储**：IPFS、Arweave、Filecoin，用于在链外保存图片、视频等大文件。
*   **预言机（Oracle）**：Chainlink，向智能合约提供币价、天气等链外数据。
*   **命名与身份**：ENS（Ethereum Name Service）把 `alice.eth` 这样易读的名称解析为地址。去中心化标识符（DID）是另一套身份标准，参见[应用场景章节](../03_scenario/others.md)。
*   **索引查询**：The Graph，便于 DApp 查询链上数据。

#### 4. 应用层（DApp）

用户直接交互的界面。
*   **DeFi**：Uniswap、Aave。
*   **NFT 市场**：OpenSea、Blur。
*   **GameFi**：Axie Infinity。
*   **SocialFi**：Lens Protocol。

### Web3 账户体系：钱包

**钱包（Wallet）** 管理私钥，用于授权交易和证明对账户的控制权。
*   **非托管（Non-custodial）**：私钥完全由用户自己掌管，即“Not your keys, not your coins”。
*   **钱包登录（Sign-In with Ethereum）**：支持 EIP-4361 的应用可以用钱包签名完成认证，减少重复注册。

同一账户可以连接多个应用，但能否携带数据、跨应用组合服务，仍取决于各应用是否采用兼容标准和开放权限，也受隐私、监管和链间互操作的限制。

### 面临的挑战

*   **用户体验与安全**：在自托管模式下，丢失私钥和全部恢复手段意味着永久失去资产，没有服务商可以“找回密码”。
*   **监管不确定性**：各司法辖区对加密资产和 DeFi 协议的监管要求差异较大。
*   **扩展性与成本**：以太坊等主网吞吐量有限；即使使用 Layer 2，高频交互的成本仍可能高于中心化服务。
*   **真实需求不足**：许多用户出于投机而非使用需要进入 Web3，能提供实际价值的 DApp 仍有限。
