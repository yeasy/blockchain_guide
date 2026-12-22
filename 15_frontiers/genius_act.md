## GENIUS Act：美国联邦稳定币框架

### 概述与背景

GENIUS Act（Guiding and Establishing National Innovation for U.S. Stablecoins Act，[公法 119-27](https://www.govinfo.gov/content/pkg/PLAW-119publ27/html/PLAW-119publ27.htm)）是美国首部联邦稳定币法律。它规定谁可以发行支付型稳定币、储备能放什么资产、持有人如何赎回，以及由谁监管。法案[在参议院以 68 比 30 票](https://www.senate.gov/legislative/LIS/roll_call_votes/vote1191/vote_119_1_00318.htm)、[在众议院以 308 比 122 票](https://clerk.house.gov/Votes/2025200)通过，2025 年 7 月 18 日签署，2027 年 1 月 18 日生效。

#### 历史背景与必要性

此前，美国没有专门的联邦稳定币法律，发行人主要依据各州的货币转移或信托牌照经营，储备范围、披露频率和赎回安排各不相同。2022 年 TerraUSD 崩盘又暴露出算法稳定币的风险。它依靠关联代币维持锚定，并没有足额的法币储备。

#### 立法与执行时间表

法案的生效日取两个日期中较早的一个：签署后 18 个月，或联邦主要监管机构发布最终规则后 120 天。美国货币监理署（OCC）于 2026 年 10 月 21 日率先发布最终规则，其后 120 天已晚于 18 个月期限，所以法案在 2027 年 1 月 18 日生效。法案还要求各机构在 2026 年 7 月 18 日前完成规则制定，但没有一家联邦机构按期完成。

```mermaid
timeline
    title GENIUS Act 立法与实施时间轴
    2025年6-7月 : 两院先后通过
                : 7月18日<br>签署成为法律
    2025年12月<br>至2026年9月 : 各监管机构<br>发布规则提案
    2026年7月18日 : 法定规则期限，<br>联邦机构均未<br>按期完成
    2026年10月21日 : OCC 发布<br>最终规则
    2026年12月14日 : FDIC 最终规则<br>刊登于<br>《联邦公报》
                  : OCC 开始受理<br>申请和豁免请求
    2027年1月18日 : 法案与 OCC、<br>FDIC 规则生效
    2028年7月18日 : 服务商只能提供<br>合格或已注册<br>发行人的稳定币
```

各机构的进度并不一致：

| 机构 | 主要监管对象 | 规则状态 |
|------|--------------|----------|
| OCC | 全国性银行的子公司、联邦合格非银行发行人、外国发行人 | [最终规则](https://www.federalregister.gov/documents/2026/10/23/2026-21706/implementing-the-guiding-and-establishing-national-innovation-for-us-stablecoins-act-for-the)新增 12 CFR 第 15 部分 |
| 联邦存款保险公司（FDIC） | 其监管的存款机构的子公司 | [最终规则](https://www.federalregister.gov/documents/2026/12/14/2026-25361/approval-requirements-for-issuance-of-payment-stablecoins-by-subsidiaries-of-fdic-supervised-insured)新增 12 CFR 第 350 部分，合并了申请程序和审慎标准两份提案 |
| 美联储 | 其监管的存款机构的子公司 | [实施规则](https://www.federalregister.gov/documents/2026/09/29/2026-19860/implementing-the-federal-reserve-boards-responsibilities-under-the-genius-act)和申请程序均为提案，评论期于 2026 年 11 月 30 日结束 |
| 全国信用社管理局（NCUA） | 受保信用社的子公司 | 2026 年 2 月和 [5 月](https://www.federalregister.gov/documents/2026/05/18/2026-09915/implementing-the-guiding-and-establishing-national-innovation-for-us-stablecoins-act-for-the)先后提案，尚未定稿 |
| 财政部 | 发行与销售的界定、州制度认定 | [发行、要约与销售规则](https://www.federalregister.gov/documents/2026/08/18/2026-16796/genius-act-regulations-on-payment-stablecoin-issuance-offer-and-sale)为提案；[州制度认证程序](https://www.federalregister.gov/documents/2026/09/30/2026-19966/forms-and-procedures-for-review-of-state-certifications-by-the-stablecoin-certification-review)已发布暂行最终规则 |
| FinCEN、OFAC 等 | 反洗钱、制裁合规和客户身份识别 | 2026 年 4 月至 6 月[陆续提案](https://www.federalregister.gov/documents/2026/04/10/2026-06963/permitted-payment-stablecoin-issuer-anti-money-launderingcountering-the-financing-of-terrorism)，尚未定稿 |

生效日之后，未获许可而在美国发行支付型稳定币一般会受到刑事处罚。OCC 已[开始受理申请和豁免请求](https://occ.gov/news-issuances/news-releases/2026/nr-occ-2026-115.html)：在生效日有待审申请的发行人，可以申请最长 12 个月的豁免。OCC 预计一般只对在美国已有业务的发行人豁免事前批准要求，储备、赎回等其他要求通常不予豁免。监管机构应在收到实质完整的申请后 120 天内作出决定，逾期未决定的视为批准。

---

### 核心条款解读

#### 1. 储备要求（Reserve Requirements）

##### 1.1 100% 全额储备要求

发行人必须持有可识别的储备资产，价值不低于流通稳定币的总额：

```text
储备资产总价值 ≥ 流通稳定币总额
```

例如，流通 1 亿枚面值 1 美元的稳定币，至少要有 1 亿美元储备。

##### 1.2 合格储备资产清单（Eligible Reserve Assets）

法案第 4 条只允许以下资产充当储备：

- 美元现金和存放在联邦储备银行的资金
- 受保存款机构中可随时提取的存款
- 剩余期限或发行期限不超过 93 天的美国国债
- 以国债支持的隔夜回购和逆回购
- 只投资于上述资产的政府货币市场基金
- 监管机构批准的、流动性相近的其他联邦政府资产
- 除回购和逆回购外，上述资产符合法律要求的代币化形式

公司债、股票和加密资产都不在清单内。储备原则上不得质押或再利用，只有满足赎回流动性等少数例外。

##### 1.3 集中度与流动性

法案没有规定各类资产的比例，细则由监管机构制定。OCC 的规则要求至少 5% 的储备为活期存款或联邦储备银行存款，对任一交易对手的敞口不超过储备的 40%。FDIC 同样采用 40% 的上限。对美国政府的敞口和集中清算的回购不受此限。

#### 2. 审计与报告标准（Audit & Reporting Standards）

##### 2.1 月度储备披露与检查

发行人每月在网站公布稳定币流通量，以及储备的金额、构成、平均期限和托管地点。上月月末报告须由注册会计师事务所检查，首席执行官和首席财务官还要向监管机构书面证明其准确性；明知内容不实仍出具证明的，要承担刑事责任。

##### 2.2 年度财务审计

月度检查不等于财务报表审计。流通总额超过 500 亿美元、又不是美国证券法下定期报告公司的发行人，每年还要编制并公开经审计的财务报表。

##### 2.3 链上报告（On-Chain Reporting）

法案没有要求链上实时报告。OCC 在制定规则时收到过用链上证明满足储备要求的建议，最终规则仍以月度公开披露、每周保密报送和季度财务报告为准。发行人可以自愿公布储备证明，但不能以此代替上述报告。

#### 3. 发行资质与牌照制度（Licensing and Authorization）

##### 3.1 几类合格发行主体

- **受保存款机构的子公司**：由其母机构的联邦监管机构审批。
- **联邦合格发行人**：包括非银行机构、无存款保险的全国性银行和外国银行的联邦分行，由 OCC 审批。
- **州合格发行人**：流通总额不超过 100 亿美元时，可以选择由州监管，前提是州制度被认定与联邦框架实质相似。超过这一规模的，须在 360 天内转入联邦框架，或停止新增发行；监管机构也可以给予豁免。

主业并非金融的上市公司要发行稳定币，还须经稳定币认证审查委员会一致同意。

##### 3.2 资本与流动性要求

法案授权监管机构按发行人的业务模式和风险状况制定资本要求。OCC 和 FDIC 的最终规则都规定最低资本不得低于 500 万美元，并要求另行持有相当于 12 个月总费用的资产，作为运营后备。

##### 3.3 关键拒绝条款（Disqualification Criteria）

因内幕交易、贪污、网络犯罪、洗钱、恐怖融资或金融欺诈被判重罪的人，不得担任发行人的董事或高管。监管机构只有认定申请人的活动不安全、不稳健时才能拒绝申请，不能仅以稳定币发行在开放的公链上为由拒绝。

#### 4. 稳定币的法律地位与属性（Legal Status）

##### 4.1 与存款、证券和商品的区别

**支付型稳定币**（payment stablecoin）是用于支付或结算的数字资产，发行人有义务按固定货币金额赎回，并表示会维持稳定价值。合格发行人发行的支付型稳定币不属于联邦证券法中的证券，也不属于《商品交易法》中的商品。

| 属性 | 传统存款 | 支付型稳定币 |
|------|----------|--------------|
| 联邦保险或担保 | 在限额内受 FDIC 或 NCUA 保险 | 没有，发行人也不得作此宣传 |
| 能否付息 | 可以 | 发行人不得仅因持有、使用或留存稳定币而支付利息或收益 |
| 发行人破产时 | 按存款保险和银行处置规则处理 | 持有人对储备资产优先受偿 |
| 监管机构 | 联邦或州银行监管机构 | 视发行人类型，由联邦或州稳定币监管机构监管 |

付息禁令只针对发行人。法案没有写明交易平台能否向用户提供奖励，OCC 的提案曾推定，发行人与关联方及相关第三方的某些安排违反禁令；最终规则删除了这项推定，改为个案监督。稳定币收益也是数字资产市场结构法案（CLARITY Act）[在参议院受阻](https://www.orrick.com/en/Insights/2026/10/The-CLARITY-Act-Stalls-in-the-Senate-Whats-Next-for-Digital-Asset-Regulation)的争议之一。

##### 4.2 对持有人的权利保护（Holder Rights）

- **赎回**：发行人必须公开赎回政策和费用，费用变更至少提前 7 天通知。OCC 和 FDIC 规定，赎回不得晚于收到请求后的两个工作日，发行人可以先完成客户身份审查。24 小时内的赎回请求超过流通量的 10% 时，发行人须通知监管机构，并可申请延长期限。
- **破产优先权**：持有人对法定储备资产的求偿顺序先于其他债权人；储备不足时，未清偿部分在破产财产中也优先受偿。这不等于保证全额兑付。
- **信息披露**：持有人可以查阅月度储备报告、赎回政策和费用。

##### 4.3 跨境流动规则（Cross-Border Provisions）

外国发行人要通过美国的数字资产服务商提供稳定币，须同时满足四项条件：所在国监管制度被财政部认定与美国相当；已在 OCC 注册；在美国金融机构持有足以满足美国客户需求的储备；所在国不受美国全面制裁，也未被列为主要洗钱关注地。发行人还必须有能力执行美国的冻结、扣押等合法命令。

法案生效后，服务商仍有一段过渡期：到 2028 年 7 月 18 日，才全面禁止向美国境内人士提供不合格发行人的稳定币。对于不能执行合法命令的外国稳定币，限制自生效日起适用。

---

### 对主要稳定币的影响分析

据 [DefiLlama](https://defillama.com/stablecoins) 统计，2026 年 12 月中下旬，美元稳定币流通总额约 2800 亿美元，其中 USDT 约 1700 亿美元，USDC 约 690 亿美元，两者合计约占 85%。

#### 1. USDT（Tether）

USDT 的发行主体在美国境外。[2026 年 9 月底的储备](https://news.bitcoin.com/finance/tether-reports-1-5b-q3-profit-total-reserves-reach-191-5b/)约 1915 亿美元，以美国国债为主，但也有约 191 亿美元贵金属、84 亿美元比特币和 142 亿美元担保贷款，这几类资产不在 GENIUS Act 的储备清单内。Tether 采取两条路线：[USA₮](https://tether.io/news/tether-announces-the-launch-of-usat-the-federally-regulated-dollar-backed-stablecoin-made-in-america/) 于 2026 年 1 月推出，由美国的 Anchorage Digital Bank 发行；USDT 继续在全球流通，公司称正在向合规方向调整。

Tether 过去只提供季度储备鉴证，2026 年 8 月[宣布 KPMG 完成首次全面财务审计](https://www.theblock.co/news/business/2026-08-13-tether-kpmg-first-full-audit-usdt-clean-opinion-411760)，对 2025 年报表出具无保留意见。

#### 2. USDC（Circle）

USDC 的储备以现金、短期美国国债和国债回购为主，与法案要求较接近。在欧盟，其法国子公司凭[电子货币机构牌照](https://www.circle.com/en/pressroom/circle-is-first-global-stablecoin-issuer-to-comply-with-mica-eus-landmark-crypto-law)发行 USDC 和 EURC，并为[欧洲经济区内流通的部分](https://www.circle.com/legal/mica-usdc-whitepaper)单独持有储备。同一种稳定币要在两个辖区分别满足发行主体和储备要求。

#### 3. 其他美元稳定币

PYUSD、USDG、RLUSD 等有法币储备的稳定币需要取得合格发行人地位，或由合格机构发行。USDe 的支持资产来自[加密资产对冲和借贷等策略](https://docs.ethena.fi/)，不符合支付型稳定币的储备要求。BUSD 是监管导致项目退出的先例：Paxos 于 2023 年 2 月[按纽约州金融服务局的命令](https://www.dfs.ny.gov/consumers/alerts/Paxos_and_Binance)停止增发。

---

### GENIUS Act 与欧盟 MiCA 对比

| 维度 | GENIUS Act（美国） | MiCA（欧盟） |
|------|--------------------|--------------|
| **适用对象** | 支付型稳定币 | 电子货币代币（EMT，锚定单一官方货币）和资产参考代币（ART） |
| **监管机构** | 视发行人类型由 OCC、FDIC、美联储、NCUA 或州监管 | 成员国主管机关，重要代币由欧洲银行管理局参与监管 |
| **发行人** | 存款机构子公司、联邦或州合格发行人、注册外国发行人 | EMT 只能由信贷机构或电子货币机构发行；ART 发行人须获授权 |
| **储备** | 只限现金、存款、93 天内国债等清单资产 | EMT 至少 30% 存入信贷机构的独立账户，其余投资于低风险、高流动性资产 |
| **赎回** | 及时赎回，OCC 和 FDIC 规定一般不超过两个工作日 | EMT 持有人可随时按面值赎回 |
| **付息** | 禁止发行人付息 | 禁止 EMT 发行人和加密资产服务商付息 |
| **跨境** | 外国发行人须注册，且所在国制度被认定相当 | 获授权后可在欧盟各成员国经营 |
| **适用时间** | 2027 年 1 月 18 日生效 | 稳定币条款自 2024 年 6 月 30 日、其他条款自 2024 年 12 月 30 日适用；服务商过渡期最迟到 2026 年 7 月 1 日 |

MiCA 一栏依据[法规文本](https://eur-lex.europa.eu/eli/reg/2023/1114/oj)第 16 条、第 48 至 54 条、第 143 条和第 149 条。

---

### 全球稳定币监管格局

| 司法辖区 | 现状 |
|----------|------|
| 加拿大 | [《稳定币法》](https://www.parl.ca/DocumentViewer/en/45-1/bill/C-15/royal-assent)于 2026 年 3 月 26 日获御准，各条款生效日另行确定。非金融机构发行人须向加拿大央行登记，持有足额优质流动资产，按面值赎回，不得付息 |
| 英国 | 金融行为监管局（FCA）于 2026 年 6 月发布[稳定币发行最终规则](https://www.fca.org.uk/publications/policy-statements/cryptoasset-regime)，新制度自 2027 年 10 月 25 日起实施 |
| 新加坡 | 金融管理局（MAS）于 2023 年 8 月确定框架，适用于在当地发行、锚定新加坡元或 G10 货币的单一货币稳定币；2026 年 9 月就[立法修订](https://www.mas.gov.sg/news/media-releases/2026/mas-consults-on-legislative-amendments-to-implement-stablecoin-regulatory-framework)征求意见 |
| 中国香港 | 《稳定币条例》于 2025 年 8 月 1 日生效；金管局于 2026 年 4 月 10 日[发出首批牌照](https://www.hkma.gov.hk/eng/news-and-media/press-releases/2026/04/20260410-4/)，持牌人为碇点金融科技有限公司和香港上海汇丰银行 |
| 日本 | 在《资金结算法》下把法币挂钩稳定币作为“电子支付手段”监管，中介业务须注册 |
| 中国内地 | 2026 年 2 月，中国人民银行等八部门[发文](https://www.pbc.gov.cn/tiaofasi/144941/3581332/2026020619591971323/index.html)重申虚拟货币相关业务属于非法金融活动，并规定未经依法同意，任何单位和个人不得在境外发行挂钩人民币的稳定币 |

```mermaid
timeline
    title 主要稳定币监管制度的时间线
    2023年8月 : 新加坡 MAS<br>确定稳定币框架
    2024年6月 : 欧盟 MiCA<br>稳定币条款<br>开始适用
    2025年7月 : 美国<br>GENIUS Act<br>签署
    2025年8月 : 香港<br>《稳定币条例》<br>生效
    2026年3月 : 加拿大<br>《稳定币法》<br>获御准
    2026年4月 : 香港发出首批<br>发行人牌照
    2026年6月 : 英国 FCA<br>发布最终规则
    2027年1月 : GENIUS Act<br>生效
    2027年10月 : 英国新制度实施
```

这些制度在足额储备、按面值赎回和发行人准入上较为接近，差别主要在储备范围、外国发行人的准入和规则生效时间。

---

### 对 DeFi 的影响

#### 1. 协议、前端与服务商

法案监管发行人，也监管从事兑换、转移和托管等业务的数字资产服务商。账本协议、自托管软件的开发、交易验证和参与流动性池不属于服务商业务，个人之间不经中介的直接转账和自托管钱包交易也不在第 3 条限制之内。因此，同一个 DeFi 应用中，合约部署者、网站运营者和托管方的义务可能不同，要按实际业务判断。

#### 2. 借贷协议与去中心化交易所

借贷协议和流动性池通常同时使用多种稳定币。选择资产时，除价格和流动性外，还要检查：

- 发行人是否已获许可，或已有待审申请；
- 目标用户能否直接赎回，还是只能在二级市场卖出；
- 合约中有无冻结和黑名单功能，协议持有的余额被冻结时如何处理；
- 使用的是发行人原生发行的代币，还是跨链桥包装的代币。后者还要承担桥的风险，见[跨链协议与互操作性](interoperability.md)。

#### 3. DAI 等去中心化稳定币

支付型稳定币的定义要求发行人承担按固定金额赎回的义务。DAI 由用户在 Maker 协议（现名 Sky）中[存入超额抵押品](https://makerdao.com/en/whitepaper/)生成，并可[按 1:1 升级为 USDS](https://www.theblock.co/news/ecosystems/2024-08-27-makerdao-mkr-sky-dai-stablecoin-usds-313235)。它没有传统意义上的发行公司，能否落入这一定义，监管机构尚未给出明确结论。

法案没有直接禁止非支付型稳定币，只要求财政部研究其类型、储备、算法和治理风险，重点包括仅靠同一发起人创建的另一种代币维持价格的稳定币。TerraUSD 就属于这类设计。

---

### 小结

GENIUS Act 把支付型稳定币限定为由合格发行人发行、有足额短期资产支持、可按面值赎回的支付工具。OCC 和 FDIC 已完成主要规则，美联储、NCUA、财政部和反洗钱规则仍待定稿。判断一种稳定币能否在美国使用，应先确认发行人的许可状态，再核对储备报告、赎回条件和所在链上的代币版本。

---

### 参考资源

- [GENIUS Act 法律文本](https://www.govinfo.gov/content/pkg/PLAW-119publ27/html/PLAW-119publ27.htm)
- [OCC 最终规则公告](https://www.occ.gov/news-issuances/bulletins/2026/bulletin-2026-50.html)
- [OCC 申请与豁免指引](https://www.occ.gov/news-issuances/bulletins/2026/bulletin-2026-65.html)
- [FDIC 最终规则](https://www.federalregister.gov/documents/2026/12/14/2026-25361/approval-requirements-for-issuance-of-payment-stablecoins-by-subsidiaries-of-fdic-supervised-insured)
- [欧盟 MiCA 法规文本](https://eur-lex.europa.eu/eli/reg/2023/1114/oj)
