## Key Issues and Challenges

Blockchain technology draws on many fields, including distributed systems, cryptography, psychology, economics, game theory, control theory, and network protocols. This breadth creates many engineering challenges. The following technical issues are among those receiving the most attention in the industry today.

### Privacy

A distributed system without an independent oversight mechanism cannot guarantee that every participant will strictly follow the protocol. Some may even deliberately try to obtain other participants' data. Balancing information sharing against privacy is a substantial challenge.

Compliance makes the task harder. The European Union's General Data Protection Regulation (GDPR) gives individuals the right to have their data erased, but data on a blockchain is hard to delete. [Guidelines on blockchain](https://www.edpb.europa.eu/system/files/2026-07/edpb_guidelines_202502_blockchain_v2_en.pdf) adopted by the European Data Protection Board in July 2026 therefore advise against recording personal data on a blockchain, whether in clear text, encrypted, or hashed. Such data should be stored off-chain.

Privacy requirements are particularly stringent in healthcare, where data provenance, ownership, and permitted uses must be controlled. Traditional encryption alone struggles to meet these requirements. It needs to be combined with techniques such as zero-knowledge proofs, homomorphic encryption, and private information retrieval, which still face many practical problems.

### Distributed Consensus

Consensus is a classic problem in distributed systems. Researchers in academia and industry have produced a substantial body of work, including Paxos and the family of Byzantine consensus algorithms.

The central problem is to ensure that a change produces a consistent result across a distributed network, that all participating parties recognize the result, and that it cannot be overturned.

Open, anonymous networks and permissioned networks have substantially different requirements. These differences have led to two broad approaches, probabilistic and deterministic algorithms.

Bitcoin operates in an open, anonymous environment. It uses Proof of Work (PoW) to limit what malicious participants with a minority of the computing power can do, and the network eventually converges on the chain with the most cumulative work. The design relies on economic incentives. Participants who try to disrupt the system incur computing, electricity, and opportunity costs, giving those who control most of the computing power a reason to cooperate. Confirming a transaction means waiting for several more blocks, and the guarantee is only probabilistic. The main drawbacks of these algorithms are low efficiency and high energy use. Proof of Stake (PoS) and Delegated Proof of Stake (DPoS) replace computing power with staked assets and use far less energy. Ethereum's switch to PoS in 2022 [cut its energy consumption by about 99.95%](https://ethereum.org/roadmap/merge/).

Platforms for permissioned environments, such as Hyperledger, support deterministic consensus mechanisms. These include improved Byzantine fault-tolerant algorithms that can confirm transactions quickly. Existing algorithms, however, often perform poorly at scale and in dynamic environments.

Metrics for evaluating consensus algorithms include supported network size, the fraction of resources that can be faulty, time to converge on a decision, recovery after errors, and adaptability to changing conditions. Security thresholds for algorithms such as PoW are analyzed in terms of shares of resources such as computing power or stake, not node counts. Deterministic algorithms such as PBFT require that fewer than 1/3 of the nodes be malicious.

### Transaction Performance

Blockchains are generally ill suited to high-frequency trading. Pressing demand from financial systems, however, has prompted the industry to look for ways to raise throughput and reduce confirmation latency.

Bitcoin's Layer 1 can process only about 7 transactions per second on average. For high-value transactions, users commonly wait about an hour for multiple block confirmations. Block gas limits, block times, and decentralization requirements constrain the throughput of Ethereum's Layer 1, which also struggles to support high-frequency trading directly. In late 2017, the game CryptoKitties caused severe congestion on the Ethereum network.

There are two broad ways to improve performance. One is to increase the processing capacity of individual nodes, for example with more powerful hardware, optimized processing strategies, and parallel algorithms. The other is to offload transaction processing and record only final results or essential data on-chain. Bitcoin's [Lightning Network](https://lightning.network/lightning-network-paper.pdf) and Ethereum rollups such as Arbitrum, Optimism, and Starknet follow this approach. These Layer 2 solutions are already in production, but their security assumptions, data availability, exit mechanisms, and actual throughput vary widely.

