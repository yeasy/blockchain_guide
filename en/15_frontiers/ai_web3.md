## The Convergence of AI and Web3

Artificial intelligence (AI) and Web3 are widely regarded as two key drivers of the Fourth Industrial Revolution. AI can raise productivity. Web3 can change who controls the resources used in production and how participants share the proceeds. Combining the two (Crypto x AI) has led to new business models and system architectures.

### Key Areas of Convergence

#### 1. The Agent Economy

Hundreds of millions of AI agents may eventually interact with people and one another online.

* **Payments and value settlement**: AI agents cannot open traditional bank accounts, but they can readily own crypto wallets, such as smart contract wallets based on ERC-4337. Blockchain gives agents a native network for payments and value settlement, allowing them to hire and pay one another.
* **Autonomous interaction and decision-making**: Agents can use predefined smart contracts to exchange resources without having to trust one another. For example, they can purchase API keys, data, or computing power and complete complex business processes autonomously. One example is **Gnosis Safe**, which allows AI agents to operate multisignature wallets and manage funds.

#### 2. Decentralizing Computing and Data

Training and running foundation models requires vast amounts of computing power and data. Decentralized networks can help break the monopolies of large centralized providers.
* **Decentralized computing (DePIN x AI)**: Networks such as **Render**, **Akash Network**, **io.net**, and **Aethir** pool idle consumer GPUs and even data center resources worldwide. They provide distributed training or inference for large language models (LLMs) at significantly lower costs than leading cloud providers.
* **Decentralized data networks (Data DAOs)**: Users own the data they generate and earn revenue by licensing it for AI training. This approach addresses privacy and copyright disputes arising from large AI companies scraping internet users’ data for training without compensation. One example is the data marketplace built by **Ocean Protocol**.

#### 3. ZKML (Zero-Knowledge Machine Learning)

ZKML is one of the most advanced ways to connect AI with blockchain smart contracts. It uses zero-knowledge proofs to establish that a particular AI model produced a given output from a specific input, without rerunning the computation on-chain or disclosing private data.
* **Use cases and prospects**: Complex AI inference is ordinarily too expensive to run in smart contracts. With ZKML, inference can run off-chain, and only the result and a succinct proof need to be submitted on-chain. Infrastructure projects such as Modulus and Giza support this approach.
* **Privacy**: Models can run inference on encrypted, proprietary medical or financial data without revealing the underlying details.
* **Key limitations and practical challenges (as of 2025)**:
    * **Proof generation remains expensive**: Despite continued optimization that has cut generation times from several minutes to a few seconds, generating zero-knowledge proofs for deep neural networks still requires far more computation than inference alone. This poses a challenge for real-time applications.
    * **Model size limits**: ZKML is currently practical for models with millions to hundreds of millions of parameters. For modern LLMs with billions to hundreds of billions of parameters, generating a zero-knowledge proof for an entire inference run remains infeasible. Practical approaches do exist for proving computations in submodels or specific layers.
    * **Hardware requirements**: Efficient proof generation requires specialized GPU or FPGA acceleration, which increases deployment costs.
    * **Transition from research to early adoption**: Projects such as Modulus and Giza have released usable development frameworks, but large-scale production deployments remain limited.
    * **Costs and benefits**: In many scenarios, generating a proof may cost more than the economic value of solving the problem itself. Feasibility must be assessed for each use case.

#### 4. Content Authenticity and Provenance

Generative AI (GenAI) has made convincing forgeries, known as deepfakes, commonplace.

* Blockchain timestamps, digital signatures, and traceable records can contribute to content authentication. Creators can record hashes of original digital content on-chain and use them alongside C2PA, platform reviews, and a legally documented chain of custody to establish ownership and counter malicious AI-generated forgeries. Blockchain alone cannot solve the deepfake problem.

#### 5. DeFAI: Combining Decentralized Finance and AI

**DeFAI (Decentralized Finance + AI)** is a major application of AI and blockchain. It integrates AI capabilities into decentralized finance protocols to automate tasks such as intelligent trading, risk assessment, and liquidity management. For example, AI models can optimize the parameters of on-chain automated market makers (AMMs) or automatically identify DeFi risks and trigger measures to avoid them. DeFAI can improve the efficiency of DeFi protocols while creating on-chain economic incentives for AI projects. These projects have become a prominent area of development in AI x Crypto.

