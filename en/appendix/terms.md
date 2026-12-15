## Glossary

### General Terms

* Blockchain: A data structure and set of techniques that use cryptography to enable trustworthy information storage and processing.
* Byzantine Failure: A system failure that goes beyond message delays or delivery failures. Examples include message tampering and nodes that violate the protocol. Such failures can cause targeted damage to the system.
* CDN: Content Delivery Network. A network of cache servers deployed in advance at multiple geographic locations. It automatically serves requests from nearby cache servers to speed up content delivery.
* Consensus: Agreement among multiple participants in a distributed system on a particular piece of information, most often the order in which events occurred.
* Decentralization: An arrangement that requires no independent third party to act as a central authority. Sometimes also called polycentricity.
* Distributed: Implemented across multiple nodes. Typically, multiple entities work together under some form of organization to present a unified service to users.
* Distributed Ledger: A decentralized or multicenter recordkeeping platform maintained jointly by multiple parties.
* DLT: Distributed Ledger Technology. The technologies used to implement distributed ledgers, including blockchain and permission management.
* DTCC: Depository Trust and Clearing Corporation. The world’s largest provider of back-office services for financial transactions.
* Fintech: Financial Technology. Information technology used in finance.
* Gossip: A protocol for synchronizing data among nodes in a P2P network, for example by forwarding data to randomly selected neighbors.
* LDAP: Lightweight Directory Access Protocol. A distributed database protocol designed for queries and searches. It generally offers excellent read performance but often has poor write performance.
* Market Depth: A measure of how well a market absorbs large trades while keeping exchange rates stable. In a deep securities market, for example, large trades cause little price movement.
* MTBF: Mean Time Between Failures. The expected time a system can operate without a failure.
* MTTR: Mean Time to Repair. The expected time it takes to restore normal system operation after a failure.
* MVCC: Multi-Version Concurrency Control. A database technique that uses versions to process concurrent updates optimistically. The database rejects an update if the data version at the time of processing differs from the version specified in the request. A successful update increments the data version.
* Non-validating Peer: A historical term from Fabric 0.6. A non-validating peer did not maintain the ledger. It acted solely as a transaction proxy, handling client requests, performing basic validity checks, and forwarding transactions to validating peers. The current architecture no longer uses this role.
* P2P: A peer-to-peer communications network in which all nodes have equal standing and no central control mechanism exists.
* SLA/SLI/SLO: Service Level Agreement, Service Level Indicator, and Service Level Objective. These describe the service availability promised to users, the metric used to measure service performance, and its target value, respectively.
* SWIFT: Society for Worldwide Interbank Financial Telecommunication. It operates a global financial messaging network serving banks and financial institutions.
* Turing-complete: Capable of simulating a Turing machine, the precursor to the modern general-purpose computer. All Turing-complete machines are equivalent in terms of computability.
* Validating Peer: A historical term from Fabric 0.6. A validating peer was a core node that maintained the ledger, participated in consensus, and validated and executed transactions. Roles such as endorser and committer have replaced it in the current architecture.

### Cryptography and Security

