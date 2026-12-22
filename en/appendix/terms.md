## Glossary

### General Terms

* Blockchain: A data structure that uses cryptography to make records trustworthy and hard to alter, and the distributed ledger technology built on it.
* Byzantine Failure: A failure in which nodes behave arbitrarily, for example by altering messages, violating the protocol, or sending conflicting information to different nodes. It goes beyond crashes and delayed or lost messages.
* CBDC: Central Bank Digital Currency. Fiat currency issued by a central bank in digital form.
* CDN: Content Delivery Network. A network of cache servers deployed in advance at multiple geographic locations. It automatically serves requests from nearby cache servers to speed up content delivery.
* Consensus: Agreement among multiple participants in a distributed system on a particular piece of information, most often the order in which events occurred.
* Decentralization: An arrangement that requires no independent third party to act as a central authority. Sometimes also called polycentricity.
* Distributed: Implemented across multiple nodes. Typically, multiple entities work together under some form of organization to present a unified service to users.
* Distributed Ledger: A decentralized or multicenter recordkeeping platform maintained jointly by multiple parties.
* DLT: Distributed Ledger Technology. The technologies used to implement distributed ledgers, including blockchain and permission management.
* DTCC: Depository Trust and Clearing Corporation. It provides clearing, settlement, custody, and other post-trade services for the U.S. securities market.
* Fintech: Financial Technology. Information technology used in finance.
* Genesis Block: The first block in a blockchain, used for initialization. It usually contains no user transactions but includes a coinbase or configuration transaction. For example, the coinbase transaction in Bitcoin’s genesis block contains a headline from The Times.
* Gossip: A protocol for synchronizing data among nodes in a P2P network, for example by forwarding data to randomly selected neighbors.
* LDAP: Lightweight Directory Access Protocol. A protocol for accessing directory services, which are often used to manage information about users and organizations in one place. Directory services are usually optimized for queries and suit data that is read far more often than it is written.
* Market Depth: A measure of how well a market can absorb large trades without large price movements.
* MTBF: Mean Time Between Failures. The expected time a system can operate without a failure.
* MTTR: Mean Time to Repair. The expected time it takes to restore normal system operation after a failure.
* MVCC: Multi-Version Concurrency Control. The database keeps multiple versions of its data so that reads and writes do not block each other. Fabric borrows the idea of checking versions. When it commits a transaction, it marks the transaction invalid if the versions in the read set do not match the current state.
* Non-validating Peer: A historical term from Fabric 0.6. A non-validating peer did not maintain the ledger. It acted solely as a transaction proxy, handling client requests, performing basic validity checks, and forwarding transactions to validating peers. The current architecture no longer uses this role.
* P2P: A peer-to-peer communications network in which all nodes have equal standing and no central control mechanism exists.
* SLA/SLI/SLO: Service Level Agreement, Service Level Indicator, and Service Level Objective. These are, respectively, the level of service promised to users, a metric used to measure it, and the target value for that metric.
* SWIFT: Society for Worldwide Interbank Financial Telecommunication. It operates a global financial messaging network serving banks and financial institutions.
* Turing-complete: Capable of simulating a Turing machine, the theoretical model of the modern general-purpose computer. All Turing-complete machines are equivalent in terms of computability.
* Validating Peer: A historical term from Fabric 0.6. A validating peer was a core node that maintained the ledger, participated in consensus, and validated and executed transactions. Roles such as endorser and committer have replaced it in the current architecture.

### Cryptography and Security

