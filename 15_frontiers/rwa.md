## RWA：现实世界资产代币化

现实世界资产（Real World Assets，RWA）代币化，是把国债、基金份额、股票、私募信贷、黄金和房地产权益等链下资产，通过法律文件和智能合约对应为可在链上转让、结算的代币。代币代表所有权、收益权还是对发行人的债权，取决于发行文件、托管安排和发行地法律，不能只看代币名称。

按 [RWA.xyz](https://app.rwa.xyz/) 2026 年 12 月下旬的统计，不计稳定币，可在钱包之间转移的代币化资产约 414 亿美元，其中美国国债类约 152 亿美元，信贷类约 77 亿美元，大宗商品约 72 亿美元，股票约 37 亿美元。该平台把[不能转出发行平台的代币](https://docs.rwa.xyz/frameworks/tokenization-type)单列为“记录型资产”，这一类约 2724 亿美元，区块链在其中主要用于记账和对账。引用市场规模时，应先说明是否包括这部分资产和稳定币。

[波士顿咨询公司与 ADDX 在 2022 年](https://www.ledgerinsights.com/bcg-addx-estimate-asset-tokenization-to-reach-16-trillion-by-2030/)估计，非流动资产代币化到 2030 年可达约 16 万亿美元。这是情景预测，与上述实际规模相差很大。

### 为什么需要将资产代币化？核心价值主张

* **降低持有门槛**：商业房地产、私募股权等资产可以拆成较小份额，降低单笔投资金额。能否形成活跃的二级市场，仍取决于转让限制、交易场所和买方数量；代币化本身并不创造流动性。
* **简化结算和对账**：美国证券市场已于 2024 年 5 月 28 日[从 T+2 缩短到 T+1](https://www.sec.gov/files/rules/final/2023/34-96930.pdf)。代币化可以把证券与资金放在同一流程中交割，减少多方对账。是否真正做到实时结算，还要看资金支付方式、托管安排和法律上的结算最终性。
* **用于链上金融**：代币化国债和货币市场基金可以充当抵押品，或存放闲置资金。它们通常设有身份审查、转让白名单和赎回窗口，不能像 USDC、DAI 那样自由流通。

### RWA 的主要领域与案例

#### 1. 稳定币与代币化国债

法币稳定币由现金、存款和短期国债等储备支持，广义上也属于 RWA，但统计时通常单列。监管要求见 [GENIUS Act 一节](genius_act.md)。

代币化国债产品的投资者范围和法律结构差别很大：

* **BlackRock BUIDL**：2024 年与 Securitize 合作推出，首个份额类别部署在以太坊，[以数字资产证券代币表示基金份额](https://www.sec.gov/Archives/edgar/data/2094496/000121390026042685/ea026411904ex10-9.htm)。它只面向美国合格购买者，[规模约 23 亿美元，持有人约 100 个](https://app.rwa.xyz/assets/BUIDL)。
* **Ondo OUSG**：面向符合其准入条件并完成审查的投资者，[投资于贝莱德、富兰克林邓普顿等机构的基金](https://docs.ondo.finance/qualified-access-products/ousg/overview)，另持有银行存款和 USDC 以满足流动性需要。
* **Ondo USDY**：由英属维尔京群岛公司发行的[代币化票据](https://docs.ondo.finance/general-access-products/usdy/overview)，以短期美国国债和银行存款作担保，只向美国境外符合条件的投资者提供。

#### 2. 私募信贷

链上信贷协议汇集稳定币资金，再贷给企业或机构。主要风险在链下：借款人能否还款，抵押品能否处置。

* **Centrifuge**：早期以发票、按揭贷款等组成资产池，现在主要为资产管理机构发行代币化基金，例如[投资 AAA 级贷款抵押债券（CLO）的 JAAA 基金](https://app.rwa.xyz/assets/JAAA)。
* **Maple Finance**：由其贷款部门审核借款人，向[提供数字资产抵押的加密机构](https://docs.maple.finance/syrupusdc-usdt-usdg-for-lenders/introduction)放贷。
* **Goldfinch**：曾提供无须数字资产足额抵押的贷款，累计约 1 亿美元，后来多个借款池出现严重的还款问题。2026 年 6 月的[治理提案](https://gov.goldfinch.finance/t/gip-87-maintenance-mode-of-goldfinch-operations-and-wind-down-goldfinch-prime/2202)提出转入维护模式、只催收旧贷款，此后其新产品 Goldfinch Prime [停止接收存款](https://www.goldfinch.finance/)。

#### 3. 证券市场基础设施

美国证券存管机构 DTC 在取得 SEC 工作人员的不采取行动函后，于 2026 年 10 月 28 日[上线代币化服务](https://www.dtcc.com/press-releases/2026/dtcc-tokenization-service-goes-live)，范围是[罗素 1000 指数成分股、跟踪主要指数的 ETF 和美国国债](https://www.marketsmedia.com/dtcc-tokenization-service-goes-live/)。这类服务为已托管的证券生成链上凭证，与第三方发行、只跟踪股价的代币不同。

#### 4. 黄金与房地产

* **黄金代币**：每枚 [PAXG](https://www.paxos.com/assets/paxg) 或 XAUT 对应一金衡盎司伦敦合格交割金条，PAXG 由 Paxos 托管，XAUT 的金条存放在瑞士。实物提取有数量限制，XAUT 的[最低提取量为 430 枚](https://app.rwa.xyz/assets/XAUT)。评估时应核对托管人、储备证明、赎回费用和发行人信用。
* **房地产代币**：项目通常由有限责任公司（LLC）持有房产，再发行代表公司权益的代币。RealT 的案例说明了链下管理的重要性：底特律市在 2025 年 7 月起诉其数百处房产违反住房规定，[法院限制其收租](https://detroitmi.gov/news/city-scores-major-win-tenants-living-troubled-real-token-properties-are-subject-sweeping-lawsuit)；2026 年 4 月，约 700 处房产[改由法院批准的受托人管理](https://www.michiganpublic.org/economy/2026-05-02/crypto-real-estate-company-cedes-control-of-portfolio-to-third-party)。代币仍可在链上转让，但租金和维修问题并不能靠合约解决。

### 主要障碍与应对

#### 1. 权利承认与跨境执行

区块链可以记录代币归属，但不能替代房产登记、证券登记、托管合同或法院执行。底层资产违约或发行人破产时，代币持有人能主张什么权利，要看发行文件、资产隔离和当地法律。

主要辖区大多按代币的经济实质适用现有法律：

* **美国**：证券代币化后仍是证券，适用《1933 年证券法》《1934 年证券交易法》和各州证券法，常用 Regulation D（非公开发行）和 Regulation S（境外发行）豁免。SEC 工作人员 2026 年 1 月的[声明](https://www.cooley.com/news/insight/2026/2026-02-04-statement-on-tokenized-securities)区分了发行人发起与第三方发起的代币，后者的持有人还要承担第三方的信用风险。
* **欧盟**：属于金融工具的代币适用 MiFID II 等证券法规，不适用 MiCA。
* **英国**：适用《2000 年金融服务与市场法》和金融行为监管局规则。
* **新加坡**：属于资本市场产品的代币适用《证券及期货法》，见金融管理局的[代币化指南](https://www.mas.gov.sg/regulation/guidelines/guide-on-tokenisation-of-cmps)。
* **中国香港**：适用《证券及期货条例》。证监会于 2026 年 4 月[允许代币化认可基金进行二级市场交易](https://apps.sfc.hk/edistributionWeb/gateway/EN/news-and-announcements/news/doc?refNo=26PR174)，首批产品同年 10 月开始交易。
* **日本**：证券型代币适用《金融商品交易法》。
* **中国内地**：2026 年 2 月的[八部门通知](https://www.pbc.gov.cn/tiaofasi/144941/3581332/2026020619591971323/index.html)禁止在境内开展 RWA 代币化及相关中介、信息技术服务，经同意并依托特定金融基础设施开展的除外；以境内权益在境外开展的，须经相关部门同意或备案。

#### 2. 链下资产的真实性

智能合约无法自行判断抵押物、托管账户或租金是否真实存在，要依靠审计报告、托管证明、储备证明（Proof of Reserve，PoR）和预言机提供数据。储备证明只能提高可核验性，不能代替资产隔离、法律托管和持续审计。

### 参考资源

- [RWA.xyz 分类与统计方法](https://docs.rwa.xyz/frameworks/tokenization-type)
- [SEC T+1 结算周期最终规则](https://www.sec.gov/files/rules/final/2023/34-96930.pdf)
- [DTCC 代币化服务上线公告](https://www.dtcc.com/press-releases/2026/dtcc-tokenization-service-goes-live)
- [新加坡金融管理局代币化指南](https://www.mas.gov.sg/regulation/guidelines/guide-on-tokenisation-of-cmps)
