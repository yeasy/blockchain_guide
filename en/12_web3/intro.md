## Web3 Concepts and Architecture

Web3 aims to give users greater control over their digital assets and data. The distinction between Web1, Web2, and Web3 turns on what users can do online and who controls the underlying resources.

### From Web1 to Web3

#### Web1 (1990–2005) — Read

Web1 consisted largely of static pages. Early examples include the Yahoo and Sina portals.

*   **Characteristics** — The early internet relied on decentralized protocols such as HTTP and SMTP. Companies produced much of the content, and users generally read it.
*   **Model** — Platform → User.

#### Web2 (2005–2020) — Read and Write

Social networks and online platforms such as Facebook, Twitter, and WeChat became central to Web2.

*   **Characteristics** — Users post their own content and interact with one another. Centralized platforms control and monetize much of the resulting data.
*   **Model** — User ↔ Platform ↔ User.
*   **Problems** — Privacy breaches, data monopolies, differential pricing that disadvantages loyal customers, and platform censorship.

#### Web3 (2020–Present) — Read, Write, and Own

Web3 uses blockchains to record and transfer value.

*   **Characteristics** — Cryptographic keys and distributed ledgers let users control accounts, authorize access to data, and hold assets such as tokens and NFTs.
*   **Core principles** — Permissionless access, censorship resistance, and user sovereignty.

### Web3 Technical Architecture

A typical Web3 application uses four layers of technology.

#### 1. Infrastructure (Layers 0 and 1)

The infrastructure layer establishes how blockchains agree on records and communicate with one another.
*   **Layer 0** provides cross-chain communication or shared security. Examples include the Polkadot Relay Chain and the Inter-Blockchain Communication (IBC) protocol used in Cosmos.
*   **Layer 1** networks such as Ethereum, Solana, and Bitcoin maintain their own ledgers, reach consensus, and enforce rules for executing transactions and contracts.

#### 2. Scaling Layer (Layer 2)

Layer 2 systems increase throughput and lower execution costs by handling work outside the base chain. The Ethereum chapter describes this approach in more detail.

Examples include optimistic rollups, such as those used by Optimism, and zero-knowledge rollups (ZK-rollups).

#### 3. Middleware and Protocol Layer

This layer connects the underlying blockchains to applications.
*   **Decentralized storage** systems such as IPFS, Arweave, and Filecoin can store large files, including images and videos, off-chain.
*   **Oracles** such as Chainlink supply smart contracts with external data, including asset prices and weather observations.
*   **Identity and naming** services help users identify accounts. The Ethereum Name Service (ENS) resolves a human-readable name such as `alice.eth` to an address.
*   **Indexing** services such as The Graph let decentralized applications (DApps) query on-chain data efficiently.

#### 4. Application Layer (DApps)

This layer provides the interfaces users interact with directly.
*   **DeFi**: Uniswap, Aave.
*   **NFT marketplaces**: OpenSea, Blur.
*   **GameFi**: Axie Infinity.
*   **SocialFi**: Lens Protocol.

### Web3 Accounts: Wallets

A **wallet** manages the keys used to authorize transfers and prove control of an account.
*   **Noncustodial wallets** leave control of private keys with the user.
*   **Sign-In with Ethereum** lets applications that implement EIP-4361 authenticate a user by verifying a wallet signature. This can reduce the need for separate accounts.

A shared account can connect applications that would otherwise keep separate user records. Moving data or combining services across applications still requires compatible standards and permissions. Wallet design, privacy rules, regulation, and cross-chain interoperability also affect what users can do.

### Challenges and Practical Constraints

Several constraints limit wider adoption.
*   **Usability and security.** With self-custody, losing a private key and all recovery options can permanently cut off access to funds. There may be no service provider to reset a password.
*   **Regulatory uncertainty.** Rules for crypto assets and DeFi protocols vary by jurisdiction.
*   **Scalability and cost.** Base chains such as Ethereum have limited throughput. Even with Layer 2 networks, frequent interactions can cost more than they would on a centralized service.
*   **Adoption.** Speculation still attracts many users. Sustained adoption depends on applications that offer practical benefits.
