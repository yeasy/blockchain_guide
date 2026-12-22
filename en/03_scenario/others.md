## Other Applications

This section covers blockchain experiments in cloud storage, social networking, voting, prediction markets, and other areas. It also introduces two building blocks widely used by other applications: stablecoins and decentralized identifiers.

### Cloud Storage

Storj provides distributed cloud storage and lets users earn money by renting out spare disk space. Files are end-to-end encrypted before upload, split into pieces using erasure coding, and spread across different nodes. A file can be reconstructed from any sufficient number of pieces.

Storj is not fully decentralized. Services called [Satellites](https://storj.dev/learn/concepts/satellite) manage file metadata, node reputation, data audits and repairs, and payments. The blockchain is used mainly to pay node operators in STORJ tokens. In October 2025, the data company Inveniam [announced its acquisition of Storj](https://www.storj.io/blog/storj-joins-inveniam-to-accelerate-innovation/).

### Communication and Social Networking

BitMessage is a peer-to-peer encrypted messaging protocol designed to hide both the identities of the parties and the contents of their messages. It borrows Bitcoin’s approach to encoding addresses and broadcasting messages and requires senders to complete a proof of work to limit spam.

Similar early experiments include Twister, a decentralized microblogging service, and Dot-Bit, a domain name system based on Namecoin.

### Voting

Projects such as Follow My Vote proposed recording ballots on a blockchain so voters could check that their ballots had been counted and follow the tally in real time.

Blockchain can keep recorded ballots from being quietly altered, but it does not address the main risks of online voting. Malware may control a voter’s device, voters may be coerced, and ballot secrecy may be compromised. West Virginia tested Voatz, a blockchain-based voting app. In 2020, MIT researchers [found](https://www.usenix.org/conference/usenixsecurity20/presentation/specter) vulnerabilities that would let attackers alter, stop, or expose a user’s vote.

### Online Music

Ujo, a ConsenSys venture, used smart contracts to register music rights and automatically distribute revenue to rights holders. The singer Imogen Heap released the song “Tiny Human” through it in 2015. The platform later shut down.

### Prediction Markets

Augur is a prediction market on Ethereum launched in 2018. Anyone can create a market on the outcome of an event or trade in existing markets. Smart contracts hold the funds and pay out according to the result. REP token holders report the outcome, and contested reports go through a dispute process. Users therefore still face the risks of incorrect reports, contract vulnerabilities, and market manipulation. After a long period of inactivity, the project [restarted](https://www.augur.net/) in 2025. Many jurisdictions treat prediction markets as gambling or financial derivatives, so users should check local rules first.

### Video Games

In March 2017, the Malaysian game studio Xhai Studios announced that some of its games would integrate XEM, the token of the NEM blockchain, for in-game payments and exchange with game currency. This was an early attempt to replace third-party payment services with cryptocurrency. Later blockchain games more often represent items as NFTs. See “[Digital Art and NFTs](nft.md).”

### Proof of Existence

A blockchain can prove that a document existed at a given time and has not changed since. Zhigui Technology’s copyright platform in China, for example, lets creators register digital fingerprints of their works as evidence for later claims.

Such records prove only the time of registration and the integrity of the content. They do not, by themselves, prove that the person who registered a work created it. In an infringement case, courts still examine the evidence under the applicable law. See “[Digital Government](gov.md)” for the rules in China.

### Stablecoins

Stablecoins are crypto tokens pegged to an asset, usually the US dollar. They are used for on-chain payments, settlement, and holding funds. There are three main types:

* **Fiat-backed**: The issuer holds reserves such as cash and short-term government securities and promises redemption. Examples are USDT (issued by Tether) and USDC (issued by Circle). Issuers differ in reserve composition, disclosure, redemption terms, and regulators.
* **Overcollateralized**: Users mint stablecoins by depositing crypto assets or other collateral worth more than the amount minted. Examples are DAI and USDS in the Sky (formerly MakerDAO) system.
* **Algorithmic**: These rely mainly on minting and burning tokens to balance supply and demand, without full reserves. TerraUSD (UST) lost its peg and collapsed in May 2022, exposing the risks of this design.

Some projects have changed their designs. Frax, for example, initially relied partly on an algorithm but later moved toward full collateralization. For how stablecoins are minted and the risks involved, see “[DeFi Protocols and Applications](../12_web3/defi.md).” For US regulation, see “[The GENIUS Act](../15_frontiers/genius_act.md).”

### Decentralized Identifiers (DIDs)

A decentralized identifier (DID) is a digital identifier that users generate and control themselves. Each DID corresponds to a DID document listing the public keys that can be used for verification. The World Wide Web Consortium (W3C) published the [DID 1.0](https://www.w3.org/TR/did-1.0/) standard in 2022.

Attributes such as education and age are expressed as verifiable credentials (VCs). An issuer signs a credential and gives it to the holder, who presents it to verifiers. [VC 2.0](https://www.w3.org/TR/vc-data-model-2.0/), published by W3C in 2025, supports selective disclosure. Holders can present only what is needed, such as proof that they are over 18, without revealing their date of birth.

DIDs do not necessarily use blockchain. The standard allows many methods. Some write DID documents to a blockchain, some (such as did:web) host them on a website, and others (such as did:key) derive them directly from a public key. The right choice depends on the trust and update mechanisms an application needs.
