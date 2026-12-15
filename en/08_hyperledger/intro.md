## Introduction to Hyperledger

![Hyperledger project](_images/hyperledger_logo.png)

In December 2015, the [Linux Foundation](https://www.linuxfoundation.org), a leading organization in the open source community, announced the launch of Hyperledger as a collaborative project. On February 9, 2016, it announced [30 founding corporate members](https://www.linuxfoundation.org/press/press-release/linux-foundations-hyperledger-project-announces-30-founding-members-and-code-proposals-to-advance-blockchain-technology), including IBM, Accenture, Intel, J.P. Morgan, R3, DAH, DTCC, Fujitsu, Hitachi, SWIFT, and Cisco. On September 16, 2024, the Linux Foundation officially launched [LF Decentralized Trust](https://www.lfdecentralizedtrust.org/announcements/linux-foundation-decentralized-trust-launches-with-17-projects-100-founding-members), bringing the Hyperledger Foundation, Trust Over IP, and other communities under a broader umbrella organization for decentralized trust technologies. Hyperledger technologies became LFDT projects. The [LFDT website](https://www.lfdecentralizedtrust.org/projects) maintains the authoritative project list.

The project received many open source contributions from the outset. IBM contributed more than 40,000 lines of existing [Open Blockchain](https://github.com/openblockchain) code. Digital Asset contributed resources for enterprises and developers, R3 contributed a new architecture for financial transactions, and Intel contributed distributed ledger code.

Hyperledger is a collection of projects under LFDT that serve different purposes and use cases. The official directory lists projects by lifecycle stage, including incubating, graduated, dormant, and archived. Representative projects include Fabric, Besu, Cacti, FireFly, Indy, Iroha, AnonCreds, Identus, and Web3j. Sawtooth and Aries are archived. Hyperledger ended active maintenance of Sawtooth in February 2024 at the maintainers’ request. All projects use the Apache License 2.0 and share the following [basic principles](https://github.com/hyperledger/hyperledger):

* Emphasize modular design in areas such as transactions, contracts, consensus, identity, and storage.
* Prioritize code readability so developers can easily add and extend features and modules.
* Follow a sustainable development path by continually adding and refining projects as requirements become clearer and new use cases emerge.

*Note: Some early projects, including Composer, Quilt, Ursa, and Avalon, have been archived or are no longer maintained. For current status, consult the LFDT project directory, individual project pages, and governance sites. This chapter no longer uses the earlier lifecycle labels “Active,” “Exit,” and “End of Life.”*

The chart tracks Hyperledger membership from 2016 to May 2019. The labels mark the addition of new projects.

![Hyperledger membership and project launches, 2016–2019](_images/community_growth.png)

The community has hundreds of prominent companies and institutions as members worldwide. Many are based in China, including industry leaders such as Huawei, Baidu, and Tencent. Numerous institutions and universities have also joined Hyperledger as associate members, including the Bank of England, MIT Connection Science, the UCLA Blockchain Lab, Peking University, and Zhejiang University.

Where Bitcoin focused on digital currency and Ethereum on programmable contracts, Hyperledger addressed the needs of businesses sharing a ledger. Companies in a consortium could agree on who could join the network, inspect records, or approve transactions.

Fabric illustrates this approach. Channels and fine-grained access controls limit who can see data. Transaction processing separates endorsement, ordering, and validation before commitment. A modular architecture lets organizations adapt the platform to their governance and audit requirements.

*Note: The Apache License 2.0 is a widely used, business-friendly open source license. It encourages code sharing, respects the original authors’ copyrights, and allows users to modify and redistribute code as open source or commercial software. Its ease of use for commercial enterprises has earned it broad industry support.*
