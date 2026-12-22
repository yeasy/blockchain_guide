## DePIN：去中心化物理基础设施

DePIN（Decentralized Physical Infrastructure Networks，去中心化物理基础设施网络）用代币奖励分散的参与者，由他们出资部署无线热点、传感器、显卡、硬盘等设备，再把汇集起来的服务卖给用户。区块链负责记录贡献、结算费用和发放奖励，设备和服务本身都在链下。

据 [Cointelegraph 转述的 Messari 报告](https://cointelegraph.com/news/depin-revenues-grow-despite-token-losses)，2025 年 DePIN 代币的市值约 100 亿美元，全年链上收入约 7200 万美元。两者的差距说明，多数网络的付费需求仍远小于代币估值所反映的预期。

### 核心逻辑与代币飞轮

电信基站、测绘车队、充电网络等传统基础设施通常由大公司投资，资金需求大，建设周期长。DePIN 把设备投资分散给众多参与者，再用代币补偿早期使用不足的阶段。这种设计常称为**代币飞轮（Token Flywheel）**：

1. **启动期激励**：网络用户很少时，协议发放代币奖励，吸引参与者购买并部署设备。
2. **形成供给**：设备达到一定密度后，网络能够提供可用的覆盖、算力或数据。
3. **引入付费需求**：企业和开发者为服务付费。
4. **费用回流**：协议用服务费回购并销毁代币，或直接支付给设备运营者，逐步取代新增发行的奖励。

这一循环能否成立，关键在第三步。没有付费需求，奖励只能来自新增代币，参与者的收益也就取决于代币价格。

### 主要细分领域

常见的分类方法是按资源是否依赖地理位置，分为物理资源网络和数字资源网络。

#### 1. 物理资源网络（Physical Resource Networks，PRN）

设备必须部署在特定地点，不同地点的贡献不能互相替代。

* **无线网络**：**Helium** 的物联网网络用 LoRaWAN 连接低功耗设备；移动网络则由各地的 Wi-Fi 热点为电信运营商分流数据。运营商以美元计价的数据积分付费，数据积分只能通过[销毁 HNT](https://docs.helium.com/tokens/data-credit/) 生成。面向消费者的 Helium Mobile 业务已于 2026 年 6 月[出售给 Noble Mobile](https://fortune.com/2026/06/02/andrew-yang-business-acquires-helium-mobile/)，Helium 网络继续为运营商提供分流。
* **测绘与车辆数据**：**Hivemapper** 用专用行车记录仪采集街景，由 [Bee Maps](https://beemaps.com/docs/introduction) 向企业出售地图数据；**DIMO** [汇集多个品牌的联网车辆数据](https://dimo.org/)，应用须经车主授权才能读取。
* **能源网络**：**Arkreen** 采集分布式光伏的发电数据并在链上核证；**Powerledger** 为电力企业和社区提供[点对点电力交易与绿电溯源平台](https://powerledger.io/)。这类项目须接入当地电力市场，并不能绕开电网运营者。

#### 2. 数字资源网络（Digital Resource Networks，DRN）

算力、存储和带宽可以远程使用，对设备位置的要求较低。

* **计算**：**Render Network**（代币 RENDER）从三维渲染起步，后来增加了[生成式 AI 图像工具](https://rendernetwork.com/)；**io.net** 汇集各地的 GPU，供 AI 训练和推理租用。
* **存储**：**Filecoin** 由存储提供者竞争报价，并以密码学证明确认数据仍在保存；**Arweave** 用一次性付费支持长期存储。
* **带宽**：**Grass** 让用户[出让闲置的家庭带宽](https://www.grass.io/)，用于采集公开网页数据。

### 优势与风险

#### 主要优势

* **分散初始投资**：项目方无须独自购买全部设备，网络可以在多个地区同时扩张。
* **利用闲置资源**：闲置显卡、硬盘和带宽的边际成本较低，部分服务的报价可以低于云服务商。比较时还要计入稳定性、数据安全、技术支持和故障重试的成本。

#### 主要风险

* **收入不足以支撑奖励**：Helium 的数据说明了奖励与收入的关系。2026 年 6 月，运营商的结算价格从每 GB 0.50 美元降到约 0.10 美元。[第三季度](https://solanacompass.com/news/helium-q3-2026-tokenholder-report-data-credits-fall-to-718k-as-venue-wi-fi-lifts-access-points-33-and-hnt-issuance-hits-1358m)的付费流量比上季度减少 21%，数据积分收入从 335 万美元降到约 72 万美元；同期 HNT 发行量从 202 万枚增至 1358 万枚，其中约 1084 万枚拨入由 Nova Labs 管理的运营与增长资金，发给设备部署者的约 203 万枚；用于生成数据积分的销毁量只有约 300 万枚。评估一个网络，应分别查看付费收入、代币发行量和设备运营者的实际收益。
* **虚报贡献**：设备由参与者控制，可能伪造位置、流量或硬件型号。2024 年 4 月，io.net 称约 [180 万个伪造的 GPU](https://www.theblock.co/post/291315/solana-based-depin-io-net-ceo-claims-network-was-attacked-in-detailed-postmortem) 试图接入网络、骗取奖励。常见对策有硬件证明、随机抽查、邻近设备互证和质押罚没，但都不能完全排除作弊。
* **服务质量不一**：设备、网络和维护水平各不相同，需要冗余和质量评分，才能向企业承诺服务等级。
* **监管要求**：无线电频谱、电信、电力交易、地图测绘和个人数据分别受不同法律约束。代币发行也可能涉及证券法。SEC 工作人员 2025 年 9 月向 [DoubleZero 出具不采取行动函](https://www.mofo.com/resources/insights/251020-sec-staff-issues-no-action-relief-for-depin-doublezero-foundation)，但只适用于该项目所述的代币分配方式，不能推广到所有 DePIN 代币。
* **设备折旧**：参与者承担硬件贬值、电费和故障风险。协议升级或奖励规则改变后，专用设备可能难以转作他用。
