## Layer 2 与扩容方案

以太坊主网（Layer 1）每秒只能处理约 15～30 笔交易。需求旺盛时手续费上涨，小额交易难以承受。为缓解这一问题，社区提出了 Layer 2 扩容方案。

Layer 2 把大部分计算转移到主网之外，再通过主网上的智能合约完成结算。它的安全性取决于数据是否发布到主网，以及主网如何验证执行结果。

### Layer 2 的核心技术：Rollups

在状态通道（State Channels）、侧链（Sidechains）和 Plasma 等早期尝试之后，Rollups 成为最主流的扩容方案，也是以太坊扩容路线图的核心。

Rollups（汇总）在 Layer 2 上成批执行交易，再把压缩后的数据提交到 Layer 1。根据状态变更的验证方式，Rollups 分为两大类。

#### Optimistic Rollups（乐观汇总）

*   **原理**：默认提交到 Layer 1 的结果是正确的。验证者如果发现错误，可以在挑战期内提交欺诈证明（Fraud Proof）；挑战期内无人提出异议，结果即被视为最终确认。
*   **优点**：大多兼容以太坊虚拟机（EVM），现有 DApp 只需少量修改即可迁移。
*   **缺点**：提款到 Layer 1 需要等待挑战期结束，多数项目约为 7 天。
*   **代表项目**：**Arbitrum**、**Base**（Coinbase 推出，基于 OP Stack）、**Optimism**。Base 已引入可信执行环境（TEE）证明和零知识证明，[提款等待时间](https://docs.base.org/specifications/transactions/transaction-finality)缩短为 5 天，两种证明齐备时为 1 天。

#### ZK Rollups（零知识汇总）

*   **原理**：利用零知识证明（Zero-Knowledge Proofs）技术，为每批交易生成一个有效性证明（Validity Proof），证明状态转换正确，由 Layer 1 上的智能合约验证。
*   **优点**：不需要挑战期，证明在 Layer 1 验证通过后即可提款。
*   **缺点**：生成证明需要额外的计算资源，安全性还依赖证明系统及其实现。许多项目最终上链的证明使用 BN254 曲线，以太坊基金会已[警告应视其为不安全](https://blog.ethereum.org/2026/12/06/bn254-security-warning)，详见[零知识证明](../05_crypto/zkp.md)。
*   **代表项目**：**zkSync**、**Starknet**、**Scroll** 等。

各项目的锁仓规模、交易份额和风险评估变化很快，可查看 [ETHBEAT](https://ethbeat.org/)（原 L2BEAT）、DefiLlama 等网站。

*注：Polygon 于 2025 年 6 月宣布停止 Polygon zkEVM Mainnet Beta，其排序器（Sequencer）已[在 2026 年 7 月 3 日停止运行](https://www.polygon.technology/polygon-zkevm)，新项目不应再选用。*

### 关键升级：EIP-4844 与 Blob

2024 年 3 月的 Dencun 升级引入了 **EIP-4844（Proto-Danksharding）**。此前，Layer 2 需要把交易数据作为 `calldata` 写入 Layer 1，占用昂贵的区块空间并永久存储，数据发布因此成为 Layer 2 费用的主要部分。

EIP-4844 引入了新的数据格式 **Blob（Binary Large Object）**：

*   **临时存储**：Blob 数据由共识节点保存约 18 天（4096 个 epoch）后修剪，不像 `calldata` 那样永久留在历史记录中。这段时间足够各方下载数据并核对 Layer 2 的状态。
*   **独立市场**：Blob 有单独的 blob gas 费用市场，不与普通交易竞争区块 Gas。

采用 Blob 后，Rollup 发布数据的成本大幅下降，Layer 2 费用随之显著降低。

### Dencun 之后的升级：Pectra、Fusaka 与 Glamsterdam

**Pectra 升级**（2025 年 5 月 7 日）把每个区块的 blob 目标数和上限从 3/6 提高到 6/9，并引入 EIP-7702，让外部账户也能使用批量交易、Gas 代付等功能。

**Fusaka 升级**（2025 年 12 月 3 日）以 PeerDAS（Peer Data Availability Sampling，点对点数据可用性采样）为核心。普通全节点只需保存约八分之一的 blob 数据，并通过采样确认其余数据可用，存储和带宽压力随之降低。随后两次仅调整 blob 参数的分叉，把目标数和上限提高到 10/15（2025 年 12 月 9 日）和 14/21（2026 年 1 月 7 日）。

下一次升级是 **Glamsterdam**，主要内容包括：

*   **EIP-7732**：把提议者与构建者分离（ePBS）写入协议，为传播和执行更大的区块留出时间；
*   **EIP-7928**：区块级访问列表，标明区块访问的账户和存储，便于并行执行；
*   **Gas 重新定价**：EIP-8037、EIP-8038 等调整创建和访问状态的开销。依赖固定 Gas 津贴或硬编码 Gas 上限的合约可能受到影响，[应提前测试](https://ethereum.org/roadmap/glamsterdam/)。

Glamsterdam 已于 2026 年 10 月 6 日在 Sepolia 测试网激活。Hoodi 测试网原定 10 月 26 日激活，因需研究 EIP-8037 对主网合约的影响，[推迟到 12 月 15 日](https://blog.ethereum.org/2026/12/01/glamsterdam-hoodi-reschedule)。[核心开发者会议](https://ethereum-magicians.org/t/all-core-devs-execution-acde-251-december-17-2026/30625)已确认主网于 2027 年 1 月 26 日激活，节点运营者须在此之前升级执行客户端和共识客户端。

其后的 Hegotá 计划于 2027 年激活，重点是抗量子安全。升级日期可能调整，应以客户端发布说明为准。

### 总结

以太坊采用模块化的扩容思路：Layer 2 负责执行，Layer 1 负责结算和数据可用性。Rollup 降低了交易费用，也带来提款等待、证明系统和排序器等方面的新风险，选用前应逐项评估。
