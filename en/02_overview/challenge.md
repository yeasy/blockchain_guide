## Key Issues and Challenges

Blockchain technology draws on many fields, including distributed systems, cryptography, psychology, economics, game theory, control theory, and network protocols. This breadth presents numerous engineering challenges.

The following technical issues are among those receiving the most attention in the industry today.

### Privacy

Privacy has long been a critical issue in distributed systems. Without an independent oversight mechanism, there is no guarantee that all network participants will strictly follow the protocol. Some may even deliberately try to obtain other participants' data. Such behavior is difficult to police.

Striking the right balance between sharing information for collaboration and protecting privacy is a substantial challenge. Security vulnerabilities continue to surface in public ledger systems, often putting tens of millions of dollars at risk. Since the European Union's General Data Protection Regulation (GDPR) took effect, privacy compliance requirements have grown stricter. Traditional information security and formal verification techniques have proved difficult to apply in practice to these new requirements. These problems need urgent attention.

Privacy requirements are particularly stringent in healthcare, where data provenance, ownership, and permitted uses must be strictly controlled. Traditional encryption alone struggles to meet these requirements. It needs to be combined with newer cryptographic techniques such as zero-knowledge proofs, homomorphic encryption, and private queries. These technologies still face many practical challenges.

### Distributed Consensus

Consensus is a classic problem in distributed systems. Researchers in academia and industry have produced a substantial body of work, including Paxos and the family of Byzantine consensus algorithms.

The central problem is to ensure that a change produces a consistent result across a distributed network, that all participating parties recognize the result, and that it cannot be overturned.

Open, anonymous networks and permissioned networks have substantially different requirements. These differences have led to two broad approaches, probabilistic and deterministic algorithms.

The Bitcoin blockchain was originally designed to provide worst-case guarantees in an open, anonymous environment. It introduced Proof of Work to limit what malicious participants with a minority of the computing power could do. Under its probabilistic model, the functioning network eventually converges on the chain with the most cumulative work. The algorithm centers on economic incentives. Participants who try to disrupt the system incur computing, electricity, and opportunity costs, giving those who control most of the computing power an incentive to cooperate. Confirmation also requires the production of multiple blocks and provides a probabilistic guarantee. The main drawbacks of these algorithms are low efficiency and wasted energy. Related approaches include PoS and DPoS, which use stake as collateral.

Later, more blockchain platforms, such as Hyperledger, began supporting a wider range of deterministic consensus mechanisms in permissioned environments. These include improved Byzantine algorithms that can provide fast confirmation. Existing algorithms, however, often perform poorly at scale and in dynamic environments.

Consensus will remain an active and academically significant research area for a long time. Key metrics will include supported network size, the fraction of resources that can be faulty, time to converge on a decision, recovery after errors, and adaptability to changing conditions. Security thresholds for probabilistic algorithms such as PoW are generally analyzed in terms of shares of resources such as computing power or stake. Node counts alone are insufficient. In theory, deterministic algorithms such as PBFT can tolerate up to 1/3 of nodes failing to cooperate.

### Transaction Performance

Blockchains are generally ill suited to high-frequency trading. Pressing demand from financial systems, however, has prompted the industry to explore ways to improve two aspects of transaction performance, throughput and confirmation latency.

The public Bitcoin blockchain currently supports an average throughput of only about 7 transactions per second. For high-value transactions, users commonly wait about an hour for multiple block confirmations. Ethereum switched to PoS with the Merge in 2022, but block gas limits, block times, and decentralization requirements still constrain its Layer 1 throughput. These limits make it difficult to support applications such as high-frequency trading directly. In late 2017, the game CryptoKitties caused severe congestion on the Ethereum network.

*Note: These limits apply primarily to on-chain transactions at Layer 1. As of April 2026, Layer 2 solutions such as Bitcoin's Lightning Network, Ethereum rollups (Arbitrum, Optimism, and others), and StarkNet are in production. They primarily use off-chain execution, batch submission, or state channels to lower costs and increase capacity. Security assumptions, data availability, exit mechanisms, and actual throughput vary widely across solutions. Blanket claims that they can all handle thousands or tens of thousands of transactions per second (tps) are unwarranted.*

