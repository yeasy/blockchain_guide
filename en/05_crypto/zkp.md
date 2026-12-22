## Zero-Knowledge Proofs

A zero-knowledge proof (ZKP) allows one party, the prover, to convince another, the verifier, that a statement is true **without revealing anything beyond the fact that it is true**. Blockchains use zero-knowledge proofs widely for scaling and privacy.

### Basic Concepts

In 1985, Goldwasser, Micali, and Rackoff introduced the concept of zero-knowledge proofs in their paper “The Knowledge Complexity of Interactive Proof-Systems.” It shared the first [Gödel Prize](https://sigact.org/prizes/g%C3%B6del/1993.html), awarded in 1993, with a paper by Babai and Moran.

A zero-knowledge proof system must satisfy three core properties:

*   **Completeness**: If the statement is true, an honest prover can always convince an honest verifier.
*   **Soundness**: If the statement is false, a dishonest prover cannot convince the verifier, except with negligible probability.
*   **Zero-knowledge**: The verifier learns nothing except that the statement is true.

### A Classic Analogy: Ali Baba’s Cave

Imagine a ring-shaped cave. Deep inside is a door that opens only with a password. Alice wants to prove to Bob that she knows the password without revealing it.

1.  Bob waits outside, where he cannot see into the cave.
2.  Alice randomly chooses the left or right path and walks to the door.
3.  Bob walks to the entrance and calls out at random for Alice to return by the left or right path.
4.  If Alice emerges from the side Bob named, she may know the password and have opened the door, or she may have guessed correctly (a 50% chance).

Over 20 rounds, an Alice who does not know the password has only a 1/2^20 chance of guessing right every time, or about one in a million. If she always emerges from the side Bob names, he can be confident that she knows the password, yet he never learns the password itself.

### From Interactive to Non-Interactive Proofs

The cave example is an interactive proof because it takes several rounds of communication. Even if Bob records the whole process, the recording will not convince anyone else, since the two could have colluded.

On a blockchain, anyone must be able to verify a proof independently at any time. Blockchains therefore use non-interactive zero-knowledge proofs (NIZKs), in which the prover sends a single proof. In 1988, Blum, Feldman, and Micali showed that a common reference string shared by both parties can replace the interaction. Another common method is the Fiat–Shamir transform, which replaces the verifier’s random questions with the output of a hash function.

In 2012, Bitansky, Canetti, Chiesa, and Tromer introduced the concept of a SNARK in a [paper](https://eprint.iacr.org/2011/443). Several practical schemes followed, and Zcash was the first to use them at scale.

### Main Types

The two most common families of proof systems are as follows:

*   **zk-SNARK** (Zero-Knowledge Succinct Non-Interactive Argument of Knowledge): “Succinct” means that proofs are small and quick to verify.
*   **zk-STARK** (Zero-Knowledge Scalable Transparent Argument of Knowledge): “Scalable” means that proving time grows almost linearly with the size of the computation, while verification time grows much more slowly. “Transparent” means that no trusted setup is needed.

The word “argument” in both names means that soundness holds only against provers with limited computing power.

A trusted setup generates public parameters that some schemes need in advance. If the secret values used in the process, known as “toxic waste,” leak, an attacker can forge proofs. In practice, many parties usually generate the parameters together, and the result is secure as long as one of them honestly destroys their secret. Not every SNARK needs a trusted setup. The table compares typical schemes:

| Scheme | Trusted setup | Proof size | Main security basis |
|------|---------|---------|-------------|
| [Groth16](https://eprint.iacr.org/2016/260) | Separate setup for each circuit | Smallest, only 3 group elements | Elliptic curve pairings |
| [PLONK](https://eprint.iacr.org/2019/953) (KZG commitments) | Universal and updatable, one setup for different circuits | Small, under 1 KB | Elliptic curve pairings |
| [Halo 2](https://zcash.github.io/halo2/) (IPA commitments) | Not needed | A few KB | Elliptic curve discrete logarithms |
| [STARK](https://eprint.iacr.org/2018/046) | Not needed | Larger, typically tens of KB or more | Hash functions, generally believed to resist quantum attacks |

The Zcash team developed Halo 2, which the Zcash Orchard protocol has used since 2022. Versions of Halo 2 that use KZG commitments still need a trusted setup. Starknet uses STARKs. Many systems combine the two families. They generate a proof quickly with a STARK, then compress it with a SNARK before posting it on-chain.

### Blockchain Applications

#### 1. ZK Rollups (Layer 2 Scaling)

ZK rollups process batches of transactions off-chain and then submit a succinct validity proof to Layer 1. Layer 1 only needs to verify the proof and does not reexecute every transaction, which increases throughput and reduces costs. Rollups rely mainly on the succinctness of the proofs. Using them does not by itself keep transactions confidential.

##### Checking the Status of zkEVM and ZK Rollup Projects

ZK rollup and zkEVM implementations each have their own trade-offs, and their status changes quickly. When choosing one, consult official documentation and live data, and check the following dimensions:

| Dimension | Questions to Verify |
|---------|-------------|
| Mainnet status | Is the mainnet still actively maintained? Has the project announced a migration, reduced support, or a sequencer shutdown? |
| EVM compatibility | Does the implementation offer bytecode equivalence or Solidity source compatibility? Does it require a specific compiler or impose account abstraction constraints? |
| Proof system | Which scheme and curve does the final on-chain proof use? Has it been thoroughly audited? What other protection applies if the proof system fails? |
| Data availability | Is transaction data published to L1? Does the system rely on an external data availability (DA) layer or committee? |
| Sequencer/prover | Is control over sequencing, proving, and upgrades centralized? Is there a forced exit mechanism? |
| Metric sources | Do TPS, TVL, fees, and proof latency reflect the latest data from official dashboards or block explorers? |

For example, the Polygon zkEVM Mainnet Beta sequencer [shut down on July 3, 2026](https://www.polygon.technology/polygon-zkevm), and the network no longer processes transactions. Assets held in wallets can be claimed through an official portal until December 31, 2027. Assets locked in DeFi and other contracts cannot be recovered this way.

#### 2. Privacy

*   **Private transactions**: In Zcash, for example, users can make “shielded” transactions that hide the sender, recipient, and amount.
*   **Identity privacy**: Users can prove they meet certain criteria, such as being over 18, without revealing the underlying details.

#### 3. Cross-Chain Bridge Security

Traditional cross-chain bridges rely on multisignature schemes or committees, which can create single points of failure. ZKP-based bridges can prove that events occurred on the source chain without trusting a set of witnesses. They still depend on the security of the source chain’s consensus, the contract code, and upgrade permissions.

### Challenges

*   **Computational overhead**: Verification is fast, but generating proofs requires substantial computing resources and remains a bottleneck. Hardware acceleration using GPUs, FPGAs, and ASICs is a major area of research.
*   **Development complexity**: Writing ZK circuits requires specialized knowledge, and a missing constraint can let forged proofs pass verification. Dedicated languages such as **Circom**, **Noir**, and **Cairo** are making development more accessible.
*   **Curve security**: Many SNARKs depend on elliptic curves for their security. The Ethereum Foundation has [warned that BN254 should be treated as insecure](https://blog.ethereum.org/2026/12/06/bn254-security-warning), including against non-quantum attackers. Rollups, bridges, and applications that use BN254 proofs should reexamine their defense in depth. Ethereum L1 and ordinary wallets are not affected.
*   **Standardization**: Different schemes lack interoperability, and industry standards are still taking shape.