On a consortium blockchain, shared trust assumptions and business interests allow participants to adopt more aggressive designs for better performance. In a [2018 paper](https://arxiv.org/abs/1801.10228), Hyperledger Fabric achieved more than 3,500 transactions per second in some configurations, with latency below one second. [FastFabric](https://arxiv.org/abs/1901.00910), a research prototype with a modified architecture, raised throughput to 20,000 transactions per second.

Overall, open-source blockchain systems can already meet the performance requirements of some applications in payments, asset registration, supply chain collaboration, and audit trails. For high-frequency trading, real-time retail payments, or large-scale order matching, architects still need to weigh the trade-offs among Layer 2 solutions, consortium blockchains, off-chain systems, and traditional databases.

*Note: Payment networks, exchanges, and blockchain systems measure throughput differently. Theoretical peak throughput, batch processing capacity, and actual user transaction throughput are also distinct metrics. When choosing a technology, compare end-to-end confirmation latency, availability, settlement finality, compliance, and disaster recovery capabilities as well.*

### Scalability

Conventional distributed systems can scale out by adding nodes to increase overall processing capacity. Most blockchain systems are different. Their performance depends heavily on the processing capacity of individual nodes.

In the Bitcoin and Ethereum networks, for example, every full node verifies all transactions and maintains the complete ledger state. Ethereum nodes also execute every smart contract. The capacity of an individual node thus limits the network as a whole. In consensus protocols that require several rounds of voting among nodes, adding nodes also increases communication overhead and latency. The problem is especially pronounced on public networks with many low-performance nodes.

The fundamental solution is to relax the requirement that every node perform all processing and let the nodes complete it collectively. Projects such as Hyperledger already use this approach. Another measure is to minimize processing at the core layer and distribute transactions across multiple layers. Consortium blockchains can also use high-performance machines as core nodes and less powerful machines as proxy access nodes.

Different ledgers also need to interoperate, a capability known as cross-chain interoperability. Common mechanisms are notaries, sidechains or relays, and hash locking. Notary mechanisms rely on third parties, introducing a point of centralization. Sidechains and relays are mainly used for asset transfers and require coordination among contracts on different chains. Hash locking is used in the Lightning Network and in cross-chain atomic swaps. It supports only exchanges and requires both ledgers to support compatible locking conditions. The W3C's [Interledger Payments Community Group](https://www.w3.org/community/interledger/), closed in June 2026, and Hyperledger's Quilt project, now archived, both studied payments across ledgers, but general-purpose interoperability remains some way off. For a comparison of cross-chain approaches, see [Cross-Chain Protocols and Interoperability](../15_frontiers/interoperability.md).

### Security

Financial services are currently the most popular application of blockchain technology. Security is therefore both the most sensitive issue and the greatest challenge. Blockchain designs rely heavily on mature cryptographic algorithms and network communication protocols, but **no system is completely secure**. The more complex a system becomes, the larger its attack surface. People design and operate systems, so vulnerabilities are inevitable.

As distributed systems, blockchains must first address conventional concerns in network security (authentication, filtering, attacks, and defenses), information security (cryptographic configuration and key management), and security management (auditing, risk analysis, and controls). They also face challenges that become more prominent in new settings.

The first is the scope of regulation and liability. How blockchain systems should be regulated, and whether attacking one is a crime, varies by jurisdiction. In the United States, for example, existing criminal and civil enforcement measures already apply to digital asset cases involving hacking, fraud, extortion, money laundering, or sanctions evasion. Questions about public blockchain protocols themselves, decentralized governance, cross-border asset recovery, and liability for smart contracts are still evolving.

The second is managing vulnerabilities in code. Even OpenSSL, which has been in use for years and makes all its source code public, suffered from the [Heartbleed vulnerability](https://heartbleed.com/). In financial systems, even a minor vulnerability on the client or platform side can cause losses that are difficult to estimate.

The third is transaction privacy. Transaction records on a public blockchain are visible to everyone and are kept for a long time. Addresses are pseudonyms, but they can still be traced to users. In a [2013 study](https://cseweb.ucsd.edu/~smeiklejohn/files/imc13.pdf), researchers tagged only 1,070 Bitcoin addresses by hand. By clustering addresses, they could then name the owners of 2,197 clusters covering more than 1.8 million addresses. Encrypted data on a blockchain may also be exposed if its algorithm is later broken.

The fourth is governance. Public blockchains generally lack mechanisms for rapid adjustment, making it difficult to correct problems promptly once a system is running. Even when someone submits a patch, a coalition of interested parties can block its adoption. The Bitcoin community has seen several such disputes.

The last is smart contracts and key management. Smart contracts may contain vulnerabilities, and their execution environments are also targets for attack. Contracts should therefore undergo formal verification and security testing before deployment. Private keys and signing procedures are another major source of risk. According to Chainalysis, [private key compromises accounted for the largest share of cryptocurrency stolen in 2024, at 43.8%](https://www.chainalysis.com/blog/crypto-hacking-stolen-funds-2025/).

Several incidents illustrate these risks.

* In February 2014, the Mt. Gox exchange filed for bankruptcy protection. It said about 850,000 bitcoins were missing, most likely stolen. The following month it announced that it had [found about 200,000 of them](https://www.cbc.ca/news/science/bitcoin-exchange-mt-gox-finds-200k-of-its-missing-bitcoins-1.2581232).
* On June 17, 2016, [an attacker exploited a vulnerability in The DAO](https://blog.ethereum.org/2016/06/17/critical-update-re-dao-vulnerability) and drained ether worth about $50 million. See the [analysis of failed projects](../03_scenario/failure.md).
* In March 2018, attackers created API keys on Binance accounts they had obtained by [phishing](https://www.itnews.com.au/news/major-cryptocurrency-exchange-hit-by-phishers-486663). They sold the other tokens in those accounts for bitcoin, used it to push up the price of VIA, and tried to cash out. Binance's risk controls blocked the withdrawals, and the attackers got nothing out.
* In February 2025, about $1.5 billion in cryptocurrency was stolen from the Bybit exchange. The FBI [attributed the theft to North Korea](https://www.ic3.gov/PSA/2025/PSA250226).

*Note: In* The Art of Deception: Controlling the Human Element of Security, *the well-known hacker Kevin D. Mitnick recounts numerous real-world examples of social engineering.*

### Databases and Storage Systems

Blockchain networks need to store large volumes of information in files and databases. Their workloads involve large numbers of reads, writes, hash computations, and validation operations, and differ substantially from those of traditional databases.

Key-value databases such as LevelDB and RocksDB offer very high performance for random writes and sequential reads and writes, but relatively poor performance for random reads. They are widely used to store blockchain data. Designing databases for blockchains remains a technical challenge, particularly when it comes to supporting operations with richer semantics.

Traditional databases have also adopted blockchain features, giving rise to “ledger databases.” Oracle Database's [blockchain tables](https://docs.oracle.com/en/database/oracle/oracle-database/19/admin/managing-tables.html), for example, accept only inserts and chain rows together with hashes, which makes tampering detectable and supports auditing. Amazon offered a similar product, Quantum Ledger Database (QLDB), but AWS ended support on July 31, 2025.

At high throughput, local ledgers also accumulate large volumes of data quickly. How to retain, index, and purge this data, recover from failures, and supply data to newly joined nodes are all open questions worth exploring.

### Interoperability, Operations, and Governance

Most enterprises already use a range of information systems, both internally and across organizational boundaries. These include core databases, enterprise information management systems, and communication systems. When evaluating a new product, enterprises often focus on how smoothly it integrates with existing business processes and information systems.

How should the two systems coexist and divide responsibilities? How should they pass business transactions between them? How should failures be diagnosed and isolated? How should existing data be migrated and protected against disasters? Failure to address these practical questions will hinder blockchain adoption.

Although most blockchain systems support decentralization at the platform level, their operations and governance are often less decentralized. At several points in Bitcoin's history, for example, a few mining pools have controlled most of the network's computing power. The direction of software development has also rested with a small number of developers.

How to reach consensus fairly and govern efficiently remains an open question. Public ledgers try to sustain operations by tying their tokens to economic incentives. Consortium ledgers use business partnerships, voting, and other means to select governing bodies that maintain and administer the network. A supply chain, for example, can easily involve hundreds of companies and dozens of stages upstream and downstream, all subject to frequent change. Distributed ledger platforms therefore need robust mechanisms for governance voting and permission management.
