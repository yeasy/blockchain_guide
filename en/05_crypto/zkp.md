## Zero-Knowledge Proofs

A zero-knowledge proof (ZKP) is one of the most important concepts in modern cryptography and one of the most active areas of blockchain research. It allows one party (the prover) to prove to another (the verifier) that a statement is true **without revealing anything beyond the statement itself**.

### Basic Concepts

In 1985, Goldwasser, Micali, and Rackoff introduced the concept of zero-knowledge proofs in their paper “The Knowledge Complexity of Interactive Proof-Systems.”

A zero-knowledge proof system must satisfy three core properties:

*   **Completeness**: If the statement is true, an honest prover can always convince an honest verifier.
*   **Soundness**: If the statement is false, a dishonest prover has only a negligible chance of convincing the verifier.
*   **Zero knowledge**: During verification, the verifier learns nothing beyond the fact that the statement is true.

### A Classic Analogy: Ali Baba’s Cave

Imagine a circular cave with a door halfway around the loop that opens only with a password. Alice wants to prove to Bob that she knows the password without telling him what it is.

1.  Bob waits outside the cave entrance.
2.  Alice randomly chooses the left or right path into the cave.
3.  Bob walks up to the entrance, randomly chooses a side, and calls out for Alice to come out on that side.
4.  If Alice comes out on the side Bob specified, she may know the password and be able to open the door, or she may simply have guessed correctly (a 50% chance).

If they repeat the process many times (say, 20 times) and Alice comes out on the requested side every time, Bob can be highly confident that Alice knows the password. He never learns the password itself.

### Main Types

#### zk-SNARKs

**Zero-Knowledge Succinct Non-Interactive Argument of Knowledge**

*   **Succinct**: Proofs are very small and quick to verify.
*   **Non-interactive**: The prover sends the proof once. The verifier can then check it without further communication.
*   **Trusted setup required**: An initialization phase generates public parameters. If the secret material from this phase, known as “toxic waste,” leaks, it compromises the system’s security.

Representative projects include **Zcash** (the first project to use zk-SNARKs in a cryptocurrency) and **zkSync**.

#### zk-STARKs

**Zero-Knowledge Scalable Transparent Argument of Knowledge**

*   **Scalable**: Proof generation and verification times scale more favorably as the problem grows.
*   **Transparent**: No trusted setup is required, eliminating the associated security risks.
*   **Larger proofs**: STARKs produce larger proofs than SNARKs.

Representative projects include **Starknet** and **StarkEx**.

#### Other Widely Used Proof Systems (2026 Update)

As the technology has evolved, universal SNARKs have become mainstream. They support arbitrary circuits with a single trusted setup or, like STARKs, no trusted setup at all.

*   **Plonk**: One of the most widely used universal SNARK schemes today, Plonk supports an updatable trusted setup.
*   **Halo2**: Developed by the Zcash team, Halo2 uses recursive proofs to achieve high scalability without a trusted setup.

### Blockchain Applications

#### 1. ZK Rollups (Layer 2 Scaling)

ZK rollups use zero-knowledge proofs to process batches of transactions off-chain and then submit a succinct validity proof to Layer 1. Layer 1 only needs to verify the proof. It can skip reexecuting every transaction, substantially increasing throughput and reducing costs.

Which projects are representative can change as mainnet status, governance, and ecosystem migrations evolve. Consult each project’s official documentation and announcements. TPS, TVL, and proof latency change quickly, so consult current data when choosing a platform.

##### Checking the Status of zkEVM and ZK Rollup Projects

Several ZK rollup and zkEVM implementations are available, each with its own trade-offs. When choosing one, check the following dimensions:

| Dimension | Questions to Verify |
|---------|-------------|
| Mainnet status | Is the mainnet still actively maintained? Has the project announced a migration, reduced support, or a sequencer shutdown? |
| EVM compatibility | Does the implementation offer bytecode equivalence or Solidity source compatibility? Does it require a specific compiler or impose account abstraction constraints? |
| Data availability | Is transaction data published to L1? Does the system rely on an external data availability (DA) layer or committee? |
| Sequencer/prover | Is control over sequencing, proving, and upgrades centralized? Is there a forced exit mechanism? |
| Metric sources | Do TPS, TVL, fees, and proof latency reflect the latest data from official dashboards or block explorers? |

**Polygon zkEVM status**: The Polygon zkEVM Mainnet Beta sequencer stopped producing blocks on July 1, 2026. The network has processed no transactions since then. Polygon provides an official portal for claiming assets held in wallets. Funds locked in DeFi protocols cannot migrate automatically. Assets that remain unclaimed after December 31, 2027, will be considered abandoned. New projects should no longer choose it.

**Performance and security trade-offs**:

zkEVM design involves several trade-offs:

| Dimension | Prioritizing Speed and Cost | Prioritizing Stability and Security |
|--------|---------|----------|
| Proof system | Use a newer or highly customized proving stack to reduce proof generation costs | Use more mature, thoroughly audited proving components |
| Proof latency | Submit proofs more frequently, which requires faster provers and greater operational capacity | Take a more conservative approach to batching and proof submission, resulting in slower confirmations |
| EVM compatibility | Offer source-level compatibility or impose specific compiler or opcode constraints | Approach bytecode-level compatibility more closely, reducing migration costs |
| Risk tolerance | Moderate to high | Low |
| Use cases | High-frequency trading, gaming | Asset custody, DeFi lending |

#### 2. Privacy

*   **Private transactions**: In Zcash, for example, users can make “shielded” transactions that hide the sender, recipient, and amount.
*   **Identity privacy**: Users can prove they meet certain criteria, such as being over 18, without revealing the underlying details.

#### 3. Cross-Chain Bridge Security

Traditional cross-chain bridges rely on multisignature schemes or committees, which can create single points of failure. ZKP-based bridges can use mathematical proofs to verify that events occurred on the source chain without having to trust a third party.

### Challenges and Outlook

*   **Computational overhead**: Generating zero-knowledge proofs requires substantial computing resources. Verification is fast, but proof generation remains a bottleneck. Hardware acceleration using FPGAs, GPUs, and ASICs is a major area of research.
*   **Development complexity**: Writing ZK circuits requires specialized knowledge. ZK-specific languages such as **Circom**, **Noir**, and **Cairo** are making development more accessible.
*   **Curve security**: Many SNARKs depend on elliptic curves for their security. The Ethereum Foundation has [warned that BN254 should be treated as insecure](https://blog.ethereum.org/2026/12/06/bn254-security-warning), including against non-quantum attackers. Rollups, bridges, and applications that use BN254 proofs should reexamine their defense in depth. Ethereum L1 and ordinary wallets are not affected. When choosing a proof system, also check which curve the final on-chain proof uses.
*   **Standardization**: Different ZK schemes lack interoperability, and industry standards are still taking shape.

Zero-knowledge proofs are widely regarded as the most important technological breakthrough in blockchain since smart contracts. As the technology matures, it will play an increasingly important role in privacy, scalability, and verifiable computation.
