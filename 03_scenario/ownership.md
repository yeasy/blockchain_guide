## 权属管理与溯源

区块链可用于管理和追踪产权、版权等权属记录，对象既包括汽车、房屋、艺术品等贵重物品，也包括数字出版物等可以标记的数字资源。

权属管理要解决的问题主要有：

* 物品所有权的确认和管理；
* 交易的安全性和可靠性保障；
* 必要的隐私保护机制。

以房屋交易为例。买卖双方往往依托中介机构完成交易，并通过纸质材料证明房屋所有权，但中介机构也未必能确保交易正常进行。

利用区块链，物品权属记录或权利凭证的哈希、状态变更可以写入链上，降低单方篡改记录的空间。对于房屋、艺术品等现实资产，链上记录仍需要与登记机关、合同文本和线下交付机制衔接；智能合约也只能在可验证条件满足时自动执行约定动作。

早期项目公正通（Factom）把待确权数据的指纹存入分布式账本，希望用于审计、医疗记录、财产契据等场景。公司因未能获得后续融资，2020 年[启动解散程序](https://www.theblock.co/news/ecosystems/2020-04-03-blockchain-firm-factom-begins-dissolution-process-after-failing-to-source-additional-funding-60885)；其协议 2022 年 10 月经硬分叉[升级为 Accumulate](https://www.inveniam.io/resources/insights/the-accumulate-era-has-begun)。

### 防伪与溯源

共享且难以篡改的记录也可用于打击造假。Everledger 把钻石的颜色、清晰度、切割和重量等 40 多项特征作为数字指纹记录在区块链上，并于 2017 年宣布与 IBM 合作，让生产商、加工商、运送方和零售商共享记录。该公司因资金耗尽，2023 年其澳大利亚子公司[进入清算](https://www.jewellermagazine.com/Article/12354/Thats-all-folks-Everledgers-19-million-liquidation)，英国子公司也停业清算。

在食品领域，沃尔玛、IBM 与清华大学 2016 年 10 月宣布合作，试点用区块链追踪中国门店销售的猪肉；沃尔玛与 IBM 还同时试点追踪美国门店销售的芒果。据[项目案例](https://www.lfdecentralizedtrust.org/case-studies/walmart-case-study)介绍，基于超级账本 Fabric 的系统把芒果的溯源时间从 7 天缩短到 2.2 秒，沃尔玛随后要求新鲜绿叶蔬菜供应商接入。

### 其他项目

在教育领域，麻省理工学院媒体实验室（MIT Media Lab）与 Learning Machine 公司发起的 [Blockcerts](https://www.blockcerts.org/) 是区块链数字证书的开放标准，用人单位可据此核验学历证书是否由学校签发、有无改动。2017 年夏，麻省理工学院[试点](https://news.mit.edu/2017/mit-debuts-secure-digital-diploma-using-bitcoin-blockchain-technology-1017)向 111 名毕业生提供数字学位证书。

其他相关项目还包括：

* Tierion：把数据指纹锚定到公有链上，生成时间戳证明，用于文档存证和审计追踪。
* Chronicled：早期为正品球鞋添加电子标签并上链鉴定，后来转向医药供应链，运营 MediLedger 网络（见“[医疗健康](healthcare.md)”一节）。
* Mediachain：用元数据协议把内容创作者与作品对应起来，2017 年被 Spotify 收购，团队并入该公司。
