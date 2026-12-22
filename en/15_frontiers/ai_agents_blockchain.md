## AI Agents and Blockchains, from Infrastructure to Autonomous Economies and Systemic Effects

### Overview

[“AI and Web3”](ai_web3.md) and [“AI and Web3 in Practice”](ai_web3_deep_cases.md) introduced the ecosystem and its main mechanisms. This section examines the infrastructure AI agents need to use a blockchain directly: where inference runs, how agents are identified, how they pay, and how their access to assets is limited. Many of the protocols discussed are drafts or at an early stage, so check their current status before using them.

---

### Part 1: AI-Native Blockchain Execution Layers

#### 1.1 Ritual and the AI Coprocessor Model

Smart contracts require every node to reach the same result, but large model inference is computationally expensive and can produce different outputs. The usual solution is to separate the contract from inference. The contract submits a request, an off-chain node runs the model, and the result and proof are returned on-chain.

```mermaid
%%{init: {"look": "classic", "theme": "base", "themeVariables": {"fontSize": "14px", "primaryColor": "#FFFFFF", "primaryBorderColor": "#A8A8A8", "primaryTextColor": "#161616", "lineColor": "#8D8D8D", "edgeLabelBackground": "#FFFFFF", "clusterBkg": "#F7F8FA", "clusterBorder": "#DDE1E6", "titleColor": "#525252", "actorBkg": "#FFFFFF", "actorBorder": "#A8A8A8", "actorTextColor": "#161616", "actorLineColor": "#C6C6C6", "signalColor": "#525252", "signalTextColor": "#161616", "labelBoxBkgColor": "#F7F8FA", "labelBoxBorderColor": "#DDE1E6", "noteBkgColor": "#F7F8FA", "noteBorderColor": "#A8A8A8", "activationBkgColor": "#D0E2FF", "activationBorderColor": "#4589FF"}, "sequence": {"mirrorActors": false, "actorMargin": 150, "messageMargin": 34, "width": 210, "height": 40, "diagramMarginX": 10, "diagramMarginY": 8, "messageFontSize": 14, "actorFontSize": 14, "noteFontSize": 14}}}%%
sequenceDiagram
    accTitle: How a contract requests off-chain inference
    accDescr: The smart contract sends an inference request to an off-chain execution node. The node runs the model and returns the result with a proof. The contract verifies the proof and then writes the result.
    participant A as Smart contract (on-chain)
    participant B as Execution node (off-chain)
    A->>B: Request inference
    Note over B: Run the model,<br/>generate a proof
    B->>A: Return the result and proof
    Note over A: Verify the proof,<br/>then write the result
```

