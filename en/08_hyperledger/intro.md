## The Hyperledger Project

<img src="_images/hyperledger_logo.png" width="260" alt="Hyperledger logo">

In December 2015, the [Linux Foundation](https://www.linuxfoundation.org) announced the launch of Hyperledger as a collaborative project. On February 9, 2016, it announced [30 founding corporate members](https://www.linuxfoundation.org/press/press-release/linux-foundations-hyperledger-project-announces-30-founding-members-and-code-proposals-to-advance-blockchain-technology), including IBM, Accenture, Intel, J.P. Morgan, R3, Digital Asset (DAH), DTCC, Fujitsu, Hitachi, SWIFT, and Cisco. On September 16, 2024, the Linux Foundation officially launched [LF Decentralized Trust](https://www.lfdecentralizedtrust.org/announcements/linux-foundation-decentralized-trust-launches-with-17-projects-100-founding-members) (LFDT), bringing the Hyperledger Foundation, Trust Over IP, and other communities under one umbrella organization for decentralized trust technologies.

The project received many open source contributions from the outset. IBM contributed more than 40,000 lines of existing [Open Blockchain](https://github.com/openblockchain) code. Digital Asset donated the Hyperledger trademark along with enterprise code and developer resources, R3 contributed a new architecture for financial transactions, and Intel contributed distributed ledger code.

LFDT manages projects through four lifecycle states: Incubation, Graduated, Dormant, and Archived. The [overview of top-level projects](project.md) explains each one. Representative entries in the [LFDT project directory](https://www.lfdecentralizedtrust.org/projects) include:

* Graduated: Fabric, Besu, Cacti, FireFly, Hiero, Indy, and Iroha.
* Incubating: AnonCreds, Identus, Web3j, Paladin, Chaguar (formerly Fabric-X), and others.

Early projects including Sawtooth, Aries, Composer, Burrow, Quilt, Ursa, Grid, Transact, and Avalon have been archived.

Hyperledger projects use the Apache License 2.0. This business-friendly license allows users to modify code and redistribute it as open source or commercial software, provided they retain the original copyright notices. The community also adopted three [basic principles](https://github.com/hyperledger/hyperledger) early on:

* Emphasize modular design in areas such as transactions, contracts, consensus, identity, and storage.
* Prioritize code readability so developers can easily add and extend features and modules.
* Follow a sustainable development path by continually adding and refining projects as requirements become clearer and new use cases emerge.

Membership grew from 30 in early 2016 to [270 in May 2019](https://www.lfdecentralizedtrust.org/announcements/2019/05/09/hyperledger-community-deployment-and-development-momentum-continues). The [overview of top-level projects](project.md) lists when each project joined the community.

Companies from China that joined the community include Huawei, Baidu, and Tencent. Institutions and universities took part as associate members, including the Bank of England, MIT Connection Science, the UCLA Blockchain Lab, Peking University, and Zhejiang University.

Where Bitcoin focused on digital currency and Ethereum on programmable contracts, Hyperledger addressed the needs of businesses sharing a ledger. Companies in a consortium could agree on who could join the network, inspect records, or approve transactions.

Fabric illustrates this approach. Channels and fine-grained access controls limit who can see data. Transaction processing separates endorsement, ordering, and validation before commitment. A modular architecture lets organizations adapt the platform to their governance and audit requirements.