One way to improve processing performance is to increase the capacity of individual nodes, for example by using more powerful hardware, and to develop optimized processing strategies and parallel algorithms. Another is to offload transaction processing and use the blockchain only to record final transaction details. The [Lightning Network](https://lightning.network/lightning-network-paper.pdf), proposed by the Bitcoin community, follows this approach. Side chains and shadow chains also offer useful ideas at this stage. Actual performance gains depend on application patterns, asset bridging, data availability, and the method of final settlement.

On a consortium blockchain, shared trust assumptions and business interests allow participants to adopt more aggressive designs for better performance. Hyperledger Fabric, for example, can process thousands of transactions per second on standard virtual machines. Further optimization or hardware acceleration can raise throughput to tens of thousands of transactions per second.

Overall, open-source blockchain systems can already meet the performance requirements of some applications in payments, asset registration, supply chain collaboration, and audit trails. For high-frequency trading, real-time retail payments, or large-scale order matching, architects still need to weigh the trade-offs among Layer 2 solutions, consortium blockchains, off-chain systems, and traditional databases.

*Note: Traditional payment networks, securities exchanges, and online payment systems measure throughput differently. For blockchain Layer 2 solutions, theoretical peak throughput, batch processing capacity, and actual user transaction throughput are also distinct metrics. When choosing a technology, compare end-to-end confirmation latency, availability, settlement finality, compliance, and disaster recovery capabilities alongside tps.*

### Scalability

Conventional distributed systems can scale out by adding nodes to increase overall processing capacity.

Scaling a blockchain network is often more complicated. In fact, the performance of most blockchain systems depends heavily on the processing capacity of individual nodes. These systems require nodes that offer **high performance, security, stability, and hardware-assisted encryption and decryption**.

For example, on the Bitcoin and Ethereum blockchains, each core node that helps maintain the network must store a complete copy of the data and process smart contracts. The capacity of an individual node thus determines the storage and computing capacity of the network as a whole. Adding too many nodes can even reduce overall performance by increasing consensus latency. The problem is especially pronounced on public networks with many low-performance nodes.

The fundamental solution is to relax the requirement that every node perform all processing. The nodes must, of course, still be able to complete all processing collectively. Projects such as Hyperledger already use this approach. Another measure is to minimize processing at the core layer or even distribute transactions across multiple processing layers.

Consortium blockchains can also use high-performance machines as core nodes and less powerful machines as proxy access nodes.

Different ledgers will inevitably need to interoperate, a capability known as cross-chain interoperability. Current approaches based on notaries, sidechain or relay anchoring, and hash locking all have practical shortcomings. Notary mechanisms often rely on third-party notaries, introducing a point of centralization. Sidechain or relay anchoring is currently used for asset transfers and requires coordination among contracts on different chains. Hash locking was first proposed for the Lightning Network and has been used in the W3C's Interledger Protocol. It currently supports only payment exchanges and requires each ledger to understand the other's contracts.

Hyperledger's Quilt project and the W3C's Interledger Payments Working Group have studied this problem, but general-purpose cross-chain interoperability remains some way off. Scaling across chains requires a way to connect different frameworks, much as routers connect different subnets.

### Security

Financial services are currently the most popular application of blockchain technology. Security is therefore both the most sensitive issue and the greatest challenge.

Blockchain designs rely heavily on mature modern cryptographic algorithms and network communication protocols. Does that guarantee absolute security?

**No system is completely secure.**

The more complex a system becomes, the larger its attack surface and the greater its security risks. People design and operate systems, so vulnerabilities are inevitable.

As distributed systems, blockchains must first address conventional concerns in network security (authentication, filtering, attacks, and defenses), information security (cryptographic configuration and key management), and security management (auditing, risk analysis, and controls). They must also pay particular attention to security challenges that become more prominent in new settings.

The first issue is the scope of regulation and liability. How should blockchain systems be regulated? Is attacking a blockchain system a crime? The answers vary by jurisdiction. In the United States, for example, existing criminal and civil enforcement measures already apply to digital asset cases involving hacking, fraud, extortion, money laundering, or sanctions evasion. Questions about public blockchain protocols themselves, decentralized governance, cross-border asset recovery, and liability for smart contracts are still evolving and do not lend themselves to categorical answers.

The second issue is managing vulnerabilities in code. Even OpenSSL, which has been in use for years and makes all its source code public, suffered from the [Heartbleed vulnerability](https://heartbleed.com/). In financial systems, even a minor vulnerability on the client or platform side can cause losses that are difficult to estimate.

All transaction records on a public blockchain are also publicly visible. This means that even if transactions are anonymized and encrypted, their protections will eventually be broken. Security professionals generally hold that anything physically accessible cannot be completely secure. Published research has already shown that most transaction records on the Bitcoin blockchain can be traced to actual users.

Public blockchains generally lack effective mechanisms for governance and adaptation, making it difficult to correct problems promptly once a system is running. Even when someone submits a patch, a coalition of parties with vested interests can block its adoption. The Bitcoin community has seen several such disputes.

Finally, the wide variety of smart contract applications running on blockchains may harbor vulnerabilities. Effective security controls are essential. Formal verification and security testing before registration and execution can help prevent damage from malicious code. Smart contract execution environments are also targets for attack. In recent years, most blockchain security incidents have involved smart contract vulnerabilities.

In February 2014, the Mt. Gox exchange announced that 850,000 bitcoins in its custody had been stolen. The theft led directly to its bankruptcy.

On June 17, 2016, [an attacker exploited a vulnerability in the DAO](https://blog.ethereum.org/2016/06/17/critical-update-re-dao-vulnerability) and obtained $50 million worth of digital currency. The incident spurred the growth of the smart contract security auditing industry. The [analysis of failed projects](../03_scenario/failure.md) in Chapter 3 also shows why production applications built on blockchain technology today require careful design and validation. In some cases, formal verification and manual review may be necessary.

In March 2018, hackers attacked the Binance exchange, triggering large-scale sales of users' bitcoin holdings. Although the exchange subsequently recovered the assets, the incident had a major short-term impact on market prices.

*Note: In his book* The Art of Deception: Controlling the Human Element of Security, *the well-known hacker Kevin D. Mitnick recounts numerous real-world examples of social engineering.*

### Databases and Storage Systems

Blockchain networks need to store large volumes of information in files and databases.

Blockchain workloads involve large numbers of reads, writes, hash computations, and validation operations. These patterns differ substantially from those of traditional databases.

When developers observed the high volume of nontransactional queries in internet applications, they designed nonrelational (NoSQL) databases. Could we likewise design specialized databases for the distinctive workloads of blockchain applications?

Key-value databases such as LevelDB and RocksDB offer very high performance for random writes and sequential reads and writes, but relatively poor performance for random reads. They are widely used to store blockchain data. Designing databases for blockchains remains a technical challenge, particularly when it comes to supporting operations with richer semantics.

As predicted earlier, “ledger databases” that incorporate blockchain features have now appeared, including products from Oracle. They use signatures to provide nonrepudiation and support auditing by tracing the history of data changes. Amazon once offered Quantum Ledger Database (QLDB), but AWS announced that support would end on July 31, 2025. New projects should no longer consider it a viable long-term option.

At high throughput, local ledgers also accumulate large volumes of data quickly. How to retain, index, and purge this data, recover from failures, and supply data to newly joined nodes are all open questions worth exploring.

### Interoperability, Operations, and Governance

Most enterprises already use a range of IT products and tools, both internally and across organizational boundaries. These include core databases, enterprise information management systems, and communication systems. When evaluating a new product, enterprises often focus on how smoothly it integrates with existing business processes and information systems.

How should the two systems coexist and divide responsibilities? How should they pass business transactions between them? How should failures be diagnosed and isolated? How should existing data be migrated between systems and protected against disasters? These are pressing practical questions. Failure to address them will pose a substantial barrier to blockchain adoption.

Although most blockchain systems support decentralization at the platform level, their operations and governance are often less decentralized. At several points in Bitcoin's history, for example, a few mining pools have controlled most of the network's computing power. A small number of developers have also controlled the direction of software development. Mechanisms for operations and governance are often missing from current blockchain systems, yet they are critical in practice.

How to reach consensus fairly and govern efficiently remains an open question. Public ledgers try to sustain operations by tying tokens in a computer system to economic incentives. Consortium ledgers use business partnerships, voting, and other means to select governing bodies that maintain and administer the network. These mechanisms still need continual refinement in practice. A supply chain, for example, can easily involve hundreds of companies and dozens of stages upstream and downstream, all subject to frequent change. Distributed ledger platforms therefore need robust mechanisms for governance voting and permission management.