#### 6. M2M Micropayments and Financial Infrastructure for Agents

The rapid growth of the agent economy has exposed structural shortcomings in existing payment networks. Traditional credit card networks charge a percentage of the transaction amount plus a fixed fee (for example, $0.30 per transaction). This pricing model cannot accommodate frequent settlements of tiny amounts (less than one cent) between autonomous software systems.

Blockchain infrastructure that uses stablecoins is a leading candidate for handling agent payments. Industry reports vary widely in how they measure the volume of on-chain agent payments and annual stablecoin settlements. Treat these figures as estimates tied to specific samples and dates, not as statistics compiled under a uniform regulatory standard. Representative infrastructure projects include:

* **Nevermined**: Payment infrastructure designed for AI agents. It supports instant settlement in cryptocurrency and fiat currency, with native support for protocols such as A2A and MCP. It provides neutral, tamper-resistant usage metering. Each usage record is cryptographically signed at creation, enabling zero-trust reconciliation.
* **Coinbase Agentic Wallets**: Decentralized wallet infrastructure for autonomous agents with native support for the x402 protocol. It allows agents to manage funds, hold identity information, and conduct on-chain transactions without human intervention.
* **Skyfire**: A near-instant USDC payment network designed for developers who need to integrate payments quickly.

In more advanced financial applications, payment orchestration platforms let a human user approve an overall budget once. The underlying network of agents then autonomously allocates micropayments across hundreds of data providers or tool APIs. Emerging applications include extending Net-7 or Net-30 trade credit to creditworthy agents backed by on-chain settlement guarantees, as well as automating commercial negotiations entirely through AI agents.

#### 7. Decentralized Agent Identity and Discovery

Isolated agents cannot form a true agent economy. The industry is exploring an agent identity layer based on W3C Decentralized Identifiers (DIDs) to give each agent end-to-end encrypted communications, persistent proof of identity, and a way to attribute actions to that agent. On top of this layer, agents publish their core capabilities and service endpoints in machine-readable form at well-known locations, enabling dynamic discovery across the network. These “digital institutions” take the form of protocols embedded in the environment where agents interact. They cover registration, recordkeeping for agent behavior, and dispute resolution frameworks based on cryptographic signatures.

### Major Projects and Ecosystems

Rapid growth in this field has given rise to many prominent projects and ecosystems focused on Crypto x AI:
* **Bittensor (TAO)**: A decentralized machine intelligence network with a distinctive consensus mechanism called Proof of Intelligence. Competition among subnets encourages AI models in different specialties to learn from one another and assess quality.
* **ASI Alliance**: In 2024, three established crypto AI projects—Fetch.ai, SingularityNET, and Ocean Protocol—formed the Artificial Superintelligence Alliance to build open source artificial general intelligence (AGI) infrastructure capable of competing with the small group of technology companies that control closed-source systems. The Ocean Protocol Foundation subsequently withdrew from the alliance. Its current members are Fetch.ai, SingularityNET, and CUDOS.
* **Worldcoin**: Led by OpenAI founder Sam Altman, Worldcoin uses a local hardware device called the Orb to scan irises for forgery-proof biometric identification. It aims to answer the question “How can we distinguish humans from AI at low cost worldwide?”

---

### Further Reading

The preceding sections surveyed the convergence of AI and Web3 and highlighted major projects and ecosystems. For a closer look at:

* **Technical details of AI-native execution layers** (Ritual Infernet, Movement MoveVM, COTI confidential computing)
* **On-chain agent identity and payment infrastructure** (ERC-6551 TBA, ERC-8004, the x402 protocol)
* **A comprehensive comparison of decentralized AI network ecosystems** (ASI Alliance, Morpheus, Autonolas, Ora, Allora)
* **DeFAI applications and smart contract security** (AI auditing benchmarks, Forta Network, Web3 agent protection)
* **Emergent behavior and emerging risks** (Terminal of Truths, lessons from Sleeper Agent, DAO governance)

See the advanced section in this chapter, “Integrating Agentic AI and Blockchain: Infrastructure, Autonomous Economies, and Systemic Implications.”
