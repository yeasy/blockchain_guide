## 超级账本项目简介

<img src="_images/hyperledger_logo.png" width="260" alt="Hyperledger 标志">

2015 年 12 月，[Linux 基金会](https://www.linuxfoundation.org)宣布启动超级账本（Hyperledger）联合项目；2016 年 2 月 9 日，公布了 [30 家创始企业成员](https://www.linuxfoundation.org/press/press-release/linux-foundations-hyperledger-project-announces-30-founding-members-and-code-proposals-to-advance-blockchain-technology)，包括 IBM、Accenture、Intel、J.P. Morgan、R3、Digital Asset（DAH）、DTCC、Fujitsu、Hitachi、SWIFT、Cisco 等。2024 年 9 月 16 日，Linux 基金会正式启动 [LF Decentralized Trust](https://www.lfdecentralizedtrust.org/announcements/linux-foundation-decentralized-trust-launches-with-17-projects-100-founding-members)（LFDT），将 Hyperledger Foundation、Trust Over IP 等社区纳入这一去中心化信任技术的伞形组织。

成立之初，项目就收到多家企业的贡献：IBM 提供了 4 万多行已有的 [Open Blockchain](https://github.com/openblockchain) 代码，Digital Asset 捐赠了 Hyperledger 商标，并贡献了企业级代码和开发者资源，R3 提出了新的金融交易架构，Intel 贡献了分布式账本代码。

LFDT 按孵化、毕业、休眠、归档四种状态管理项目，各状态的含义见[顶级项目介绍](project.md)。[LFDT 项目目录](https://www.lfdecentralizedtrust.org/projects)中的代表性项目包括：

* 已毕业：Fabric、Besu、Cacti、FireFly、Hiero、Indy、Iroha；
* 孵化中：AnonCreds、Identus、Web3j、Paladin、Chaguar（原 Fabric-X）等。

Sawtooth、Aries、Composer、Burrow、Quilt、Ursa、Grid、Transact、Avalon 等早期项目已经归档。

超级账本的项目采用 Apache 2.0 许可。这一许可对商业使用较为友好，允许修改代码，并以开源或商业软件的形式再发布，同时要求保留原作者的版权声明。社区早期还确立了三条[基本原则](https://github.com/hyperledger/hyperledger)：

* 重视模块化设计，覆盖交易、合约、共识、身份、存储等技术环节；
* 重视代码可读性，便于添加和扩展功能与模块；
* 保持可持续的演化路线，随需求和应用场景的变化增加和改进项目。

会员从 2016 年初的 30 家增加到 [2019 年 5 月的 270 家](https://www.lfdecentralizedtrust.org/announcements/2019/05/09/hyperledger-community-deployment-and-development-momentum-continues)，各项目进入社区的时间见[顶级项目介绍](project.md)。

先后加入社区的中国企业有华为、百度、腾讯等；英格兰银行、MIT Connection Science、UCLA 区块链实验室、北京大学、浙江大学等机构和高校则以联合会员身份参与。

比特币侧重数字货币，以太坊侧重可编程合约，超级账本面向的则是需要共享账本的企业联盟：成员可以约定谁能加入网络、谁能查看记录、谁来批准交易。

Fabric 体现了这一思路：通道和细粒度访问控制限定数据的可见范围，交易经过背书、排序和验证后才提交，模块化架构便于各组织按自己的治理和审计要求调整平台。