* ASN.1: Abstract Syntax Notation One. A set of standards for describing how to represent, encode, transmit, and decode data. It is widely used in computing, communications, and security.
* CA: Certification Authority. The central authority in a PKI, responsible for issuing and revoking certificates.
* CRL: Certificate Revocation List. A list of revoked certificates.
* CSR: Certificate Signing Request. A request sent to a CA to obtain a certificate. It contains the applicant’s name, public key, and optional attributes, and is signed with the corresponding private key.
* DER: Distinguished Encoding Rules. A set of binary encoding rules for ASN.1 that can be used to store certificates or keys.
* Hash: An algorithm that maps a binary value of arbitrary length to a shorter, fixed-length binary value.
* IES: Integrated Encryption Scheme. A hybrid encryption scheme that withstands chosen-plaintext and chosen-ciphertext attacks. Common variants are DLIES, based on discrete logarithms, and ECIES, based on elliptic curves.
* Nonce: A number used only once, either to prevent replay or to keep results from repeating. It can be a random number or a counter. In a Bitcoin block header, it is the field that miners vary. In an Ethereum account, it is a count of transactions.
* OCSP: Online Certificate Status Protocol. A protocol for checking a certificate’s status online, such as whether it has been revoked. Defined in RFC 6960.
* PEM: Privacy Enhanced Mail. A text encoding format for storing certificates and keys. It originated in the secure email standards of RFCs 1421–1424, and RFC 7468 describes the format in use today.
* PKCS: Public-Key Cryptography Standards. A series of specifications that RSA Laboratories began developing in 1991, numbered PKCS #1 through PKCS #15. Each has since evolved independently, and other organizations now maintain some of them. For example, OASIS maintains PKCS #11, the cryptographic token interface.
* PKI: Public Key Infrastructure. A system that uses digital certificates to manage public keys and the identities of their owners.
* SM: ShangMi. A family of commercial cryptography algorithms published by China’s State Cryptography Administration. The main ones are SM2 (elliptic curve public key cryptography), SM3 (a hash algorithm), SM4 (a symmetric block cipher), and SM9 (identity-based cryptography). The SM2 and SM9 digital signature algorithms are part of the international standard ISO/IEC 14888-3:2018.
* ZKP: Zero-Knowledge Proof. A way to prove a statement without revealing unrelated information.

### Bitcoin and Ethereum Terms

* Account Abstraction: Lets contract code define how a user account validates and executes transactions, enabling features such as social recovery and gas sponsorship. Related Ethereum standards include ERC-4337 and EIP-7702.
* Bitcoin: The first blockchain-based digital currency, proposed and implemented by Satoshi Nakamoto.
* BLS: Boneh-Lynn-Shacham signatures. A cryptographic scheme that supports signature aggregation and is widely used for validator signatures in PoS consensus.
* DAO: Decentralized Autonomous Organization. An organization whose members use smart contracts and tokens to make decisions and manage shared resources.
* DApp: Decentralized Application. An application whose core logic is implemented by smart contracts on a blockchain.
* DeFi: Decentralized Finance. Permissionless financial applications built with smart contracts.
* DePIN: Decentralized Physical Infrastructure Network. A network that uses token incentives to build and maintain physical infrastructure in the real world.
* EIP-4844 (Proto-Danksharding): An Ethereum proposal activated in the Dencun upgrade. It added a transaction type that carries blob data, substantially reducing the cost of publishing Layer 2 data.
* Flash Loan: An instant, uncollateralized DeFi loan that must be taken out and repaid within the same transaction.
* Front-running: Seeing a pending transaction and getting one’s own transaction executed first, typically by paying a higher fee, to profit from it.
* Layer 2: A scaling protocol built on top of Layer 1 (the main chain) to increase transaction speed and reduce costs. Rollups are one example.
* Lightning Network: A technology that increases Bitcoin transaction throughput through off-chain micropayment channels.
* MEV: Maximal Extractable Value. The additional profit that block builders, validators, or searchers can earn by inserting, excluding, or reordering transactions.
* Miner: A person or organization that participates in mining.
* Mining: Trying different nonces until the hash of the block header meets a specific condition, such as falling below a target value. The first miner to succeed can publish the new block and receive the block reward and transaction fees.
* Mining Machine: Computing equipment used for mining. It has evolved from CPUs through GPUs and FPGAs to dedicated chips (ASICs).
* Mining Pool: An arrangement in which miners combine their computing power and share the proceeds according to their contributions.
* NFT: Non-Fungible Token. A token that identifies and records a unique digital asset. Holding one on-chain does not by itself confer copyright in the work.
* PoS: Proof of Stake. Validators participate in block production, attestation, or voting according to their stake and the protocol’s rules. PoS dispenses with the computational mining required by PoW.
* PoW: Proof of Work. A mechanism that requires participants to complete a computation of a certain difficulty before they can propose a block, such as the SHA-256 hash puzzle used by Bitcoin.
* Rollup: A Layer 2 solution that executes batches of transactions off-chain, then submits compressed transaction data and the results to the main chain.
* RWA: Real-World Assets, such as bonds and real estate. The term often refers to tokenizing these assets so they can be issued and traded on a blockchain.
* SBT: Soulbound Token. A nontransferable token that represents identity, credentials, or similar attributes.
* Smart Contract: A program deployed on a blockchain that runs automatically according to predefined conditions.
* Sybil Attack: An attack in which someone creates many fake identities so that a few nodes pass for a large number of nodes, disrupting a distributed system.
* TVL: Total Value Locked. A measure of the value of assets locked in a DeFi protocol.
* VRF: Verifiable Random Function. Its output is pseudorandom and comes with a proof that others can verify.
* Web3: A blockchain-based vision for the next generation of the internet that emphasizes user ownership of data and assets.
* ZKML: Zero-Knowledge Machine Learning. The use of ZKPs to verify that a machine learning model performed inference correctly.

