## Overview of Top-Level Projects

Hyperledger/LFDT projects host their code primarily on [GitHub](https://github.com/hyperledger/) and under the associated LFDT organizations. For the current list of projects, see [LFDT Projects](https://www.lfdecentralizedtrust.org/projects) and the project matrix. The following list covers representative and historical projects discussed in this chapter, in order of contribution.

* [Fabric](https://github.com/hyperledger/fabric): A graduated LFDT/Hyperledger project that includes [Fabric](https://github.com/hyperledger/fabric), [Fabric CA](https://github.com/hyperledger/fabric-ca), Fabric Gateway, and client libraries for multiple languages. Fabric aims to provide a core blockchain platform with permission management and a pluggable architecture. IBM and DAH launched the project in late 2015. The current long-term support release series is 2.5.x. The 3.x series has been released and introduces features such as a BFT ordering service.
* [Sawtooth](https://github.com/hyperledger-archives/sawtooth-core) [Archived]: Includes arcade, [core](https://github.com/hyperledger-archives/sawtooth-core), dev-tools, [validator](https://github.com/hyperledger-archives/sawtooth-validator), and mktplace. Intel was the principal founder and contributor of this blockchain platform, which supports a hardware-based consensus mechanism called Proof of Elapsed Time (PoET). Intel contributed Sawtooth to the community in April 2016. The project is now archived. At the maintainers’ request, active maintenance within the Hyperledger community ended in February 2024. Guidance on subsequent maintenance points to the Splinter community.
* [Blockchain Explorer](https://github.com/hyperledger-labs/blockchain-explorer) [Labs/Archived]: Provided a web interface for quickly viewing and querying the status of a connected blockchain, including its block count and transaction history. DTCC, IBM, Intel, and others supported development and contributed the project to the community in August 2016. The repository has moved to hyperledger-labs and is now archived and read-only.
* [Iroha](https://github.com/hyperledger-iroha/iroha): A ledger platform implemented in C++ with numerous features for web and mobile applications. Soramitsu was the principal founder and contributor, launching the project in October 2016.
* [Cello](https://github.com/hyperledger-cello/cello): Provides deployment and runtime management for blockchain platforms. Cello lets administrators easily deploy and manage multiple blockchains. Application developers need not worry about setting up or maintaining them. An IBM team contributed Cello to the community in January 2017. The repository at `hyperledger/cello` now redirects to `hyperledger-cello/cello`.
* [Indy](https://github.com/hyperledger-indy/indy): Provides digital identity management based on distributed ledger technology. The Sovrin Foundation launched the project and formally contributed it to the community in late March 2017.
* [Composer](https://github.com/hyperledger/composer): [Archived] Provided high-level language support for chaincode development, automatic chaincode generation, and related features. An IBM team launched and maintained the project and contributed it to the community in late March 2017. Maintenance has ended.
* [Burrow](https://github.com/hyperledger-archives/burrow) [Archived]: A permissioned blockchain platform that supported the Ethereum Virtual Machine and efficient transaction processing. Monax launched and supported the project and contributed it to the community in April 2017. The project is now archived, and its code has moved to an archive repository.
* [Quilt](https://github.com/hyperledger-archives/quilt) [Archived]: A Java implementation of Interledger, a cross-ledger protocol supported by the W3C. Quilt formally joined the community in October 2017. The project is now archived, and its repository has moved to hyperledger-archives.
* [Caliper](https://github.com/hyperledger-caliper/caliper): Provides tools for testing blockchain platform performance. Huawei launched and supported the project and formally contributed it to the community in March 2018.
* [Ursa](https://github.com/hyperledger-archives/ursa): [Archived] Provided a set of cryptographic components. Initial contributors included developers from Fujitsu, Sovrin, Intel, DFINITY, State Street, IBM, Bitwise IO, and other organizations. The community formally accepted the project in November 2018. Maintenance ended in April 2023.
* [Grid](https://github.com/hyperledger-archives/grid) [Archived]: Provided a framework for rapidly building supply chain applications. Cargill, Intel, and Bitwise IO launched and supported the project and formally contributed it to the community in December 2018. The project is now archived.
* [Transact](https://github.com/hyperledger-archives/transact) [Archived]: Provided a transaction execution engine and framework. Bitwise IO, Cargill, Intel, IBM, HACERA, and others launched and supported the project and formally contributed it to the community in May 2019. The project is now archived.
* [Aries](https://www.lfdecentralizedtrust.org/projects/aries) [Archived]: Provided clients with a shared cryptographic wallet, a reusable agent framework, and messaging support for off-chain interactions. Sovrin, C3I, Evernym, and others launched and supported the project and formally contributed it to the community in May 2019. The official project page now lists Aries as archived. Its core components have moved to ACA-Py, the OpenWallet Foundation, DIF Aries RFCs, LFDT Labs, and other locations.
* [Besu](https://github.com/besu-eth/besu): An enterprise Ethereum client. Consensys, Hacera, JPM, Red Hat, and others launched and supported the project and formally contributed it to the community in August 2019.
* [Avalon](https://github.com/hyperledger-archives/avalon) [Archived]: Supported off-chain computing to improve security and scalability. Intel, IEX, IBM, Consensys, and others launched and supported the project and formally contributed it to the community in September 2019. The project is now archived.

![Historical classification of Hyperledger projects](_images/top_projects.svg)

*From left to right, the columns group projects into frameworks, tools, and libraries. The diagram includes projects that have since been archived.*

The current LFDT governance documents define four formal project lifecycle states: Incubation, Graduated, Dormant, and Archived. The Proposal process precedes entry into the lifecycle. Accepted projects start in Incubation. The terms “Active,” “Exit,” and “End of Life” found in earlier materials are no longer used in the current classification.

The sponsors of any project seeking to join the LFDT/Hyperledger community must publicly describe its purpose, scope, participants, maintainers, development plans, and other relevant details. They must submit this information to the LFDT Technical Advisory Council (TAC) for review. Approved projects enter Incubation and may apply for graduation once they meet the incubation exit criteria. During annual reviews and quarterly updates as needed, the TAC assesses whether to retain, advance, or lower a project’s lifecycle status. To resume development, a dormant or archived project must submit a new proposal and reenter the lifecycle in Incubation.

### Fabric Project

![Hyperledger Fabric project](_images/fabric.png)

[Fabric](https://github.com/hyperledger/fabric) was one of the first top-level projects to join Hyperledger. IBM, DAH, and other companies jointly contributed it to the community in late 2015.

Fabric was an early open-source platform for consortium blockchains. Its modular design lets participating organizations control access to a shared ledger.

Fabric is implemented in Go. It has more than 200 contributors, over 15,000 commits, and more than 150,000 lines of core code.

Fabric is a graduated LFDT/Hyperledger project. The official documentation identifies Fabric 2.5.x as the current long-term support release series. Fabric 3.x is the main series for new features. Version 3.0 introduced a Byzantine fault-tolerant (BFT) ordering service and removed mechanisms deprecated in 2.x, including the system channel. Both series continue to receive maintenance releases. Consult the official release notes and upgrade documentation when choosing a version for a production network. Fabric also includes subprojects such as Fabric CA, Fabric Gateway, and client libraries for multiple languages.

The project mailing list is fabric@lists.hyperledger.org.

### Sawtooth Project

![Hyperledger Sawtooth project](_images/sawtooth.png)

Intel and other companies submitted [Sawtooth](https://github.com/hyperledger-archives/sawtooth-core) to the community in April 2016. It includes dozens of subprojects, among them sawtooth-core, sawtooth-supply-chain, sawtooth-marketplace, sawtooth-seth, sawtooth-next-directory, and sawtooth-explorer.

Sawtooth was also designed as a distributed ledger platform. It was implemented in Python. The project is now archived, and active maintenance within the Hyperledger community has ended. The core project had more than 70 contributors and over 8,000 commits.

Sawtooth used features specific to Intel processors to implement Proof of Elapsed Time (PoET), a low-power consensus mechanism. It also supported transaction families to help users develop applications quickly.

The project mailing list is sawtooth@lists.hyperledger.org.

### Iroha Project

![Hyperledger Iroha project](_images/iroha.png)

Soramitsu and other companies submitted [Iroha](https://github.com/hyperledger-iroha/iroha) to the community in October 2016. Its subprojects include iroha, iroha-android, iroha-ios, iroha-python, and iroha-javascript.

Iroha is a framework for distributed ledger platforms, implemented in C++. The LFDT project directory lists Iroha as a graduated project. It has more than 50 contributors and over 7,000 commits.

Iroha’s design resembles Fabric’s. It also provides a C++ blockchain development environment and addresses some of the needs of mobile and web applications.

The project mailing list is iroha@lists.hyperledger.org.

### Explorer Project

![Hyperledger Explorer project](_images/explorer.png)

Intel, DTCC, IBM, and other companies submitted Explorer to the community in August 2016. The original repository now redirects to the read-only [Blockchain Explorer archive](https://github.com/hyperledger-labs/blockchain-explorer).

Explorer was a blockchain explorer built with Node.js. Its web interface let users quickly check the underlying blockchain platform’s operating status, including block counts, transaction activity, and network conditions.

The project mailing list is explorer@lists.hyperledger.org.

### Cello Project

![Hyperledger Cello project](_images/cello.png)

The engineering team I led contributed [Cello](https://github.com/hyperledger-cello/cello) to the community in January 2017. The former analytics repository now redirects to [cello-analytics](https://github.com/hyperledger-cello/cello-analytics), which is archived and available for reference only.

Cello is designed as an operating system for blockchain networks. It automates network deployment and manages networks at runtime. Cello lets blockchain application developers focus on their applications without having to manage and maintain the underlying platform. Several companies have used Cello’s code to build Blockchain-as-a-Service platforms.

Cello is written primarily in Python and JavaScript. It supports several types of underlying infrastructure, including bare metal, virtual machines, and container clouds using Swarm or Kubernetes. It currently has more than 40 contributors and over 1,000 commits.

The project mailing list is cello@lists.hyperledger.org.

### Indy Project

![Hyperledger Indy project](_images/indy.png)

The Sovrin Foundation leads the development of Indy, a project to build a digital identity management platform based on blockchain and distributed ledger technology. The platform supports decentralized operations across blockchains and applications, enabling global identity management. Indy formally joined Hyperledger in late March 2017. It currently includes indy-node, indy-sdk, indy-plenum, indy-hipe, indy-crypto, indy-agent, and other projects.

Indy is written primarily in Python and includes server nodes, clients, and general-purpose libraries. The LFDT project directory lists Indy as a graduated project. It has more than 60 contributors and over 5,000 commits.

The project mailing list is indy@lists.hyperledger.org.

### Composer Project

![Hyperledger Composer project](_images/composer.png)

An IBM team contributed Composer to the community in late March 2017. The project aimed to provide a development framework for Hyperledger Fabric. With Composer, developers could define application logic in JavaScript, add models for resources, participants, and transactions, and specify access rules to generate chaincode compatible with Hyperledger Fabric.

Composer was built primarily with Node.js. It had more than 80 contributors and over 5,000 commits. The project is no longer maintained.

The project mailing list is composer@lists.hyperledger.org.

### Burrow Project [Archived]

![Hyperledger Burrow project](_images/burrow.png)

Monax, Intel, and other companies submitted Burrow to the community in April 2017. The project is now archived, and its original address redirects to the [Burrow archive](https://github.com/hyperledger-archives/burrow).

Burrow began as eris-db, an implementation of the Ethereum Virtual Machine in Go. It has more than 20 contributors and over 2,000 commits.

Burrow provided a blockchain platform for smart contracts that supported the Ethereum Virtual Machine. It also supported proof-of-stake consensus (Tendermint) and permission management and could process blockchain transactions quickly.

The project mailing list is burrow@lists.hyperledger.org.

### Quilt Project

![Hyperledger Quilt project](_images/quilt.png)

NTT, Ripple, and other companies submitted [Quilt](https://github.com/hyperledger-archives/quilt) to the community in October 2017.

Quilt began as a Java implementation of Interledger, a protocol supported by the W3C. Its primary goal was to enable funds transfer services to operate across multiple blockchain platforms. The project is now archived. Its repository moved to hyperledger-archives, and updates ceased after 2022. Quilt had more than 10 contributors and over 100 commits.

The project mailing list is quilt@lists.hyperledger.org.

### Caliper Project

![Hyperledger Caliper project](_images/caliper.png)

Huawei submitted [Caliper](https://github.com/hyperledger-caliper/caliper) to the community in March 2018.

Caliper aims to provide a unified toolkit for measuring blockchain performance, including throughput, latency, and resource utilization. Built primarily with Node.js, it supports performance testing for Fabric, Sawtooth, Burrow, and other projects. It currently has more than 20 contributors and over 400 commits.

The project mailing list is caliper@lists.hyperledger.org.

### Ursa Project

![Hyperledger Ursa project](_images/ursa.png)

[Ursa](https://github.com/hyperledger-archives/ursa) began as a cryptographic library project. Developers from Fujitsu, Sovrin, Intel, DFINITY, State Street, IBM, Bitwise IO, and other organizations formally contributed it to the community in November 2018.

Ursa provided secure, easy-to-use cryptographic libraries for building blockchain platforms. They supported encryption, decryption, zero-knowledge proofs, and other operations. Written primarily in Rust, Ursa had two components: Base Crypto, a library of cryptographic primitives, and Z-Mix, a zero-knowledge proof library. The project had more than 10 contributors and over 400 commits. Maintenance ended in April 2023.

The project mailing list is ursa@lists.hyperledger.org.

### Grid Project

![Hyperledger Grid project](_images/grid.png)

Cargill, Intel, and Bitwise IO submitted [Grid](https://github.com/hyperledger-archives/grid) to the community in December 2018.

Grid provided a framework and reference implementations for developing blockchain-based supply chain applications, including smart contracts, data models, domain models, and sample applications.
It was written primarily in Rust and used Sabre, a WebAssembly (WASM) smart contract engine, to run smart contracts. The project is now archived, and its repository has moved to hyperledger-archives. Grid had more than 40 contributors and over 5,000 commits.

The project mailing list is grid@lists.hyperledger.org.

### Transact Project

![Hyperledger Transact project](_images/transact.png)

Bitwise IO, Cargill, Intel, IBM, HACERA, and other companies submitted [Transact](https://github.com/hyperledger-archives/transact) to the community in May 2019.

Transact provided a platform and code libraries for executing blockchain transactions. Other frameworks could use Transact to manage transaction execution and state. The project aimed to build a general-purpose smart contract engine that could run contracts targeting the EVM, WebAssembly, and other environments. Its subprojects currently include transact, transact-rfcs, and transact-contrib.

The project mailing list is transact@lists.hyperledger.org.

### Aries Project

![Hyperledger Aries project](_images/aries.png)

Sovrin, C3I, Evernym, and other companies submitted [Aries](https://www.lfdecentralizedtrust.org/projects/aries) to the community in May 2019.

Aries is now archived. According to the official project page, the core components of the original Aries ecosystem have moved to ACA-Py, Bifold Wallet, Credo-TS, VCX, DIF Aries RFCs, Aries Agent Test Harness, and several LFDT Labs repositories. Users should follow development directly at these new locations.

The project mailing list is aries@lists.hyperledger.org.

### Besu Project

![Hyperledger Besu project](_images/besu.png)

* Consensys, Hacera, JPM, Red Hat, and other companies formally contributed [Besu](https://github.com/besu-eth/besu) to the community in August 2019.

Besu implements the Ethereum protocol in Java.

The project mailing list is besu@lists.hyperledger.org.

### Avalon Project

![Hyperledger Avalon project](_images/avalon.png)

* Intel, IEX, IBM, Consensys, and other companies formally contributed [Avalon](https://github.com/hyperledger-archives/avalon) to the community in September 2019. Its primary purpose was to support secure off-chain computing, with an emphasis on security and scalability.

The project mailing list is avalon@lists.hyperledger.org.
