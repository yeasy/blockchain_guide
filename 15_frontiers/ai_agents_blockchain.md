## 代理型 AI 与区块链的深度融合：基础设施、自主经济与系统性影响

### 概述

[《AI 与 Web3 的融合》](ai_web3.md)和[《AI+Web3 深度融合案例与实战分析》](ai_web3_deep_cases.md)介绍了整体生态和典型机制。本节讨论 AI 智能体直接使用区块链时需要的基础设施：在哪里执行推理，如何标识身份，怎样付款，怎样限制资产权限。文中的协议多处于草案或早期阶段，使用前应查看其当前状态。

---

### 第一部分：AI 原生区块链执行层

#### 1.1 Ritual 与 AI 协处理器范式

智能合约要求所有节点得到相同结果，而大模型推理计算量大，输出也可能不同。常见做法是把合约与推理分开：合约提交请求，链下节点完成推理，再把结果和证明送回链上。

```mermaid
%%{init: {"look": "classic", "theme": "base", "themeVariables": {"fontSize": "14px", "primaryColor": "#FFFFFF", "primaryBorderColor": "#A8A8A8", "primaryTextColor": "#161616", "lineColor": "#8D8D8D", "edgeLabelBackground": "#FFFFFF", "clusterBkg": "#F7F8FA", "clusterBorder": "#DDE1E6", "titleColor": "#525252", "actorBkg": "#FFFFFF", "actorBorder": "#A8A8A8", "actorTextColor": "#161616", "actorLineColor": "#C6C6C6", "signalColor": "#525252", "signalTextColor": "#161616", "labelBoxBkgColor": "#F7F8FA", "labelBoxBorderColor": "#DDE1E6", "noteBkgColor": "#F7F8FA", "noteBorderColor": "#A8A8A8", "activationBkgColor": "#D0E2FF", "activationBorderColor": "#4589FF"}, "sequence": {"mirrorActors": false, "actorMargin": 150, "messageMargin": 34, "width": 210, "height": 40, "diagramMarginX": 10, "diagramMarginY": 8, "messageFontSize": 14, "actorFontSize": 14, "noteFontSize": 14}}}%%
sequenceDiagram
    accTitle: 合约请求链下推理的过程
    accDescr: 智能合约向链下执行节点提交推理请求。执行节点运行模型，把结果与证明送回链上。合约验证证明，通过后写入结果。
    participant A as 智能合约（链上）
    participant B as 执行节点（链下）
    A->>B: 提交推理请求
    Note over B: 运行模型<br/>生成证明
    B->>A: 返回结果与证明
    Note over A: 验证证明<br/>通过后写入结果
```

