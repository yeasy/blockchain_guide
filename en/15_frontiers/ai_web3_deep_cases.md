## AI and Web3 in Practice

Building on [“The Convergence of AI and Web3,”](ai_web3.md) this section uses four cases to show how work can be divided between on-chain and off-chain systems. Bittensor uses token incentives for off-chain model services. ZKML verifies off-chain inference on-chain. AI agents manage liquidity positions on decentralized exchanges (DEXs). Gensyn verifies outsourced machine learning computation. Prices, market capitalizations, and yields change quickly and say little about whether a mechanism works, so they are omitted here. All worked examples are hypothetical and include formulas you can apply to your own data.

---

### Part 1: An In-Depth Look at the Bittensor Ecosystem

#### 1.1 Project Overview and Unique Value Proposition

Bittensor divides AI services into independent subnets. Each subnet defines its own tasks and scoring methods. Work such as model inference and data processing takes place off-chain. The chain records only participants, stake, scores, and rewards. The [official network documentation](https://www.bittensor.com/docs/concepts/network) defines three roles:

| Role | Work | Basis for earnings |
|------|------|----------|
| Subnet owner | Writes the incentive rules and maintains subnet parameters | A fixed share of the subnet’s emissions |
| Miner | Provides inference, data, or compute as the subnet requires | Scores assigned by validators |
| Validator | Sends tasks to miners, evaluates the results, and submits weights | Stake and how closely its scores match consensus |

Two different kinds of consensus are involved. The underlying Subtensor chain produces blocks and currently [uses proof of authority (PoA)](https://www.bittensor.com/docs/concepts/chain-consensus). Yuma Consensus converts validators’ scores into rewards for miners. The first decides whether a transaction is included on-chain, and the second decides how rewards are distributed.

#### 1.2 Subnet Architecture and Token Economics

```mermaid
graph LR
    V["Validators<br/>send tasks and score results"] -->|Tasks| M["Miners<br/>work off-chain"]
    M -->|Results| V
    V -->|Submit weights| Y["Yuma Consensus<br/>clips outliers"]
    Y -->|Settles every tempo| R["Subnet token rewards"]
    R --> M
    R --> V
```

Yuma Consensus settles once per period, called a tempo. The default is 360 blocks, or about 72 minutes. For each miner, the chain finds the highest score supported by roughly half of the stake, clips any higher score to that level, and then calculates a stake-weighted total:

$$
\bar{w}_{ij}=\min(w_{ij},c_j),\qquad r_j=\sum_i s_i\bar{w}_{ij}
$$

Here, $s_i$ is validator $i$’s share of the stake, $w_{ij}$ is the weight it assigns to miner $j$, and $c_j$ is the consensus weight. Suppose three validators hold 0.45, 0.35, and 0.20 of the stake and score miners A and B as follows:

| Validator | Stake share | Weight for A | Weight for B | Clipped weight for B |
|--------|----------|-------------|-------------|-------------------|
| V1 | 0.45 | 0.6 | 0.4 | 0.4 |
| V2 | 0.35 | 0.5 | 0.5 | 0.5 |
| V3 | 0.20 | 0 | 1.0 | 0.5 |

The consensus weight for B is 0.5. V3’s score of 1.0 is clipped, reducing its contribution to B from 0.20 to 0.10. Clipping limits the ability of a minority of the stake to inflate a miner’s score, but it does not help if validators holding more than half of the stake collude.

The token economy has two layers:

- **TAO**: Supply is capped at 21 million, and [halvings are triggered by cumulative issuance](https://www.bittensor.com/docs/concepts/emissions). Since the first halving in December 2025, 0.5 TAO has been issued per block.
- **Subnet tokens (alpha)**: Each subnet has its own token and a TAO/alpha liquidity pool. New emissions are allocated mainly according to the smoothed price of each subnet’s token. Within a subnet, the default split is 18% to the owner, 41% to miners, and 41% to validators and their stakers.

The [lock cost](https://www.bittensor.com/docs/tx/register-subnet) for registering a subnet varies with demand. It doubles after each registration and then gradually declines. The TAO goes into the new subnet’s liquidity pool and is not refunded.

#### 1.3 Designing an Inference Subnet

For large language model inference, the hard part is making high scores reflect real quality. A design must answer at least four questions:

1. **Can the tasks be predicted?** Miners can cache answers to fixed questions. Validators should mix in new questions and keep miners from identifying which requests are used for scoring.
2. **How is quality measured?** Tasks with reference answers can be checked directly. Open-ended responses require a judge model, whose preferences miners may learn to exploit.
3. **Can miners copy one another?** The subnet can compare response similarity and arrival times, or require miners to submit a hash before revealing their results.
4. **Are validators doing their work?** A validator that copies others’ weights can still land close to consensus. Delayed weight disclosure or a commitment scheme is needed.

Stake concentration also affects the outcome. An [empirical study of 64 subnets](https://arxiv.org/abs/2507.02951) found that stake and rewards were highly concentrated and that rewards were driven mainly by stake, not quality. When evaluating a subnet, examine its scoring code, stake distribution, and token liquidity together. Its share of emissions is not enough.

---

### Part 2: ZKML and On-Chain AI Model Verification

#### 2.1 Introduction to ZKML and Its Technical Challenges

Zero-knowledge machine learning (ZKML) converts model inference into constraints that can be proved, such as an arithmetic circuit. A prover performs the computation and generates a proof off-chain, and a contract verifies only the proof.

```mermaid
graph LR
    A["Model and input"] --> B["Quantize and compile to a circuit"]
    B --> C["Run inference and generate a proof off-chain"]
    C --> D["Contract verifies the proof"]
    D --> E["Use the inference result"]
```

The proof can show that a committed model produced a given output from a given input. It cannot show that the model is accurate, the input is truthful, or the training data complies with applicable rules. There are three main engineering challenges. Floating-point operations must be quantized into finite field operations, which may reduce accuracy. Nonlinear operations such as Softmax and ReLU require many constraints. Generating a proof takes far more time and memory than running inference directly.

#### 2.2 Published Proof Scales

| Project or paper | Published result | Notes |
|------------|----------|------|
| [Kang et al., 2022](https://arxiv.org/abs/2210.08674) | A ZK-SNARK for an ImageNet-scale model with 79% top-5 accuracy | Image classification |
| [zkLLM, 2024](https://arxiv.org/abs/2404.16109) | A proof for a 13-billion-parameter model in under 15 minutes, with a proof smaller than 200 kB | GPU-accelerated |
| [DeepProve](https://github.com/Lagrange-Labs/deep-prove) | GPT-2 with 512 tokens: 7.6 minutes to prove, 1.3 seconds to verify | Server with 24 cores and 504 GB of memory |

These results use different hardware, models, and proof systems, so they cannot be ranked directly. They show that large model inference can be proved, but latency and hardware costs remain unsuitable for most real-time applications.

#### 2.3 Tools and Curve Security

[EZKL](https://github.com/zkonduit/ezkl) compiles ONNX models into Halo2 circuits and is useful for learning the complete workflow. Its maintainers have marked the public version as deprecated because it depends on the BN254 curve.

In a [security warning](https://blog.ethereum.org/2026/12/06/bn254-security-warning), the Ethereum Foundation said that BN254 should be treated as insecure, including against non-quantum attackers. Rollups, bridges, and applications that use BN254 proofs should re-examine their defense in depth. Ethereum L1 and ordinary wallets are not at risk. Many EVM verifiers rely on the BN254 precompiles, so when choosing a ZKML framework, first check which curve its proof system uses and which verifier is ultimately deployed on-chain. Ethereum’s [EIP-2537](https://eips.ethereum.org/EIPS/eip-2537) provides precompiles for BLS12-381, which offers stronger security. Switching curves still requires new circuits, parameters, and verifier contracts.

#### 2.4 When ZKML Fits

ZKML suits smaller models whose individual results are valuable enough to justify waiting for a proof. For example, a confidential model could produce a credit score, and a contract could then apply lending limits. If participants can wait through a challenge period, [opML](https://arxiv.org/abs/2401.17555) uses fraud proofs in place of validity proofs and has lower computational overhead. If they can trust the hardware vendor, a trusted execution environment (TEE) offers lower latency.

---

### Part 3: Automated Market Making with AI Agents and DeFi

#### 3.1 The Problem

In [concentrated liquidity](https://developers.uniswap.org/docs/get-started/concepts/liquidity-providers/concentrated-liquidity) protocols such as Uniswap v3, liquidity providers (LPs) choose their own price ranges. A narrower range uses capital more efficiently. Once the price leaves the range, however, the position consists of only one asset and stops earning fees. The agent must decide how wide the range should be and when to adjust it.

#### 3.2 Decision and Execution Architecture

```mermaid
graph TD
    A["Prices, volatility, pool liquidity"] --> B["Model forecasts<br/>volatility and volume"]
    B --> C["Optimizer<br/>evaluates candidate ranges"]
    C --> D{"Expected added return<br/>exceeds adjustment cost?"}
    D -->|No| E["Keep the position"]
    D -->|Yes| F["Policy contract checks<br/>slippage, limits, frequency"]
    F -->|Pass| G["Withdraw and redeploy liquidity"]
    F -->|Reject| E
```

The model only makes recommendations. A policy contract limits what it can do with the funds. The contract should restrict the pools, maximum slippage, amount per operation, and adjustment frequency, and it should let a person pause the strategy. Losses then remain bounded even if the model is wrong or its inputs are manipulated.

#### 3.3 Calculating Returns

For a full-range constant product pool, [impermanent loss](https://developers.uniswap.org/docs/protocols/v2/concepts/understanding-returns) is:

$$
IL(r)=\frac{2\sqrt{r}}{1+r}-1
$$

Here, $r$ is the ratio of the ending price to the starting price. If the price rises by 20%, $r=1.2$ and $IL\approx-0.41\%$. If it doubles, the loss is about $-5.72\%$. Concentrated liquidity magnifies losses within the range, so calculate them for the actual range.

An automatic rebalance is worthwhile only if:

$$
\Delta F > \Delta L + G + S
$$

$\Delta F$ is the expected increase in fees after rebalancing, $\Delta L$ is the expected increase in impermanent loss, $G$ is the gas cost, and $S$ is slippage and swap fees. Frequent rebalancing turns unrealized impermanent loss into realized loss, so the number of adjustments does not by itself show that a strategy is better.

#### 3.4 Testing a Strategy

- Compare it with at least three baselines: holding the assets, providing full-range liquidity, and using a fixed-width range adjusted on a schedule.
- Use rolling training and test sets in chronological order. Do not shuffle the price series at random.
- Include gas, slippage, queueing delays, and failed transactions in the backtest, and report extreme market conditions separately.
- Start with a small amount of capital. Increase it only after measuring how live results differ from the backtest.

---

### Part 4: Decentralized AI Training - The Gensyn Case Study

#### 4.1 Problem and Solution

When training or inference is assigned to an unknown node, the first question is whether the node actually completed the computation. Recomputing everything doubles the cost. Comparing results directly creates another problem: GPUs may perform floating-point operations in different orders, so even honest nodes can produce different outputs.

#### 4.2 Gensyn’s Approach to Verification

The Gensyn team’s [Verde paper](https://arxiv.org/abs/2502.19405) uses refereed delegation. The same task goes to several compute providers, and the client obtains the correct result as long as at least one is honest.

1. Several compute providers run the same program and submit their results.
2. Matching results are accepted. If they differ, an arbitration protocol locates the first operation on which the providers disagree.
3. The referee recomputes only that step and determines which provider is wrong.

This process requires honest nodes to produce bitwise-identical results. For this purpose, the paper introduces the RepOps library, which fixes the order of floating-point operations to eliminate hardware differences.

#### 4.3 Current Status and Cost Limits

The developer tools currently maintained in the [Gensyn documentation](https://docs.gensyn.ai/) include the Reproducible Execution Environment (REE), the AXL peer-to-peer communication layer, and a software kit for Delphi, an information markets platform. Delphi is live on mainnet and is the project’s current focus. [RL Swarm, the collaborative training program on the earlier testnet, has been paused](https://docs.gensyn.ai/testnet), and no official swarms are running. Gensyn is therefore useful today for reproducible inference and verification research, but it is not a decentralized training cluster available for rent on demand.

An REE [receipt](https://docs.gensyn.ai/tech/ree/receipts) records hashes of the model, prompt, configuration, and output. It can show that a computation is reproducible. It cannot show that the prompt is factual or the model’s answer is correct.

Compare decentralized training with cloud services by total cost:

$$
C=k\cdot N\cdot h\cdot p + C_{net}+C_{verify}
$$

$N$ is the number of nodes, $h$ is the compute time per node, $p$ is the unit price, and $k$ is the number of redundant executions. The last two terms are the communication and arbitration costs. Suppose the unit price is 40% lower than a cloud service’s but every task must run twice. Compute alone then costs $2\times0.6=1.2$ times as much as the cloud service, before communication costs.

---

### Part 5: Cross-Project Comparison and Lessons

#### 5.1 Comparing Verification Methods

| Case | Off-chain work | On-chain work | Source of trust | Main weakness |
|------|----------|----------|----------|----------|
| Bittensor | Task execution and scoring | Weights, stake, and rewards | Stake-weighted majority scoring | Concentrated stake and gaming of scores |
| ZKML | Inference and proof generation | Proof verification | Cryptographic assumptions | High proving cost and dependence on curve security |
| AI market making | Forecasting and range optimization | Positions and policy limits | Contract rules | Model failure and market risk |
| Gensyn/Verde | Repeated computation by several parties | Can record commitments and rulings | At least one honest party | Cost of redundancy and the need for reproducibility |

#### 5.2 Key Lessons

- **Decide what needs to be verified.** Whether a computation is correct, whether its result is good, and whether it produces a return are three different questions. A proof system answers only the first.
- **Incentives reward only behavior that can be measured.** If the scoring rules have loopholes, participants will optimize their scores instead of the service.
- **Assess demand without token subsidies.** Emission rewards are not customer payments. Measure token incentives and external revenue separately.
- **Put permissions in the contract.** Model output is uncertain. Deterministic code should enforce limits, allowlists, and pause rules.

---

### Conclusion

All four cases keep computation off-chain and put commitments, rules, and settlement on-chain. They differ in how they check off-chain results. First identify the assurance you need, then compare the costs of scoring, validity proofs, fraud proofs, and repeated execution. If a single trusted provider already meets the need, there is no reason to add a token or on-chain verification.