* ASN.1: Abstract Syntax Notation One. A set of standards for describing how to represent, encode, transmit, and decode data. It is widely used in computing, communications, and security.
* CA: Certification Authority. The central authority in a PKI, responsible for creating and issuing certificates.
* CBDC: Central Bank Digital Currency. A digital currency issued by a central bank and usually tied to an existing fiat currency system.
* CRL: Certificate Revocation List. A list of revoked certificates.
* CSR: Certificate Signing Request. A request sent to a CA service to obtain a signed certificate. It includes information such as the common name, names, hosts, private key generation algorithm and key size, CA configuration, and serial number.
* DER: Distinguished Encoding Rules. A binary encoding format defined in ASN.1 that can store certificates or keys.
* Genesis Block: The first block in a blockchain. Usually used for initialization, it contains no user transactions but typically includes a coinbase or configuration transaction. For example, Bitcoin’s genesis block includes 50 BTC and a headline from The Times.
* Hash: An algorithm that maps a binary value of arbitrary length to a shorter, fixed-length binary value.
* IES: Integrated Encryption Scheme. A hybrid encryption scheme designed to withstand chosen-plaintext attacks, in which an attacker can obtain the ciphertext corresponding to any chosen plaintext. Implementations include DLIES, based on discrete logarithms, and ECIES, based on elliptic curves.
* Nonce: A cryptographic term for a temporary value, usually a random string.
* OCSP: Online Certificate Status Protocol. A protocol for querying an online service to check a certificate’s status, such as whether it has been revoked. Defined in RFC 2560.
* PEM: Privacy Enhanced Mail. An encoding format for storing certificates and keys, defined in RFCs 1421–1424.
* PKCS: Public-Key Cryptography Standards. A series of specifications developed by RSA Laboratories for implementing security using the RSA algorithm and related cryptographic techniques. The specifications are numbered PKCS #1 through PKCS #15. The earliest versions appeared in 1991. Each specification has since evolved independently, and other organizations now maintain some of them. For example, PKCS #1 remains at version 2.2, released in 2012, while OASIS has released version 3.2 of PKCS #11, the cryptographic token interface, since taking over its maintenance.
* PKI: Public Key Infrastructure. A security infrastructure based on public key cryptography.
* SM: ShangMi. China’s national commercial cryptography algorithms. Since 2010, China’s State Cryptography Administration has issued a series of related standards and specifications. The main ones are SM2 (a public key cryptography standard based on elliptic curves), SM3 (a hash algorithm standard), SM4 (a symmetric cryptography standard based on a block cipher), and SM9 (an identity-based digital certificate system). On October 30, 2017, the 55th meeting of the ISO/IEC information security subcommittee (SC27) formally accepted the SM2 and SM9 digital signature algorithms as international standards.
* ZKP: Zero-Knowledge Proof. A way to prove a statement without revealing unrelated information.

### Bitcoin and Ethereum Terms

* Account Abstraction: The use of standards such as ERC-4337 to let smart contracts serve as user accounts, enabling features such as social recovery and gas sponsorship.
* Bitcoin: A blockchain-based digital currency technology first proposed and implemented by Satoshi Nakamoto.
* BLS: Boneh-Lynn-Shacham signatures. A cryptographic scheme that supports signature aggregation and is widely used for validator signatures in PoS consensus.
* DAO: Decentralized Autonomous Organization. A loosely organized, self-governing group whose members coordinate through smart contracts on a blockchain.
* DApp: Decentralized Application. A smart contract deployed on a blockchain.
* DeFi: Decentralized Finance. Permissionless financial applications built with smart contracts.
* DePIN: Decentralized Physical Infrastructure Network. A network that uses token incentives to build and maintain physical infrastructure in the real world.
* EIP-4844 (Proto-Danksharding): An Ethereum proposal that introduced the blob data type in the Dencun upgrade, substantially reducing Layer 2 transaction costs.
* Flash Loan: An instant, uncollateralized DeFi loan that must be taken out and repaid within the same transaction.
* Layer 2: A scaling protocol built on top of Layer 1 (the main chain) to increase transaction speed and reduce costs. Rollups are one example.
* Lightning Network: A technology that increases transaction throughput through off-chain micropayment channels.
* MEV: Maximal Extractable Value. The additional profit validators can earn by reordering transactions.
* Miner: A person or organization that participates in mining.
* Mining: A brute-force search for a string that, when combined with a set of transaction data, produces a hash that meets specific criteria, such as starting with a certain number of zeros. Whoever finds the string can announce the discovery of a new block and receive a digital currency reward from the system.
* Mining Machine: Equipment designed specifically for mining digital currencies. Implementations include software, GPUs, FPGAs, and dedicated chips.
* Mining Pool: An arrangement in which miners combine their computing power and share the digital currency they earn.
* NFT: Non-Fungible Token. A token that represents ownership of a unique digital asset.
* PoS: Proof of Stake. Validators participate in block production, attestation, or voting according to their stake and the protocol’s rules. PoS dispenses with the computational mining required by PoW.
* PoW: Proof of Work. Solving a SHA256 hash puzzle at a specified difficulty.
* Rollup: A Layer 2 solution that executes and compresses large batches of transactions off-chain, then submits them to the main chain for verification.
* RWA: Real-World Assets. Tokenization represents traditional financial assets such as bonds and real estate on a blockchain.
* SBT: Soulbound Token. A nontransferable NFT that represents identity, credentials, or similar attributes.
* Smart Contract: An agreement with predefined terms that runs on a blockchain.
* Sybil Attack: An attack in which a small number of nodes use fabricated or stolen identities to impersonate many nodes and disrupt a distributed system.
* TVL: Total Value Locked. A measure of the value of assets locked in a DeFi protocol.
* VRF: Verifiable Random Function. A cryptographic tool that generates verifiable pseudorandom output.
* Web3: A blockchain-based vision for the next generation of the internet that emphasizes user ownership of data and assets.
* ZKML: Zero-Knowledge Machine Learning. The use of ZKPs to verify that a machine learning model performed inference correctly.

