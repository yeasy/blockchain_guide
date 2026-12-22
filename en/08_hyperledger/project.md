## Major Projects

Hyperledger projects host their code primarily in the [hyperledger organization on GitHub](https://github.com/hyperledger/) and in related LFDT organizations. The [LFDT project directory](https://www.lfdecentralizedtrust.org/projects) has the full list. The following table lists the projects covered in this chapter in the order they joined the community, along with their current status.

| Project | Purpose | Joined | Status |
|---|---|---|---|
| [Fabric](https://github.com/hyperledger/fabric) | Permissioned distributed ledger platform | March 2016 | Graduated |
| [Sawtooth](https://github.com/hyperledger-archives/sawtooth-core) | Distributed ledger platform | April 2016 | Archived |
| [Explorer](https://github.com/hyperledger-labs/blockchain-explorer) | Blockchain explorer | August 2016 | Moved to Labs; repository archived |
| [Iroha](https://github.com/hyperledger-iroha/iroha) | Distributed ledger platform | October 2016 | Graduated |
| [Cello](https://github.com/hyperledger-cello/cello) | Blockchain network deployment and management | January 2017 | Moved to Labs in May 2025 |
| [Indy](https://github.com/hyperledger-indy/indy) | Ledger for decentralized identity | March 2017 | Graduated |
| [Composer](https://github.com/hyperledger/composer) | Application framework for Fabric | March 2017 | Archived |
| [Burrow](https://github.com/hyperledger-archives/burrow) | Permissioned blockchain with EVM support | April 2017 | Archived |
| [Quilt](https://github.com/hyperledger-archives/quilt) | Java implementation of Interledger | October 2017 | Archived |
| [Caliper](https://github.com/hyperledger-caliper/caliper) | Performance benchmarking tool | March 2018 | Moved to Labs |
| [Ursa](https://github.com/hyperledger-archives/ursa) | Cryptographic library | November 2018 | Archived |
| [Grid](https://github.com/hyperledger-archives/grid) | Supply chain application framework | December 2018 | Archived |
| [Transact](https://github.com/hyperledger-archives/transact) | Transaction execution engine | May 2019 | Archived |
| [Aries](https://www.lfdecentralizedtrust.org/projects/aries) | Client components for digital identity | May 2019 | Archived |
| [Besu](https://github.com/besu-eth/besu) | Ethereum client | August 2019 | Graduated |
| [Avalon](https://github.com/hyperledger-archives/avalon) | Trusted off-chain computing | September 2019 | Archived |

The following diagram keeps the early classification into frameworks, tools, and libraries and arranges the projects by current status. All four graduated projects are frameworks, all three projects that moved to Labs are tools, and every library has been archived.

![Hyperledger projects by category and status: 4 graduated, 3 moved to Labs, 9 archived](_images/top_projects.svg)

The [LFDT project lifecycle](https://lf-decentralized-trust.github.io/governance/governing-documents/project-lifecycle/) has four states:

* Incubation. A new project submits a proposal to the LFDT Technical Advisory Council (TAC) describing its purpose, scope, maintainers, and development plans. It enters Incubation once the TAC approves the proposal.
* Graduated. A project may apply to graduate after it meets the incubation exit criteria.
* Dormant. Normal development has paused or slowed, or the project is being deprecated. A project that stays dormant for six months is archived automatically. If development resumes before then, the project reenters Incubation.
* Archived. Development has ended. To resume, the project must submit a new proposal and start again in Incubation.

At each annual review, the TAC decides whether to maintain, upgrade, or downgrade a project’s state. It also reassesses the state at the mid-year update if a project is struggling to meet its requirements. LFDT Labs hosts experimental projects and sits outside these four states.

### Fabric Project

<img src="_images/fabric.png" width="220" alt="Hyperledger Fabric logo">

The initial code for [Fabric](https://github.com/hyperledger/fabric) came mainly from IBM and Digital Asset. Approved for incubation at the end of March 2016, it was the first project to join Hyperledger.

Fabric was an early open source platform for consortium blockchains and is written in Go. Its pluggable, extensible design and permission management let participating organizations control access to a shared ledger. It also includes subprojects such as [Fabric CA](https://github.com/hyperledger/fabric-ca), [Fabric Gateway](https://github.com/hyperledger/fabric-gateway), and client libraries for multiple languages.

Fabric 2.5.x is the long-term support release series. Fabric 3.x is the main series for new features. Version 3.0 introduced a Byzantine fault-tolerant (BFT) ordering service and removed mechanisms deprecated in 2.x, including the system channel. Both series receive maintenance releases. Consult the official release notes and upgrade documentation when choosing a version for a production network.

### Sawtooth Project

<img src="_images/sawtooth.png" width="220" alt="Hyperledger Sawtooth logo">

Intel and other companies submitted [Sawtooth](https://github.com/hyperledger-archives/sawtooth-core) to the community in April 2016. It is a distributed ledger platform written mainly in Python.

Sawtooth supports several consensus algorithms. One of them, Proof of Elapsed Time (PoET), uses the trusted execution environment in Intel processors to select a block producer with little energy use. Developers define application logic as transaction families.

Sawtooth was archived in February 2024 at the maintainers’ request. The [Splinter community](https://github.com/splintercommunity/sawtooth-core/) now maintains it.

### Iroha Project

<img src="_images/iroha.png" width="220" alt="Hyperledger Iroha logo">

Soramitsu and other companies submitted [Iroha](https://github.com/hyperledger-iroha/iroha) to the community in October 2016. This ledger platform for permissioned and consortium blockchains provides account and asset management, on-chain permissions, and smart contracts.

The first generation, Iroha 1, was written in C++. The main repository now uses Rust. The same codebase supports two deployment tracks: Iroha 2 for self-hosted permissioned or consortium networks, and Iroha 3 for the SORA Nexus network. The repository also includes Swift and Android SDKs, continuing the project’s support for mobile applications.

### Explorer Project

<img src="_images/explorer.png" width="220" alt="Hyperledger Explorer logo">

Intel, DTCC, IBM, and other companies submitted Explorer to the community in August 2016. This blockchain explorer was built with Node.js. Its web interface showed the block count, transaction activity, and network conditions of the underlying blockchain.

The project later moved to LFDT Labs. Its [repository](https://github.com/hyperledger-labs/blockchain-explorer) was archived in February 2026 and is now read-only.

### Cello Project

<img src="_images/cello.png" width="220" alt="Hyperledger Cello logo">

The IBM engineering team I led contributed [Cello](https://github.com/hyperledger-cello/cello) to the community in January 2017. Designed as an operating system for blockchain networks, it automates deployment and manages networks at runtime, so application developers do not have to set up and maintain the underlying platform. Several companies have used it to build Blockchain-as-a-Service (BaaS) platforms.

Cello is written primarily in Python and JavaScript. It supports bare metal, virtual machines, and container clouds using Swarm or Kubernetes. In May 2025, the TAC voted to move Cello to LFDT Labs. The early analytics repository, [cello-analytics](https://github.com/hyperledger-cello/cello-analytics), has been archived.

### Indy Project

<img src="_images/indy.png" width="220" alt="Hyperledger Indy logo">

The Sovrin Foundation launched [Indy](https://github.com/hyperledger-indy/indy), which joined Hyperledger in late March 2017. Indy is a distributed ledger built for decentralized identity. It registers decentralized identifiers (DIDs) and supports privacy-preserving verifiable credentials.

Indy is written primarily in Python. Its core repositories are indy-node for ledger nodes, indy-plenum for consensus, and indy-vdr for ledger access. The earlier indy-sdk, indy-crypto, and indy-agent repositories have been archived.

### Composer Project

<img src="_images/composer.png" width="220" alt="Hyperledger Composer logo">

An IBM team contributed [Composer](https://github.com/hyperledger/composer) to the community in late March 2017 to simplify Fabric application development. Developers defined application logic in JavaScript, then added models for resources, participants, and transactions along with access rules. Composer used these definitions to generate Fabric chaincode.

Composer was built primarily with Node.js. Feature development ended in August 2019, and the repository was later archived.

### Burrow Project

<img src="_images/burrow.png" width="220" alt="Hyperledger Burrow logo">

Monax, Intel, and other companies submitted [Burrow](https://github.com/hyperledger-archives/burrow) to the community in April 2017. Written in Go and formerly known as eris-db, it is now archived.

Burrow was a permissioned smart contract platform that supported the Ethereum Virtual Machine. It used Tendermint consensus and provided permission management.

### Quilt Project

<img src="_images/quilt.png" width="220" alt="Hyperledger Quilt logo">

NTT, Ripple, and other companies submitted [Quilt](https://github.com/hyperledger-archives/quilt) to the community in October 2017. It is a Java implementation of the Interledger protocol for transferring funds between different ledgers. The project was archived in 2022.

### Caliper Project

<img src="_images/caliper.png" width="220" alt="Hyperledger Caliper logo">

Huawei submitted [Caliper](https://github.com/hyperledger-caliper/caliper) to the community in March 2018. This blockchain benchmarking tool, built with Node.js, measures throughput, latency, success rate, and resource utilization.

Early versions of Caliper supported Fabric, Sawtooth, Burrow, and other platforms. The current version lists support only for Fabric 2.x. TAC minutes from January 2026 record that the project had moved to LFDT Labs.

### Ursa Project

<img src="_images/ursa.png" width="220" alt="Hyperledger Ursa logo">

Developers from Fujitsu, Sovrin, Intel, DFINITY, State Street, IBM, Bitwise IO, and other organizations launched [Ursa](https://github.com/hyperledger-archives/ursa), a cryptographic library that joined the community in November 2018. Written primarily in Rust, it consisted of Libursa for cryptographic primitives and Libzmix for zero-knowledge proofs.

The project ended in April 2023. Components still in use moved to other projects: CL signatures to AnonCreds, BBS+ signatures to Aries, and BLS signatures to Indy.

### Grid Project

<img src="_images/grid.png" width="220" alt="Hyperledger Grid logo">

Cargill, Intel, and Bitwise IO submitted [Grid](https://github.com/hyperledger-archives/grid) to the community in December 2018. It provided smart contracts, data models, domain models, and sample applications for supply chain use cases.

Grid was written primarily in Rust and ran smart contracts on Sabre, an engine based on WebAssembly (WASM). The project has been archived, and its code has moved to the Splinter community.

### Transact Project

<img src="_images/transact.png" width="220" alt="Hyperledger Transact logo">

Bitwise IO, Cargill, Intel, IBM, HACERA, and other companies submitted [Transact](https://github.com/hyperledger-archives/transact) to the community in May 2019. This platform-agnostic transaction execution library let other ledger frameworks manage transaction execution and state, and run contracts targeting the EVM, WebAssembly, and other environments.

The project has been archived. The [Splinter community](https://github.com/splintercommunity/transact) now maintains it.

### Aries Project

<img src="_images/aries.png" width="220" alt="Hyperledger Aries logo">

Sovrin, C3I, Evernym, and other organizations submitted [Aries](https://www.lfdecentralizedtrust.org/projects/aries) to the community in May 2019. It provided digital identity clients with a shared cryptographic wallet, a reusable agent framework, and off-chain messaging protocols.

Aries is now archived. According to the official project page, its core components have moved to ACA-Py, Bifold Wallet, Credo-TS, VCX, DIF Aries RFCs, Aries Agent Test Harness, and several LFDT Labs repositories. Follow development at these new locations.

### Besu Project

<img src="_images/besu.png" width="220" alt="Hyperledger Besu logo">

Consensys, HACERA, J.P. Morgan, Red Hat, and other companies contributed [Besu](https://github.com/besu-eth/besu) to the community in August 2019. Besu is an Ethereum client written in Java.

It can serve as an execution client on Ethereum Mainnet, where it must be paired with a consensus client. It can also run permissioned private networks that use QBFT or IBFT 2.0 consensus.

### Avalon Project

<img src="_images/avalon.png" width="220" alt="Hyperledger Avalon logo">

Intel, IEX, IBM, Consensys, and other companies contributed [Avalon](https://github.com/hyperledger-archives/avalon) to the community in September 2019. It moved compute-intensive or privacy-sensitive processing to trusted off-chain environments, while the blockchain enforced execution policies and kept an audit trail. The project has been archived.