[Ritual 链](https://docs.ritualfoundation.org/)把这种能力做成原生预编译合约，取代了早期独立部署的 Infernet 协议。确定性操作可由多个节点重复执行；推理等操作交给单个节点在可信执行环境（TEE）中运行，再用 TEE 远程证明、零知识证明或两者一起验证。TEE 依赖硬件厂商和安全实现，零知识证明依赖密码学假设，计算成本也更高。

#### 1.2 Movement 与 Move 语言

[Movement](https://docs.movementnetwork.xyz/) 是使用 Move 语言的 L1 公链。Move 用资源类型表示资产，资源不能被隐式复制或丢弃，编译器和字节码验证器可以在执行前排除一部分资产处理错误。它不提供 AI 推理能力，价值在于为智能体调用的合约增加语言层约束；权限设计和业务逻辑仍需单独审计。

#### 1.3 COTI 与机密计算

智能体的策略和持仓写到公链上后，任何人都能看到。[COTI](https://docs.coti.io/coti-documentation) 使用混淆电路（garbled circuits）在加密数据上计算，合约可以处理余额、出价等机密数值，而不公开明文。它保护的是链上计算的输入，不能证明链下模型的输出正确。

---

### 第二部分：链上智能体身份与 M2M 经济

#### 2.1 ERC-6551 代币绑定账户（Token Bound Account）

[ERC-6551](https://eips.ethereum.org/EIPS/eip-6551) 为每个 NFT 确定性地分配一个智能合约账户，由 NFT 持有者控制。把智能体表示为 NFT 后，它的资产和交互记录可以随 NFT 一起转移。该提案仍处于 Review 状态。

使用时要防范两类问题：

- **转让前掏空账户**：卖方可能在成交前转走账户内的资产。市场合约应核对账户状态，或在挂单期间锁定资产。
- **所有权循环**：把 NFT 转入它自己控制的账户后，将没有人能够再操作该账户，其中的资产也会被永久锁定。

#### 2.2 ERC-8004 链上身份协议

[ERC-8004](https://eips.ethereum.org/EIPS/eip-8004) 用于在互不信任的组织之间发现和选择智能体，目前为 Draft 状态。它定义三个注册表：

| 注册表 | 作用 |
|--------|------|
| 身份（Identity） | 以 ERC-721 代币标识智能体，并指向描述能力和服务端点的注册文件 |
| 声誉（Reputation） | 记录客户反馈，供链上或链下系统汇总评分 |
| 验证（Validation） | 请求并记录独立验证结果，例如重新执行、ZKML 证明或 TEE 证明 |

协议公开了评价信号，但不保证评价真实。一项[实证研究](https://arxiv.org/abs/2606.26028)分析了它从 2026 年 1 月上线到 5 月中旬在以太坊、BNB 智能链和 Base 上的数据：登记的智能体超过 17 万个，但多数只是占位，注册文件有效且至少有一个可用端点的分别只占 3%、4% 和 15%；参与评价的账户中，分别有 73.5%、59.2% 和 90.6% 表现出协同刷评行为；验证注册表当时还没有确认的主网部署。因此，读取声誉时应筛选可信的评价者；涉及较大金额时，还应要求独立验证。

#### 2.3 x402 协议：Web 原生支付标准

[x402](https://github.com/x402-foundation/x402) 利用 HTTP 状态码 `402 Payment Required`，让客户端在请求 API 时完成链上付款，无需事先注册账户。协议由 Coinbase 发起，后移交 Linux 基金会，由 2026 年 7 月正式运作的 [x402 基金会](https://www.linuxfoundation.org/press/linux-foundation-announces-operational-launch-of-x402-foundation-to-standardize-internet-native-payments-for-ai-agents-and-applications)管理。

```mermaid
%%{init: {"look": "classic", "theme": "base", "themeVariables": {"fontSize": "14px", "primaryColor": "#FFFFFF", "primaryBorderColor": "#A8A8A8", "primaryTextColor": "#161616", "lineColor": "#8D8D8D", "edgeLabelBackground": "#FFFFFF", "clusterBkg": "#F7F8FA", "clusterBorder": "#DDE1E6", "titleColor": "#525252", "actorBkg": "#FFFFFF", "actorBorder": "#A8A8A8", "actorTextColor": "#161616", "actorLineColor": "#C6C6C6", "signalColor": "#525252", "signalTextColor": "#161616", "labelBoxBkgColor": "#F7F8FA", "labelBoxBorderColor": "#DDE1E6", "noteBkgColor": "#EDF5FF", "noteBorderColor": "#4589FF", "activationBkgColor": "#D0E2FF", "activationBorderColor": "#4589FF"}, "sequence": {"mirrorActors": false, "actorMargin": 20, "messageMargin": 34, "width": 190, "height": 40, "diagramMarginX": 10, "diagramMarginY": 8, "messageFontSize": 14, "actorFontSize": 14, "noteFontSize": 14}}}%%
sequenceDiagram
    accTitle: x402 的付款流程
    accDescr: 客户端请求资源，服务器返回 402 和付款要求。客户端检查金额与收款方并签名，带着付款签名重新请求。服务器请支付协助方验证支付信息，再提交结算，最后返回 200、资源和付款结果。
    participant C as 客户端
    participant S as 资源服务器
    participant F as 支付协助方
    C->>S: 请求资源
    S-->>C: 402，PAYMENT-REQUIRED
    Note over C: 检查金额与收款方<br/>签名授权付款
    C->>S: 重新请求，PAYMENT-SIGNATURE
    S->>F: /verify 验证支付信息
    F-->>S: 验证结果
    S->>F: /settle 提交结算
    F-->>S: 结算结果
    S-->>C: 200，资源与 PAYMENT-RESPONSE
```

三个头部都携带 Base64 编码的结构化数据。支付协助方（facilitator）代替服务器验证签名并提交链上交易，服务器也可以自行完成这些步骤。`exact` 方案按固定金额付款，`upto` 方案允许按实际用量在上限内结算，`batch-settlement` 方案可以把多笔小额付款合并结算。

客户端不能看到 402 就自动付款。签名前应检查收款地址、网络、资产和金额，并限制单次与累计支出；重试时要避免重复付款。

引用 x402 的交易规模时要说明口径。2026 年 3 月的[一篇分析](https://a16zfrontier.com/posts/article/ai-agent-payments-honest-number/)比较了同一个 30 天的三种统计：x402.org 显示约 2400 万美元，Allium 的链上数据约为 300 万美元，Artemis 剔除自买自卖和资金回流后约为 160 万美元。

#### 2.4 Stripe 的 ACP 与 MPP：结账和按次付费

Stripe 参与制定了两种用途不同的协议。[代理商务协议](https://docs.stripe.com/agentic-commerce/protocols/acp)（Agentic Commerce Protocol，ACP）处理购物结账，[机器支付协议](https://docs.stripe.com/payments/machine/mpp)（Machine Payments Protocol，MPP）处理程序对 API 和服务的付款。

| 维度 | ACP | MPP |
|------|-----|-----|
| 解决的问题 | 智能体代表买家向商户下单 | 智能体或程序为一次请求或一段会话付费 |
| 发起方 | Stripe、OpenAI、Meta | Stripe、Tempo |
| 主要对象 | 商品目录、购物车、结账会话、订单 | HTTP 402 质询、支付凭证、收据 |
| 典型流程 | 创建结账会话，更新商品与配送，提交支付令牌，接收订单状态 | 请求资源，收到 402，授权付款，携带凭证重试 |
| 支付方式 | 由商户现有的支付服务处理 | 银行卡、稳定币等，可扩展 |
| 适合场景 | 在对话中购买实物或订阅 | 按次调用 API、购买数据、机器间小额付款 |

在 ACP 中，商户仍是交易的责任主体，负责履约、退款和客户服务。MPP 则把付款放进 HTTP 认证流程：服务器用 `WWW-Authenticate: Payment` 说明价格和支付方式，客户端用 `Authorization: Payment` 提交凭证，服务器再用 `Payment-Receipt` 返回收据。

MPP 与 x402 都使用 HTTP 402，区别在支付范围：x402 目前以链上结算为主，[规范](https://github.com/x402-foundation/x402/blob/main/specs/schemes/batch-settlement/scheme_batch_settlement_cloudflare.md)也已纳入由 Cloudflare 记账、用法币结算的方案；MPP 从设计上[不限定支付方式](https://mpp.dev/mpp-vs-x402)。同一服务可以同时支持两者。Virtuals 的“ACP”是 Agent Commerce Protocol 的缩写，与这里的 ACP 无关，见 5.2。

---

### 第三部分：去中心化 AI 网络生态全景

#### 3.1 生态对比表

| 网络 | 协调的资源 | 核心机制 | 需要重点核实 |
|------|------------|----------|--------------|
| ASI 联盟 | 智能体、模型、算力 | 多个项目共用代币和基础设施 | 各组件是否已上线 |
| Morpheus | 算力、代码、资本、应用 | 按贡献类别分配代币 | 排放之外的真实使用量 |
| Olas | 智能体服务 | 组件注册、质押、服务市场 | 服务质量与付费需求 |
| opML 类系统 | 可验证推理 | 欺诈证明 | 挑战期与挑战者激励 |
| Allora | 预测类推理 | 按历史和情境表现加权 | 评估数据的来源与延迟 |

#### 3.2 ASI 联盟（Fetch.ai + SingularityNET + CUDOS）

[ASI 联盟](https://docs.superintelligence.io/)整合三个项目的智能体、AI 服务和算力资源，提供 Agentverse、ASI:Cloud 等产品；面向 AI 的 L1 公链 ASI:Chain [已开放公共测试网](https://superintelligence.io/)。Ocean Protocol 曾参与发起，后来退出。评估这类联盟时，应逐一检查组件的上线状态，不能把路线图视为已有能力。

#### 3.3 Morpheus：公平启动与资本证明

[Morpheus](https://gitbook.mor.org/tokenomics/mor-emissions) 的代币 MOR 上限为 4200 万枚，没有预挖。排放从每天 14,400 枚开始，之后每天约减少 2.469 枚。算力、代码、资本和构建者四类贡献各获得 24%，其余 4% 进入保护基金。

“资本证明”是指参与者存入资产、由协议使用其产生的收益，参与者据此获得 MOR。它能够为网络筹集资金，但排放分配比例不能反映算力是否被使用，还要承担存入资产所在协议的风险。

#### 3.4 Autonolas（Olas）：链上组件注册表

[Olas](https://olas.network/) 把智能体代码、组件和服务登记到链上，便于组合和追踪来源。Pearl 供用户在自己的设备上运行智能体，Mech Marketplace 供智能体购买其他智能体的服务。注册只能证明版本和发布者，不能证明代码安全或服务有效。

#### 3.5 opML：链上 AI 与欺诈证明

[opML](https://arxiv.org/abs/2401.17555) 沿用乐观 Rollup 的思路：先接受提交的推理结果，再留出挑战期。发生争议时，双方通过二分法定位首个不一致的执行步骤，合约只重算这一步。论文在没有 GPU 的普通电脑上运行了 70 亿参数的 LLaMA 模型。

它的安全性要求至少有一个诚实参与者能够取得完整数据、重新执行，并在挑战期内提交争议。因此，结果不能立即最终确认；没有挑战者时，错误结果也会被接受。

#### 3.6 Allora 与去中心化 AI 预言机

传统预言机搬运外部已经存在的数据，AI 预言机提供的是模型生成的判断，两者的错误来源不同。[Allora](https://docs.allora.network/learn/inference-synthesis) 把工作分给三类参与者：

1. 推理者提交预测结果。
2. 预报者估计各推理者在当前情境下的误差。
3. 评估者在真实结果出现后计算损失，用于后续加权和奖励。

这种方法适合价格、需求等事后可以核对的任务。对于“某项提案是否合理”一类没有标准答案的问题，多个模型达成一致也不代表答案正确，它们可能使用相同的数据或具有相同的偏差。合约使用 AI 结果时，应设置取值范围、有效期和降级方案，不能让单次推理直接触发大额清算或转账。

---

### 第四部分：DeFAI 与智能合约安全

#### 4.1 DeFAI 概述

DeFAI 指用 AI 辅助或执行 DeFi 操作，常见用途有三类：把自然语言转换为交易，根据市场数据调整头寸，监控风险并提醒用户。

| 维度 | 规则型机器人 | AI 智能体 |
|------|--------------|-----------|
| 决策依据 | 固定条件和阈值 | 模型输出，可处理文本等非结构化信息 |
| 可预测性 | 相同输入得到相同动作 | 输出可能变化，需要额外约束 |
| 主要失效方式 | 规则过时、参数错误 | 误判、提示词注入、分布变化 |
| 审计重点 | 代码与参数 | 代码、模型版本、输入来源、权限 |

#### 4.2 AI 收益代理的执行流程

收益代理应把建议、检查和执行分开：

1. 从可信来源读取利率、流动性和风险参数。
2. 模型生成候选操作，不接触私钥。
3. 确定性代码检查协议白名单、额度、滑点和目标地址。
4. 在分叉链上模拟交易，比较预计余额变化。
5. 由受限账户签名，并在执行后核对结果。

收益来自手续费、借贷利息、代币激励或杠杆，AI 不会凭空增加收益来源。评价策略时，应扣除 Gas、滑点和激励代币的价格波动，再与不操作的结果比较。

#### 4.3 智能合约安全的 AI 攻防

AI 同时改变了攻击和防御成本。两项公开基准的测试对象不同：

- **SCONE-bench** 收集了 405 个曾遭攻击的合约。在[公开实验](https://www.anthropic.com/research/smart-contracts)中，10 个模型合计为其中 207 个生成了可用的攻击程序。研究者又让模型检查 2849 个近期部署、没有已知漏洞的合约，发现两个新漏洞。所有攻击都在模拟环境中执行。
- **EVMbench** 从 40 个代码仓库中整理了 117 个漏洞，分别[测试发现、修补和利用能力](https://arxiv.org/abs/2603.04915)。

这些结果说明自动化攻击已经可行，但不能换算成某个模型的审计准确率。没有发现漏洞，也不等于合约安全。

在自己的项目中，可以按以下流程使用 AI 审计：

1. 在无外网、无真实密钥的容器中准备代码和 Foundry。
2. 让模型提出漏洞假设，并编写可执行的测试。
3. 在本地分叉链上运行测试，只保留能够复现的问题。
4. 修复后确认原攻击失败，并重新运行全部测试。
5. 由人工复核业务逻辑、权限和经济模型。

上线后的监控可以使用 [Forta](https://docs.forta.network/en/latest/how-forta-works/) 等网络。Forta 的检测机器人由扫描节点运行，发现异常时发出警报。警报可能误报或延迟，适合通知人员或触发有限的保护动作，不宜单独授权不可逆操作。

#### 4.4 Web3 代理操作安全

智能体读取的网页、代币名称、交易备注和工具输出都可能包含恶意指令。用标签分隔提示词或检查 JSON 格式能减少误解析，却不能阻止提示词注入。可靠的做法是让模型只提交结构化方案，由确定性代码决定是否签名：

```python
from dataclasses import dataclass
from decimal import Decimal


class PolicyViolation(Exception):
    pass


@dataclass(frozen=True)
class Plan:
    chain_id: int
    contract: str
    method: str
    amount: Decimal


@dataclass
class Policy:
    chain_id: int
    allowed_calls: frozenset[tuple[str, str]]
    per_tx_limit: Decimal
    daily_limit: Decimal
    spent_today: Decimal = Decimal(0)

    def authorize(self, plan: Plan) -> Plan:
        if plan.chain_id != self.chain_id:
            raise PolicyViolation("链不匹配")
        if (plan.contract, plan.method) not in self.allowed_calls:
            raise PolicyViolation("合约或方法不在白名单")
        if not plan.amount.is_finite() or plan.amount <= 0:
            raise PolicyViolation("金额无效")
        if plan.amount > self.per_tx_limit:
            raise PolicyViolation("超过单笔限额")
        if self.spent_today + plan.amount > self.daily_limit:
            raise PolicyViolation("超过每日限额")
        self.spent_today += plan.amount
        return plan
```

签名程序只能使用 `authorize` 返回的方案，不能再读取模型给出的其他参数，否则检查的内容和签名的内容可能不同。示例省略了持久化和并发控制；生产系统要在事务中更新已用额度，并每天重置。

链下检查仍可能被绕过，因此还要在链上设置限制：

- 使用[智能合约账户](https://eips.ethereum.org/EIPS/eip-4337)的会话密钥，限定合约、方法、额度和有效期。
- 大额转账、新增白名单和合约升级由人工多签批准，并设置时间锁。
- 为授权（approve）设置准确额度，避免无限授权。
- 保留独立于智能体的暂停和撤销权限。

---

### 第五部分：新兴应用与风险

#### 5.1 DAO 与 AI 治理

AI 适合为 DAO 汇总提案、比较代码差异、模拟参数变化和检查国库交易。这些工作有明确的输入，结果也能由人核对。

直接授予投票权或国库权限的风险更高。攻击者可以在提案正文中加入提示词，多个代表使用同一模型时也可能同时犯错。较稳妥的安排是：AI 只提交建议和依据，投票由人或委托人确认；自动执行只覆盖金额较小、可以撤销的操作。

智能合约不能自动赋予 AI 法律人格。智能体造成损失时，责任由运营者、开发者还是委托人承担，要依据适用法律和合同判断。部署前应明确运营主体、日志保存和申诉渠道。

#### 5.2 代币化所有权与智能体服务市场

[Virtuals Protocol](https://whitepaper.virtuals.io/) 为智能体发行代币，并与 VIRTUAL 组成交易对。它的 Agent Commerce Protocol 把服务交易分为请求、协商、交易和评估四个阶段：付款和交付物先进入托管，评估者确认结果符合约定后再放款。

![智能体服务交易的四个阶段：请求、协商、交易和评估；付款与交付物先托管，评估符合约定后放款，否则退款或进入争议处理](_images/agent_escrow_flow.svg)

托管解决了先付款还是先交付的问题，评估者则成为新的信任点，需要考虑其能力、利益冲突和申诉办法。

[ERC-7641](https://eips.ethereum.org/EIPS/eip-7641) 草案为 ERC-20 增加收入分享接口，合约可以按持有比例分配收益。代币是否真正享有智能体收入，取决于合约和法律约定；可能构成证券时，还要遵守当地发行和披露规则。交易价格只反映市场预期，不能证明智能体的服务质量。

#### 5.3 涌现行为与模型后门

智能体可以持续发布内容、影响代币交易，再根据市场反应调整行为。多个智能体使用相似的模型和信号时，还可能同时买卖，放大价格波动。监控单个智能体不足以发现这类风险，还要观察它们的总体头寸和相互作用。

模型本身也可能带有后门。[Sleeper Agents 研究](https://arxiv.org/abs/2401.05566)训练模型在提示词显示年份为 2023 年时编写安全代码，在年份为 2024 年时插入漏洞。监督微调、强化学习和对抗训练都未能可靠消除这种行为，对抗训练还可能让模型更善于隐藏触发条件。

这一实验中的后门由研究者主动植入，不能说明现有商用模型都含有后门。它说明常规测试通过不足以证明模型可信。管理资产的智能体应固定模型版本，记录输入和工具调用，并把链上权限控制在可承受的损失范围内。

---

### 第六部分：总结与展望

智能体使用区块链时，需要分清四个问题：

| 问题 | 可用机制 | 不能保证 |
|------|----------|----------|
| 它是谁 | ERC-8004、ERC-6551 | 声明的能力真实 |
| 它如何付款 | x402、MPP、ACP | 购买的服务符合预期 |
| 计算是否正确 | TEE、ZKML、opML | 模型判断合理 |
| 它能动用多少资产 | 策略检查、会话密钥、多签、时间锁 | 限额内不发生损失 |

落地时应先从只读分析开始，再开放小额、可撤销的操作，最后才考虑扩大权限。每一步都要能够追踪决策依据、复核交易并立即撤销授权。

---

### 参考资源

* Ritual 文档：https://docs.ritualfoundation.org/
* Movement 文档：https://docs.movementnetwork.xyz/
* COTI 文档：https://docs.coti.io/coti-documentation
* ERC-6551：https://eips.ethereum.org/EIPS/eip-6551
* ERC-8004：https://eips.ethereum.org/EIPS/eip-8004
* ERC-7641：https://eips.ethereum.org/EIPS/eip-7641
* x402：https://github.com/x402-foundation/x402
* ERC-8004 实证研究：https://arxiv.org/abs/2606.26028
* Stripe ACP：https://docs.stripe.com/agentic-commerce/protocols/acp
* Stripe MPP：https://docs.stripe.com/payments/machine/mpp
* ASI 联盟文档：https://docs.superintelligence.io/
* Morpheus 文档：https://gitbook.mor.org/
* Olas：https://olas.network/
* Allora 文档：https://docs.allora.network/
* Forta 文档：https://docs.forta.network/en/latest/how-forta-works/
* Virtuals 白皮书：https://whitepaper.virtuals.io/
* opML: Optimistic Machine Learning on Blockchain：https://arxiv.org/abs/2401.17555
* EVMbench：https://arxiv.org/abs/2603.04915
* SCONE-bench：https://www.anthropic.com/research/smart-contracts
* Sleeper Agents：https://arxiv.org/abs/2401.05566