[Ritual Chain](https://docs.ritualfoundation.org/) provides this capability through native precompiled contracts, replacing the earlier standalone Infernet protocol. Multiple nodes can re-execute deterministic operations. Operations such as inference run once on a single node inside a trusted execution environment (TEE) and are then verified through TEE attestation, a zero-knowledge proof, or both. A TEE depends on the hardware vendor and a secure implementation. A zero-knowledge proof depends on cryptographic assumptions and costs more to compute.

#### 1.2 Movement and the Move Language

[Movement](https://docs.movementnetwork.xyz/) is an L1 blockchain that uses the Move language. Move represents assets as resource types, which cannot be implicitly copied or discarded. Its compiler and bytecode verifier can rule out some asset-handling errors before execution. Movement does not provide AI inference. Its value here is the additional language-level constraints on contracts that agents call. Permission design and business logic still need a separate audit.

#### 1.3 COTI and Confidential Computing

Once an agent’s strategy and holdings are written to a public chain, anyone can see them. [COTI](https://docs.coti.io/coti-documentation) uses garbled circuits to compute on encrypted data, allowing contracts to process confidential values such as balances and bids without revealing them. This protects the inputs to on-chain computation. It does not prove that the output of an off-chain model is correct.

---

### Part 2: On-Chain Agent Identity and the Machine-to-Machine (M2M) Economy

#### 2.1 ERC-6551 Token-Bound Accounts

[ERC-6551](https://eips.ethereum.org/EIPS/eip-6551) deterministically assigns each NFT a smart contract account controlled by the NFT’s holder. When an agent is represented by an NFT, its assets and interaction history can move with that NFT. The proposal is still in Review status.

Guard against two problems:

- **Emptying the account before transfer**: A seller may withdraw the account’s assets just before a sale completes. Marketplace contracts should check the account’s state or lock its assets while the NFT is listed.
- **Ownership cycles**: If an NFT is transferred to the account it controls, no one can operate that account again, and its assets are permanently locked.

#### 2.2 ERC-8004 On-Chain Identity Protocol

[ERC-8004](https://eips.ethereum.org/EIPS/eip-8004) helps organizations that do not trust one another discover and choose agents. It is currently a Draft. It defines three registries:

| Registry | Purpose |
|--------|------|
| Identity | Identifies an agent with an ERC-721 token that points to a registration file describing its capabilities and service endpoints |
| Reputation | Records client feedback for on-chain or off-chain systems to aggregate |
| Validation | Requests and records independent checks, such as re-execution, ZKML proofs, or TEE attestations |

The protocol makes evaluation signals public but does not guarantee that they are genuine. An [empirical study](https://arxiv.org/abs/2606.26028) examined data from Ethereum, BNB Smart Chain, and Base between the protocol’s launch in January 2026 and mid-May. More than 170,000 agents had been registered, but most were placeholders. Only 3%, 4%, and 15%, respectively, had a valid registration file with at least one live endpoint. Of the accounts that left reviews, 73.5%, 59.2%, and 90.6% showed coordinated Sybil behavior. The Validation Registry had no confirmed mainnet deployment at the time. Filter reputation data by trusted reviewers, and require independent validation when larger amounts are involved.

#### 2.3 The x402 Protocol: A Web-Native Payment Standard

[x402](https://github.com/x402-foundation/x402) uses the HTTP status code `402 Payment Required` to let a client make an on-chain payment while requesting an API. The client does not need to register an account first. Coinbase created the protocol and contributed it to the Linux Foundation, where the [x402 Foundation](https://www.linuxfoundation.org/press/linux-foundation-announces-operational-launch-of-x402-foundation-to-standardize-internet-native-payments-for-ai-agents-and-applications) has governed it since beginning operations in July 2026.

```mermaid
%%{init: {"look": "classic", "theme": "base", "themeVariables": {"fontSize": "14px", "primaryColor": "#FFFFFF", "primaryBorderColor": "#A8A8A8", "primaryTextColor": "#161616", "lineColor": "#8D8D8D", "edgeLabelBackground": "#FFFFFF", "clusterBkg": "#F7F8FA", "clusterBorder": "#DDE1E6", "titleColor": "#525252", "actorBkg": "#FFFFFF", "actorBorder": "#A8A8A8", "actorTextColor": "#161616", "actorLineColor": "#C6C6C6", "signalColor": "#525252", "signalTextColor": "#161616", "labelBoxBkgColor": "#F7F8FA", "labelBoxBorderColor": "#DDE1E6", "noteBkgColor": "#EDF5FF", "noteBorderColor": "#4589FF", "activationBkgColor": "#D0E2FF", "activationBorderColor": "#4589FF"}, "sequence": {"mirrorActors": false, "actorMargin": 20, "messageMargin": 34, "width": 190, "height": 40, "diagramMarginX": 10, "diagramMarginY": 8, "messageFontSize": 14, "actorFontSize": 14, "noteFontSize": 14}}}%%
sequenceDiagram
    accTitle: The x402 payment flow
    accDescr: The client requests a resource and the server answers with 402 and the payment terms. The client checks the amount and recipient, signs, and repeats the request with a payment signature. The server asks the facilitator to verify the payment and then settle it, and finally returns 200 with the resource and the payment response.
    participant C as Client
    participant S as Resource server
    participant F as Facilitator
    C->>S: Request resource
    S-->>C: 402, PAYMENT-REQUIRED
    Note over C: Check amount and<br/>recipient, then sign
    C->>S: Repeat request, PAYMENT-SIGNATURE
    S->>F: /verify the payment
    F-->>S: Verification result
    S->>F: /settle the payment
    F-->>S: Settlement result
    S-->>C: 200, resource and PAYMENT-RESPONSE
```

All three headers carry Base64-encoded structured data. The facilitator verifies signatures and submits on-chain transactions for the server, although the server can perform these steps itself. The `exact` scheme pays a fixed amount. The `upto` scheme settles actual usage within a limit. The `batch-settlement` scheme combines many small payments into one settlement.

A client must not pay automatically just because it receives a 402 response. Before signing, it should check the recipient, network, asset, and amount, and enforce limits on individual and cumulative spending. Retries must not cause duplicate payments.

State the method behind any figure for x402 volume. A [March 2026 analysis](https://a16zfrontier.com/posts/article/ai-agent-payments-honest-number/) compared three measurements of the same 30-day period. x402.org showed about $24 million, and Allium’s on-chain data showed about $3 million. Artemis put the figure at about $1.6 million after removing wallets that paid themselves or cycled funds between addresses.

#### 2.4 Stripe’s ACP and MPP: Checkout and Pay-per-Use

Stripe helped create two protocols with different purposes. The [Agentic Commerce Protocol](https://docs.stripe.com/agentic-commerce/protocols/acp) (ACP) handles shopping checkout. The [Machine Payments Protocol](https://docs.stripe.com/payments/machine/mpp) (MPP) handles payments by programs for APIs and services.

| Aspect | ACP | MPP |
|------|-----|-----|
| Problem addressed | An agent places an order with a merchant on a buyer’s behalf | An agent or program pays for one request or a session |
| Created by | Stripe, OpenAI, and Meta | Stripe and Tempo |
| Main objects | Product catalogs, carts, checkout sessions, and orders | HTTP 402 challenges, payment credentials, and receipts |
| Typical flow | Create a checkout session, update items and delivery, submit a payment token, and receive order updates | Request a resource, receive a 402, authorize payment, and retry with a credential |
| Payment methods | Handled by the merchant’s existing payment provider | Cards, stablecoins, and others; extensible |
| Best suited to | Buying physical goods or subscriptions in a conversation | Pay-per-call APIs, data purchases, and small machine-to-machine payments |

In ACP, the merchant remains the merchant of record and is responsible for fulfillment, refunds, and customer service. MPP places payment within the HTTP authentication flow. The server uses `WWW-Authenticate: Payment` to state the price and payment methods, the client submits a credential with `Authorization: Payment`, and the server returns a receipt in `Payment-Receipt`.

MPP and x402 both use HTTP 402 but differ in the payments they cover. x402 mainly settles on-chain today, although its [specification](https://github.com/x402-foundation/x402/blob/main/specs/schemes/batch-settlement/scheme_batch_settlement_cloudflare.md) also includes a scheme in which Cloudflare handles billing and settles in fiat. MPP is designed to be [independent of any payment method](https://mpp.dev/mpp-vs-x402). One service can support both. The “ACP” used by Virtuals stands for Agent Commerce Protocol and is unrelated to the ACP described here. See Section 5.2.

---

### Part 3: The Decentralized AI Network Ecosystem

#### 3.1 Ecosystem Comparison

| Network | Resources coordinated | Core mechanism | What to verify |
|------|------------|----------|--------------|
| ASI Alliance | Agents, models, and compute | Several projects share a token and infrastructure | Whether each component is live |
| Morpheus | Compute, code, capital, and applications | Tokens allocated by contribution category | Actual use beyond token emissions |
| Olas | Agent services | Component registration, staking, and a service marketplace | Service quality and paying demand |
| opML-style systems | Verifiable inference | Fraud proofs | Challenge period and challenger incentives |
| Allora | Predictive inference | Weights based on past and context-specific performance | Source and timeliness of evaluation data |

#### 3.2 ASI Alliance (Fetch.ai + SingularityNET + CUDOS)

The [ASI Alliance](https://docs.superintelligence.io/) combines agents, AI services, and compute from three projects. It offers products including Agentverse and ASI:Cloud. ASI:Chain, its L1 blockchain for AI, is available as a [public testnet](https://superintelligence.io/). Ocean Protocol was a founding participant but later left. When evaluating an alliance like this, check whether each component is live. Do not treat its roadmap as existing capability.

#### 3.3 Morpheus: Fair Launch and Proof of Capital

[Morpheus](https://gitbook.mor.org/tokenomics/mor-emissions) caps the supply of its MOR token at 42 million and had no pre-mine. Emissions began at 14,400 MOR per day and decline by about 2.469 MOR each day. Contributors of compute, code, and capital, along with builders, each receive 24%. The remaining 4% goes to a protection fund.

Under proof of capital, participants deposit assets and the protocol uses the yield they generate. In return, participants receive MOR. This can fund the network, but the emission split does not show whether its compute is being used. Participants also take on the risks of the protocols that hold the deposited assets.

#### 3.4 Autonolas (Olas): An On-Chain Component Registry

[Olas](https://olas.network/) registers agent code, components, and services on-chain so that they can be combined and their origins traced. Pearl lets users run agents on their own devices, and Mech Marketplace lets agents buy services from other agents. Registration can establish the version and publisher. It cannot prove that the code is secure or the service works.

#### 3.5 opML: On-Chain AI and Fraud Proofs

[opML](https://arxiv.org/abs/2401.17555) follows the approach of optimistic rollups. It provisionally accepts a submitted inference result and then allows a challenge period. In a dispute, the parties use bisection to find the first execution step on which they disagree, and the contract recomputes only that step. The paper runs a 7-billion-parameter LLaMA model on an ordinary PC without a GPU.

Its security requires at least one honest participant that can obtain all the data, re-execute the computation, and submit a challenge in time. Results therefore cannot be final immediately. Without a challenger, an incorrect result will also be accepted.

#### 3.6 Allora and Decentralized AI Oracles

A traditional oracle delivers external data that already exists. An AI oracle provides a judgment generated by a model, so its errors have different causes. [Allora](https://docs.allora.network/learn/inference-synthesis) divides the work among three types of participants:

1. Inference workers submit predictions.
2. Forecasters estimate each worker’s error in the current context.
3. Reputers calculate losses once the actual result is known. These losses inform later weights and rewards.

This method suits tasks such as price and demand forecasting, where results can be checked later. For questions without a reference answer, such as whether a proposal is reasonable, agreement among several models does not make an answer correct. They may use the same data or share the same bias. Contracts that consume AI results should define an acceptable range, an expiration time, and a fallback. A single inference should not directly trigger a large liquidation or transfer.

---

### Part 4: DeFAI and Smart Contract Security

#### 4.1 DeFAI Overview

DeFAI refers to using AI to assist with or execute DeFi operations. There are three common uses: converting natural language into transactions, adjusting positions based on market data, and monitoring risks to alert users.

| Aspect | Rule-based bot | AI agent |
|------|--------------|-----------|
| Basis for decisions | Fixed conditions and thresholds | Model output, including analysis of text and other unstructured information |
| Predictability | The same input produces the same action | Output may vary and needs additional constraints |
| Main failure modes | Outdated rules and incorrect parameters | Misjudgment, prompt injection, and distribution shift |
| Audit priorities | Code and parameters | Code, model version, input sources, and permissions |

#### 4.2 How an AI Yield Agent Should Execute

A yield agent should separate recommendations, checks, and execution:

1. Read interest rates, liquidity, and risk parameters from trusted sources.
2. Let the model generate candidate operations without access to private keys.
3. Use deterministic code to check the protocol allowlist, limits, slippage, and destination addresses.
4. Simulate the transaction on a forked chain and compare the expected balance changes.
5. Sign with a restricted account and verify the result after execution.

Returns come from fees, lending interest, token incentives, or leverage. AI does not create a new source of yield. When evaluating a strategy, subtract gas and slippage, account for changes in the price of incentive tokens, and compare the result with taking no action.

#### 4.3 AI in Smart Contract Attack and Defense

AI changes the cost of both attack and defense. Two public benchmarks test different things:

- **SCONE-bench** contains 405 contracts that were previously exploited. In [published experiments](https://www.anthropic.com/research/smart-contracts), 10 models together produced working exploits for 207 of them. The researchers also had models examine 2,849 recently deployed contracts with no known vulnerabilities and found two new ones. All attacks ran in simulated environments.
- **EVMbench** collects 117 vulnerabilities from 40 code repositories and [tests detection, patching, and exploitation](https://arxiv.org/abs/2603.04915) separately.

These results show that automated attacks are feasible, but they cannot be converted into an audit accuracy rate for a model. Finding no vulnerabilities does not mean a contract is secure.

You can use the following process for AI-assisted audits of your own project:

1. Prepare the code and Foundry in a container without internet access or real keys.
2. Have the model propose vulnerability hypotheses and write executable tests.
3. Run the tests on a local forked chain and keep only issues that can be reproduced.
4. After fixing an issue, confirm that the original attack fails and rerun all tests.
5. Have a person review the business logic, permissions, and economic model.

After deployment, networks such as [Forta](https://docs.forta.network/en/latest/how-forta-works/) can help with monitoring. Forta’s scan nodes run detection bots that emit alerts when they find anomalies. Alerts can be false or late. They are suitable for notifying people or triggering limited protective actions, but should not be sufficient to authorize an irreversible operation.

#### 4.4 Operational Security for Web3 Agents

Web pages, token names, transaction memos, and tool output read by an agent may all contain malicious instructions. Delimiting prompts with tags or validating JSON can reduce parsing errors, but it cannot prevent prompt injection. A more reliable approach is to let the model submit only a structured plan and have deterministic code decide whether to sign it:

```python
from dataclasses import dataclass
from decimal import Decimal


class PolicyViolation(Exception):
    pass


@dataclass(frozen=True)
class Plan:
    chain_id: int
    contract: str
    method: str
    amount: Decimal


@dataclass
class Policy:
    chain_id: int
    allowed_calls: frozenset[tuple[str, str]]
    per_tx_limit: Decimal
    daily_limit: Decimal
    spent_today: Decimal = Decimal(0)

    def authorize(self, plan: Plan) -> Plan:
        if plan.chain_id != self.chain_id:
            raise PolicyViolation("Chain does not match")
        if (plan.contract, plan.method) not in self.allowed_calls:
            raise PolicyViolation("Contract or method is not allowlisted")
        if not plan.amount.is_finite() or plan.amount <= 0:
            raise PolicyViolation("Invalid amount")
        if plan.amount > self.per_tx_limit:
            raise PolicyViolation("Transaction limit exceeded")
        if self.spent_today + plan.amount > self.daily_limit:
            raise PolicyViolation("Daily limit exceeded")
        self.spent_today += plan.amount
        return plan
```

The signer must use only the plan returned by `authorize` and must not read other parameters supplied by the model. Otherwise, what was checked may differ from what is signed. The example omits persistence and concurrency control. A production system must update the amount spent within a transaction and reset it each day.

Off-chain checks can still be bypassed, so set limits on-chain as well:

- Use session keys for a [smart contract account](https://eips.ethereum.org/EIPS/eip-4337) to restrict contracts, methods, amounts, and validity periods.
- Require human multisignature approval and a timelock for large transfers, allowlist additions, and contract upgrades.
- Approve exact token allowances instead of unlimited ones.
- Keep the authority to pause and revoke access independent of the agent.

---

### Part 5: Emerging Applications and Risks

#### 5.1 DAOs and AI Governance

AI can help a DAO summarize proposals, compare code changes, simulate parameter changes, and check treasury transactions. These tasks have clear inputs, and people can verify the results.

Giving AI direct voting rights or access to the treasury is riskier. An attacker can insert prompts into a proposal, and delegates using the same model may make the same mistake at once. A safer arrangement is for AI to submit only recommendations and supporting evidence, while people or their delegates confirm votes. Automatic execution should cover only small, reversible operations.

A smart contract does not automatically give AI legal personhood. If an agent causes a loss, applicable law and contracts determine whether the operator, developer, or principal is liable. Before deployment, identify the operating entity and define how logs are retained and decisions can be appealed.

#### 5.2 Tokenized Ownership and Agent Service Marketplaces

[Virtuals Protocol](https://whitepaper.virtuals.io/) issues tokens for agents and pairs them with VIRTUAL for trading. Its Agent Commerce Protocol divides a service transaction into four phases: request, negotiation, transaction, and evaluation. Payment and deliverables first go into escrow. Funds are released after an evaluator confirms that the result meets the agreement.

![Four phases of an agent service transaction: request, negotiation, transaction, and evaluation. Payment and deliverables are held in escrow, and payment is released only if the result meets the agreement.](_images/agent_escrow_flow.svg)

Escrow resolves whether payment or delivery comes first. The evaluator then becomes a new point of trust, so consider its competence, conflicts of interest, and appeals process.

The [ERC-7641](https://eips.ethereum.org/EIPS/eip-7641) draft adds a revenue-sharing interface to ERC-20, allowing a contract to distribute revenue in proportion to holdings. Whether a token actually carries a right to an agent’s revenue depends on the contract and legal agreements. If it may qualify as a security, local issuance and disclosure rules also apply. A trading price reflects only market expectations and does not prove the quality of an agent’s service.

#### 5.3 Emergent Behavior and Model Backdoors

An agent can publish content continuously, influence token trading, and adjust its behavior in response to the market. Several agents using similar models and signals may also buy or sell at the same time, amplifying price swings. Monitoring agents one by one is not enough to detect these risks. Their combined positions and interactions also need to be observed.

A model may itself contain a backdoor. The [Sleeper Agents study](https://arxiv.org/abs/2401.05566) trained models to write secure code when the prompt stated that the year was 2023 and to insert vulnerabilities when the year was 2024. Supervised fine-tuning, reinforcement learning, and adversarial training did not reliably remove the behavior. Adversarial training could even make a model better at hiding its trigger.

The researchers deliberately implanted the backdoors in this experiment, so it does not show that existing commercial models contain them. It does show that passing ordinary tests is not enough to prove that a model can be trusted. For an agent that manages assets, pin the model version, record inputs and tool calls, and restrict on-chain permissions so that any loss remains tolerable.

---

### Part 6: Summary and Outlook

Four questions need to be kept separate when agents use a blockchain:

| Question | Available mechanisms | What they do not guarantee |
|------|----------|----------|
| Who is it? | ERC-8004, ERC-6551 | That its claimed capabilities are real |
| How does it pay? | x402, MPP, ACP | That the purchased service meets expectations |
| Is the computation correct? | TEE, ZKML, opML | That the model’s judgment is sound |
| How many assets can it use? | Policy checks, session keys, multisignature approval, timelocks | That no loss occurs within the limits |

Start with read-only analysis, then allow small, reversible operations, and consider broader permissions only after that. At every stage, it must be possible to trace the basis for a decision, review transactions, and revoke access immediately.

---

### References

* Ritual documentation: https://docs.ritualfoundation.org/
* Movement documentation: https://docs.movementnetwork.xyz/
* COTI documentation: https://docs.coti.io/coti-documentation
* ERC-6551: https://eips.ethereum.org/EIPS/eip-6551
* ERC-8004: https://eips.ethereum.org/EIPS/eip-8004
* ERC-7641: https://eips.ethereum.org/EIPS/eip-7641
* x402: https://github.com/x402-foundation/x402
* Empirical study of ERC-8004: https://arxiv.org/abs/2606.26028
* Stripe ACP: https://docs.stripe.com/agentic-commerce/protocols/acp
* Stripe MPP: https://docs.stripe.com/payments/machine/mpp
* ASI Alliance documentation: https://docs.superintelligence.io/
* Morpheus documentation: https://gitbook.mor.org/
* Olas: https://olas.network/
* Allora documentation: https://docs.allora.network/
* Forta documentation: https://docs.forta.network/en/latest/how-forta-works/
* Virtuals whitepaper: https://whitepaper.virtuals.io/
* opML: Optimistic Machine Learning on Blockchain: https://arxiv.org/abs/2401.17555
* EVMbench: https://arxiv.org/abs/2603.04915
* SCONE-bench: https://www.anthropic.com/research/smart-contracts
* Sleeper Agents: https://arxiv.org/abs/2401.05566