### Hyperledger Terms

* Anchor Peer: A peer that an organization makes visible to other organizations so that their peers can discover its members and communicate over gossip.
* Auditability: The ability of authorized parties to audit and inspect on-chain transactions.
* Block: A batch of ordered transactions, together with metadata such as the hash of the preceding block.
* Blockchain: A linked list of blocks. Except for the genesis block, each block’s header contains a hash of the preceding block’s contents.
* Bootstrap Peer: A peer that another peer contacts first when it starts, to learn about the rest of the network. The two must belong to the same organization.
* Chaincode: On-chain application code in Fabric, corresponding to the concept of a smart contract. Supported languages and runtimes include Go, Java, and Node.js.
* Channel: A mechanism for private isolation within a Fabric network. Only peers that join a channel can see its chaincode and transactions. A peer can join multiple channels and maintain a separate ledger for each.
* Commitment: The process by which a committing peer validates ordered transactions, writes the block to the ledger, and updates the world state.
* Committer: A peer role that checks ordered transactions against the endorsement policy and the versions in their read sets, writes the block to the ledger, and updates the world state with the valid transactions. It does not execute the chaincode again.
* Confidentiality: Only parties to a transaction can see its contents. Others need authorization to view them.
* Consenter Set: The set of ordering nodes that take part in consensus for a channel, as specified in the channel configuration.
* Endorsement: The process in which endorsing peers simulate a transaction proposal and sign the results. Once enough signatures have been collected to satisfy the endorsement policy, the transaction can be assembled (usually by the Gateway), signed by the client, and submitted for ordering.
* Endorser: A peer role that checks and simulates transaction proposals and signs the results.
* Invoke: A transaction type that calls a chaincode method. It generally specifies the method and its arguments.
* Ledger: The blockchain, which contains all transaction information, together with the current world state.
* Member: An entity on the network with its own root certificate, usually an organization. Every node and application must belong to a member. A member can have multiple peers on the same channel. It can also designate one or more of them as leader peers, which get blocks from the orderers and distribute them to its other peers.
* MSP (Membership Service Provider): An abstraction of membership services such as identity verification and certificate management. It supports pluggable implementations.
* Orderer: A node that puts the transactions it receives into a global order and packages them into blocks. Also called an Ordering Service Node (OSN).
* Permissioned Ledger: A ledger whose network requires authorization for every node. Unauthorized nodes cannot join.
* Privacy: Parties can conceal their identities in a transaction. Without special permissions, other members can verify the transaction but cannot learn the parties’ identities.
* Private Data: Data whose plaintext is visible only to some of the organizations on a channel. It is not disclosed to other organizations or to orderers.
* System Chain: A chain of configuration blocks, maintained by the system channel, that records the consortium members and network configuration. Fabric 3.0 removed the system channel. The Channel Participation API now manages application channels.
* Transaction: An operation that calls a chaincode method or that deploys or updates chaincode.
* Transactor: The client that initiates a transaction.
* World State: The latest value of each key in the ledger, produced by executing past transactions in order. It can be stored in a key-value or document database.
