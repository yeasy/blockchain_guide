## Introduction to Ethereum

![The Ethereum project](_images/ethereum_logo.png)

Ethereum was conceived as a shared platform for running smart contracts. Its designers wanted applications to execute as written, with minimal risk of downtime, censorship, fraud, or outside interference.

Ethereum builds on several of Bitcoin’s design principles. Independent nodes run compatible clients, with implementations in languages including Go, C++, and Python.

Developers use Solidity and related tools to build decentralized applications (DApps). The contracts behind these applications run in the Ethereum Virtual Machine (EVM). Users pay for the work each transaction requires in ether.

For an overview of the project, see the [official Ethereum website](https://ethereum.org). The source code is hosted under the [Ethereum organization on GitHub](https://github.com/ethereum).

### A Brief History of Ethereum

Ethereum is considerably younger than the Bitcoin network, which launched in 2009.

In late 2013, several Bitcoin developers began exploring whether Bitcoin's core technologies, particularly the blockchain, could support a broader range of applications. Vitalik Buterin, one of Ethereum's original creators, proposed supporting arbitrary programs in a Turing-complete environment, going beyond Bitcoin's limited scripting capabilities. The idea gained little support in the Bitcoin community and was later published as the Ethereum white paper.

In February 2014, more developers, including Gavin Wood and Jeffrey Wilcke, joined Ethereum. The team planned a community crowdfunding campaign to build a trusted platform for running smart contracts.

The ether presale began in July 2014 and raised more than $18 million worth of bitcoin over 42 days. The Ethereum Foundation was subsequently established in Switzerland to manage and administer the funds. A research and development team formed to develop the platform as an open-source community project.

In late July 2015, the official release of Frontier, Ethereum's first phase, marked the launch of the Ethereum blockchain network. Frontier used a proof-of-work (PoW) consensus mechanism similar to Bitcoin's. Participating nodes maintained the network through mining, and users could upload smart contracts. Frontier implemented the planned basic features, and live operation revealed several security vulnerabilities. Most users at this stage were developers.

In March 2016, Ethereum entered its second phase, Homestead, at block 1150000. The upgrade focused on improving security. Clients with graphical interfaces also became available, making Ethereum easier to use and attracting more users.

In June 2016, an attacker exploited a vulnerability in The DAO, which had raised funds on Ethereum, freezing approximately $50 million worth of ether. The community ultimately resolved the issue through a hard fork.

In March 2017, Ethereum established the Enterprise Ethereum Alliance (EEA). Its membership came primarily from JPMorgan, Microsoft, Intel, and several startups.

In November 2017, another multisignature wallet vulnerability came to light, freezing $280 million worth of ether.

On December 1, 2020, Ethereum launched the Beacon Chain, laying the groundwork for the transition to proof-of-stake (PoS) consensus. Users could begin staking ether to become validators.

In August 2021, the London upgrade introduced EIP-1559, changing Ethereum's fee mechanism. The network began burning a portion of transaction fees, giving ether a deflationary component.

On September 15, 2022, Ethereum completed the Merge, officially switching from proof-of-work (PoW) to proof-of-stake (PoS) consensus. The upgrade cut Ethereum's energy consumption by more than 99% and is widely regarded as one of the most important technical milestones in blockchain history.

On April 12, 2023, the Shanghai upgrade (Shanghai/Shapella) enabled stakers to withdraw their staked ether. This resolved the lack of liquidity for staked assets that had persisted since the Beacon Chain launched and further improved the PoS mechanism.

On March 13, 2024, the Dencun upgrade introduced Proto-Danksharding (EIP-4844). Its data blobs significantly reduced transaction costs on Layer 2 networks, helping Ethereum scale.

In May 2024, the U.S. SEC approved spot ether ETFs, making ether the second cryptocurrency after bitcoin to gain approval for this type of financial product.

On May 7, 2025, the Pectra upgrade introduced EIP-7702 (account abstraction), raised the target blob count, and adjusted the maximum effective validator balance, among other key changes. On December 3, 2025, the Fusaka upgrade activated PeerDAS (data availability sampling), further reducing Layer 2 data costs.

Ethereum hosts thousands of applications, including decentralized finance (DeFi) protocols that manage substantial assets. Its history includes both planned upgrades and responses to incidents such as the DAO hard fork.

### Key Features

Like Bitcoin, Ethereum runs on an open peer-to-peer (P2P) network. Anyone can run a node, maintain a copy of the ledger, and verify contract execution.

Compared with Bitcoin, Ethereum has several distinctive technical features:

* It supports Turing-complete smart contracts through the Solidity programming language and the EVM, both designed for Ethereum.
* It uses accounts and a world state in place of UTXOs, making it easier to support complex logic.
* It uses gas to limit the number of instructions code can execute, preventing attacks that rely on endless loops.
* It uses proof-of-stake (PoS) consensus. Validators participate in consensus by staking ether. Energy consumption is more than 99% lower than under the original PoW mechanism.
* Blocks are produced about every 12 seconds, allowing much faster transaction confirmations than Bitcoin's 10-minute block interval.

Ethereum also addresses network scalability through Layer 2 solutions such as optimistic rollups and ZK rollups. The 2024 Dencun upgrade introduced Proto-Danksharding, substantially reducing data storage costs for Layer 2 networks. Major Layer 2 projects include Arbitrum, Base, Optimism, zkSync, and Starknet.

These features support applications ranging from DeFi protocols to non-fungible tokens (NFTs).