### Hyperledger Terms

* Anchor: A peer that an organization makes visible to other organizations to help peers across organizations communicate over the gossip network.
* Auditability: The ability to audit and inspect on-chain transactions with the appropriate permissions and authorization.
* Block: A batch of confirmed transaction data ready to be added to the blockchain through consensus.
* Blockchain: A linked list of blocks. Except for the genesis block, each block’s header contains a hash of the preceding block’s contents.
* Bootstrap: A newly started peer can connect to a list of bootstrap peers to discover other peers on the network. Bootstrap peers must belong to the same organization.
* Chaincode: Application code that runs on a blockchain. It extends the concept of smart contracts and supports languages and runtimes such as Go and Node.js. Most chaincode implementations are Turing-complete.
* Channel: A mechanism for private isolation within a Fabric network. Only peers that join a channel can see its chaincode and transactions. A peer can join multiple channels and maintain a separate ledger for each.
* Commitment: The process by which a committing peer validates ordered transactions, records the transaction data in a block, and updates the world state.
* Committer: A peer role responsible for validating transactions after an orderer puts them in sequence. Checks cover endorsement policies, read/write set versions, and MVCC, among other things. The committer commits valid transactions to the ledger and updates the world state. It neither reexecutes chaincode nor selects transactions to execute after ordering.
* Confidentiality: Only parties to a transaction can see its contents. Others need authorization to view them.
* Consenter Set: Under Raft consensus, a designated group of orderers can maintain each channel. These orderers form the channel’s consenter set. The system channel’s consenter set includes all orderers.
* Endorsement: Under the endorsement policy specified when chaincode is deployed, the relevant peers simulate and check a transaction proposal to decide whether to endorse it. Once the proposal receives enough endorsements, the client can construct a formal transaction for the next stage of consensus.
* Endorser: A peer role responsible for checking whether a transaction is valid and deciding whether to endorse and sign it.
* Invoke: A transaction type that calls a chaincode method. It generally specifies the method and its arguments.
* Ledger: The blockchain, which contains all transaction information, together with the current world state.
* Member: The identity of a specific entity with its own root certificate on the network. Every node and application must belong to a member. A member can have multiple peers on the same channel. One serves as the leader, interacting with orderers on the member’s behalf and distributing ordered blocks to the member’s other peers.
* MSP (Member Service Provider): An abstract component that implements membership services such as identity verification and certificate management. It supports pluggable implementations of different types of membership services.
* Orderer: A consensus service role that establishes a globally agreed-upon order for the transactions it receives. Also called an Ordering Service Node (OSN).
* Permissioned Ledger: A ledger whose network requires authorization for every node. Unauthorized nodes cannot join.
* Privacy: Parties can conceal their identities in a transaction. Without special permissions, other members can verify the transaction but cannot learn the parties’ identities.
* Private Data: Data whose plaintext is visible only to a subset of member organizations on a channel. This keeps transaction data from being disclosed to unrelated organizations or orderers.
* System Chain: A chain of configuration blocks that record changes to the network configuration. It can generally serve as a consortium agreement among network members. Fabric 3.0 removed the system channel mechanism. The Channel Participation API now manages application channels.
* Transaction: An operation that calls a function on the ledger or deploys or updates chaincode. Chaincode implements the function being called.
* Transactor: The client that initiates a transaction.
* World State: The latest global state of the ledger. Fabric uses it to store the most recent state resulting from past transactions. It can use a key-value or document database for storage.
