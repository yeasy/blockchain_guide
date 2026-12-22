## AI and Web3

Artificial intelligence (AI) and blockchain are being combined in two main ways. AI agents use on-chain accounts to hold assets, make payments, and call contracts. On-chain incentives and cryptographic proofs help organize and verify off-chain AI computation. This section surveys the uses and the main projects. The next two sections cover mechanisms and case studies.

### Key Areas of Convergence

#### 1. The Agent Economy

An AI agent can call tools and complete multistep tasks to reach a goal. When a task involves payment, a blockchain can provide two capabilities:

* **Payment and settlement**: A program can control an on-chain account directly and pay in stablecoins, so each agent does not need its own bank account. A smart contract account based on ERC-4337 can also limit spending and callable contracts on-chain.
* **Coordination through contracts**: Parties can use an escrow contract to set payment conditions. For example, [Safe’s guides for agents](https://docs.safe.global/home/ai-overview) let an agent propose transactions from a multisignature account for a person to approve, or spend on its own within a limit.

#### 2. Decentralizing Computing and Data

* **Decentralized computing (DePIN x AI)**: Networks such as **Render**, **Akash Network**, **io.net**, and **Aethir** pool GPUs from data centers and individuals, mainly for rendering, inference, and fine-tuning. Training large models requires fast connections between nodes, so nodes scattered across the public internet cannot easily replace a centralized cluster. See [DePIN](depin.md) for cost, reliability, and hardware verification.
* **Decentralized data networks (Data DAOs)**: Data providers manage data collectively, license it for AI training, and share the revenue. **Ocean Protocol** provides tools for trading data. On-chain records can state the license terms, but they cannot prevent copying or resolve copyright and privacy issues by themselves.

#### 3. ZKML (Zero-Knowledge Machine Learning)

ZKML uses zero-knowledge proofs to show that a particular model produced a given output from a specific input. The verifier does not need to rerun the inference.
* **On-chain verification**: Complex inference is impractical to run in a smart contract. It can run off-chain, with only the result and a succinct proof submitted on-chain.
* **Privacy**: The prover can keep model parameters or inputs, such as medical or financial data, hidden from the verifier. The party running the inference still sees them in plaintext. Keeping data hidden from that party requires homomorphic encryption, secure multiparty computation, or a trusted execution environment.
* **Main limitations**:
    * **High proving cost**: Generating a proof for a neural network takes far more computation than running inference directly, which makes real-time use difficult.
    * **Limited model size**: [Published research](https://arxiv.org/abs/2404.16109) has produced a proof for a 13-billion-parameter model in under 15 minutes, but this required GPU acceleration.
    * **Curve security**: Some tools depend on the BN254 curve, which the [Ethereum Foundation now considers insecure](https://blog.ethereum.org/2026/12/06/bn254-security-warning). Check which curve a proof system uses before choosing it.
    * **Costs and benefits**: A proof may cost more than its result is worth, so assess each use case.

#### 4. Content Authenticity and Provenance

Creators can sign content and record its hash on a blockchain to prove that it existed before a certain time. A hash does not prove that the content is true or that the person who uploaded it is the author. In practice, it needs to be combined with provenance standards such as [C2PA](https://c2pa.org/), platform reviews, and legal evidence. Blockchain alone cannot solve the deepfake problem.

#### 5. DeFAI: Combining Decentralized Finance and AI

DeFAI refers to using AI to assist with or execute DeFi operations, such as converting natural language into transactions, adjusting liquidity ranges, and monitoring risk. Because model output is uncertain, deterministic code and contracts should limit what the model can do. See [DeFAI and smart contract security](ai_agents_blockchain.md) for the execution process and security requirements.

#### 6. M2M Micropayments and Financial Infrastructure for Agents

Card networks usually charge a percentage plus a fixed fee per transaction, which does not suit machine-to-machine (M2M) payments of less than a cent. Stablecoins can lower the cost of each payment, but on-chain fees and settlement delays still count.

Protocols such as x402 and MPP build payment into HTTP requests. Providers such as [Nevermined](https://nevermined.ai/) offer payment and billing tools for agents. Measurements of agent payments must separate real purchases from self-dealing, and different firms’ figures vary widely. See [the x402 protocol](ai_agents_blockchain.md) for the payment flow and adjusted data.

#### 7. Decentralized Agent Identity and Discovery

Agents need to tell others who they are, what they can do, and how to reach them. A common approach is to identify an agent with a decentralized identifier (DID) or an on-chain token and publish a machine-readable description of its capabilities and service endpoints at a fixed location. ERC-8004 uses this structure and adds registries for reputation and validation. Publishers fill in the registration data themselves, so it does not replace checking the service.

### Representative Projects

* **Bittensor (TAO)**: Each subnet defines its own tasks. Validators score miners, and Yuma Consensus distributes rewards based on those scores and stake.
* **ASI Alliance**: Fetch.ai, SingularityNET, and Ocean Protocol formed the Artificial Superintelligence Alliance in 2024 to share a token and infrastructure. CUDOS later joined, and the Ocean Protocol Foundation withdrew.
* **World** (formerly Worldcoin): Co-founded by Sam Altman, World uses a device called the Orb to capture images of the iris and issues a [World ID](https://world.org/world-id) to people who pass verification. The credential shows that its holder is a unique human. It cannot stop someone from handing the credential to another person or an AI, and collecting biometric data is subject to local privacy law.

---

### Further Reading

* [“AI and Web3 Integration: In-Depth Case Studies and Practical Analysis”](ai_web3_deep_cases.md): Bittensor’s incentives, ZKML proof scales, AI market making, and Gensyn’s verification of computation.
* [“Integrating Agentic AI and Blockchain: Infrastructure, Autonomous Economies, and Systemic Effects”](ai_agents_blockchain.md): Execution layers, identity and payment protocols, agent networks, and the design of permissions and security.
