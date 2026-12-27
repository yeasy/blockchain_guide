## DeFi Protocols and Applications

**Decentralized finance (DeFi)** uses smart contracts to provide trading, lending, stablecoin issuance, derivatives, and insurance. Users can interact directly with on-chain protocols. The security and availability of these services still depend on interfaces, oracles, bridges, liquidation bots, multisignature wallets, and centralized infrastructure.

> **Note on data**: Total value locked (TVL), trading volume, annual percentage yield (APY), and stablecoin supply can change rapidly as asset prices fluctuate, assets move between chains, and measurement methods change. This section covers classifications and mechanisms only. For live data, see DefiLlama’s dashboards for [protocol rankings](https://defillama.com/protocols), [DEX trading volume](https://defillama.com/dexs), [yield pools](https://defillama.com/yields), and [stablecoins](https://defillama.com/stablecoins). For protocol classifications, consult official project documentation. For example, [Aave’s official documentation](https://aave.com/help/aave-101) defines Aave Protocol as a decentralized, noncustodial liquidity protocol, so it is neither a DEX nor a yield aggregator.

### 1. Decentralized Exchanges (DEXs)

A decentralized exchange (DEX) lets users swap tokens on-chain while retaining custody of their funds until settlement. On a centralized exchange such as Binance, users typically deposit assets with the operator before trading.

#### Comparing DEXs

Rankings vary with the metric, time window, and network. Common measures include 24-hour or seven-day volume, total value locked (TVL), and fees. [DefiLlama DEX Volume](https://defillama.com/dexs) provides current figures by chain and exchange.

| Protocol/Category | Primary Function | Notes |
|----------|---------|------|
| Uniswap | Spot DEX / AMM | A general-purpose token swap protocol deployed on multiple chains. |
| Curve | AMM for stablecoins and similar assets | Commonly used to swap assets that trade at similar prices, such as stablecoins and staking derivatives. |
| PancakeSwap, Raydium, Orca, and others | Multichain or ecosystem-specific DEXs | Trading volume depends on activity on the underlying chains, incentives, and the mix of assets. |
| dYdX, Hyperliquid, and others | Derivatives / perpetual futures trading | Risks, margin requirements, and liquidation mechanisms differ from those of spot AMMs. |

#### Core Mechanism: Automated Market Makers (AMMs)

An order book matches buyers with sellers. In the **automated market maker (AMM)** model used by exchanges such as Uniswap, traders exchange tokens with a liquidity pool at prices set by a formula.

*   **Liquidity pool**: Users known as liquidity providers (LPs) deposit two tokens, such as ETH and USDC, into a smart contract in a specified ratio to form a pool.
*   **Constant product formula.** In a simple pool, `x * y = k`, where `x` and `y` are the reserves of ETH and USDC. A trader buying ETH reduces `x` and increases `y`. The price of ETH rises while the product of the reserves stays constant, ignoring fees and rounding.
*   **Concentrated liquidity (Uniswap v3).** LPs choose the price range in which their liquidity is available. This improves capital efficiency while the market price stays in range. Once the price leaves the range, the position stops earning fees.
*   **Hooks (Uniswap v4)**: On 2025-01-31, the [Uniswap Foundation](https://www.uniswapfoundation.org/blog/uniswap-v4-supercharging-defi-across-chains) announced the launch of Uniswap v4 on 12 chains. v4 Hooks allow developers to add custom logic to pools, swaps, fees, and LP positions. The security and compliance of each Hook depend on its implementation. Its risk profile cannot be assumed to match that of the core Uniswap protocol.

#### Maximal Extractable Value (MEV)

**Maximal extractable value (MEV)**, originally called *miner extractable value*, is the additional value available from including, excluding, or reordering transactions in a block. Miners, validators, block builders, and the searchers who pay them can all watch pending transactions in the mempool and profit from them.

Estimates differ because some measure searcher profits and others measure validator revenue. Coverage may also be limited to particular chains or relays. When comparing dashboards from Flashbots, EigenPhi, or Dune, check what each one measures.

*   **Front-running**: Someone spots a profitable pending transaction, such as a large Uniswap swap that will drive up the price, and gets their own buy order executed first.
*   **Sandwich attack**: An attacker inserts one transaction before the target transaction and another after it. For example, the attacker buys before a user’s swap and sells afterward, forcing the user to incur greater slippage.
*   **Risks and countermeasures**: MEV is a hidden cost for DeFi users. Users can reduce the likelihood of sandwich attacks with tools such as batch auctions, intent-based trading, private transaction pools, or limit orders. These tools cannot eliminate all execution risk.
*   **Risks under proof of stake**: Since Ethereum’s transition from proof of work (PoW) to proof of stake (PoS), validators and block builders have participated in transaction ordering. The distribution of MEV revenue may create pressure toward centralization. The specific risks depend on validator concentration, the market for block builders, and protocol-level mitigations.

### 2. Decentralized Lending

Lending protocols such as **Aave** and **Compound** allow users to deposit assets to earn interest or borrow against collateral worth more than the loan.

#### Comparing Metrics Across Protocols

Key lending protocol metrics include total assets supplied, total assets borrowed, utilization, collateral risk parameters, and liquidation thresholds. These metrics vary by asset and chain. A single “average interest rate” cannot adequately represent an entire protocol.

| Protocol | Classification | How to Interpret the Data |
|-----|------|---------------|
| Aave | Lending / noncustodial liquidity protocol | In v3, check supply rates, borrowing rates, and collateral parameters for individual markets, such as USDC on Ethereum or WETH on Arbitrum. [v4](https://aave.com/blog/aave-v4-live-ethereum), launched on Ethereum mainnet on 2026-03-30, pools liquidity in Hubs, while each Spoke sets its own collateral and liquidation rules. |
| Compound v3 | Lending protocol | Each Comet market has its own base asset, collateral assets, and liquidation parameters. |
| Lido | Liquid staking | Most TVL comes from staked ETH. It should not be compared directly with total borrowing on lending protocols. |
| Curve | DEX / stable asset AMM | Can generate yield for LPs but is not a lending protocol. |

*   **Overcollateralization**: Because off-chain credit data is generally unavailable, DeFi lending protocols typically require collateral worth more than the amount borrowed. For example, a user might post $150 worth of ETH to borrow $100 worth of USDC.
*   **Liquidation**: When the price of collateral falls and the position reaches the liquidation threshold, a liquidator can repay some or all of the debt on the borrower’s behalf and receive the corresponding collateral at a discount. Liquidation reduces the risk of bad debt, but losses can still occur during extreme market moves, oracle failures, or liquidity shortages.
*   **Flash loans**: Developers can borrow without collateral and repay the principal and fees within **a single transaction**. If the loan remains unpaid at the end of the transaction, the entire transaction reverts. Flash loans support arbitrage, liquidation, and rebalancing. They also amplify attacks that exploit flaws in oracles, governance mechanisms, or contracts.

### 3. Stablecoins and Minting Protocols

Most cryptocurrencies are too volatile to be convenient for payments and accounting. Stablecoins address this problem.

#### Major Stablecoin Categories

The table illustrates stablecoin types only. It provides neither rankings nor investment guidance.

| Stablecoin | Type | What to Examine |
|-------|------|---------|
| USDT, USDC | Backed by fiat reserves | Examine the issuer, reserve assets, redemption eligibility, audit or attestation reports, and jurisdiction. |
| DAI, USDS | Backed by crypto assets and real-world assets | Issued by Sky, which was called MakerDAO until 2024. Users can convert between the two at a 1:1 ratio through the [official Sky converter](https://developers.skyeco.com/protocol/tokens/usds/). Each conversion burns one token and mints the other, so the supply of either one alone can misrepresent the total. |
| USDe | Synthetic dollar | [Ethena’s documentation](https://docs.ethena.fi/overview/how-usde-works) describes USDe as a synthetic dollar that uses delta-neutral hedging to maintain relative stability. Its risks differ from those of stablecoins backed by fiat reserves. |

*   **Reserve-backed stablecoins**: These typically rely on reserves such as cash and short-term government securities, along with redemption mechanisms, to maintain their price.
*   **Overcollateralized stablecoins**: Users deposit assets such as ETH, stablecoins, and real-world assets (RWAs) into a smart contract as collateral to mint stablecoins with a soft peg to the U.S. dollar. Risks arise from collateral prices, liquidation mechanisms, oracles, governance parameters, and the composition of reserves.
*   **Algorithmic stablecoins**: These attempt to maintain their peg primarily through supply adjustments or incentives. In May 2022, TerraUSD (UST) lost its peg by a wide margin and entered a death spiral with LUNA. [Nansen’s postmortem](https://web.archive.org/web/20260309205727/https://www.nansen.ai/research/on-chain-forensics-demystifying-terrausd-de-peg) analyzed on-chain transactions from May 7 through May 11 and concluded that the depeg was not the work of a single attacker.

### 4. Yield Aggregators

A yield aggregator such as **Yearn Finance** pools deposits in smart contracts called **vaults**. Each vault follows predefined strategies that can allocate funds across protocols and reinvest earnings.

APY varies with block rewards, trading fees, lending market utilization, token prices, and strategy capacity. The source of a return depends on the type of protocol.

| Protocol/Category | Classification | Description |
|----------|------|------|
| Yearn Finance | Yield aggregator | Vaults allocate funds to predefined strategies. Returns and risks depend on the combination of underlying protocols. |
| Convex | Yield and incentive aggregation | Aggregates LP incentives and governance voting power primarily within the Curve ecosystem. |
| Aave, Compound | Lending protocols | Deposits can earn interest, but these protocols are not yield aggregators. |
| Curve, Uniswap | DEX / AMM | LPs may earn trading fees or incentives, but these protocols manage strategies differently from vaults. |

For current yields, consult [DefiLlama Yields](https://defillama.com/yields), protocol frontends, and strategy descriptions. Verify whether returns come from trading fees, lending interest, token incentives, or leveraged or hedged strategies.

### 5. Risks of Yield Farming

Yield farming can generate trading fees, lending interest, or token incentives. The more complex the sources of yield, the harder it is to assess the risks. The following framework helps explain those risks and does not constitute investment advice.

#### Major Risk Categories

##### 5.1 Impermanent Loss

**Impermanent loss** is the shortfall in the value of a liquidity position relative to holding the original assets when their price ratio changes. Trading fees and incentives may offset some or all of the difference.

**Numerical example**:

An LP deposits 5 ETH and 10,000 USDC into a constant product pool. With ETH at $2,000 and USDC at $1, the deposit is worth $20,000. This example ignores fees and slippage.

```text
Scenario: ETH rises to $4,000
├─ Simply holding: 5 ETH + 10,000 USDC = $30,000
├─ Providing liquidity: Approximately 3.54 ETH + 14,142 USDC = $28,284
└─ Impermanent loss: $30,000 - $28,284 = $1,716, about 5.7% of the value of simply holding
```

**High-risk conditions**:
- The two assets have weakly correlated prices, and one rises or falls sharply relative to the other.
- The price range for a concentrated liquidity position is too narrow, requiring frequent rebalancing.
- Most yield comes from new token incentives, with little trading fee income.

##### 5.2 Smart Contract Risk

**Sources of risk**: DeFi protocol code vulnerabilities, flaws in parameter design, compiler or dependency issues, oracle failures, errors in access control, and risks from combining protocols.

In July 2023, reentrancy locks generated by certain older versions of the Vyper compiler failed, and attackers drained several Curve pools. See the [LlamaRisk postmortem](https://www.llamarisk.com/research/curve-pool-reentrancy-exploit-postmortem). Compilers and dependencies are therefore sources of risk too. An audit, a long operating history, or high TVL cannot establish that a protocol is secure.

**Mitigation measures**:
- Review audit reports, bug bounty programs, past incidents, and how the team responded and fixed problems.
- Understand administrator privileges, multisignature controls, pause switches, oracle data sources, and liquidation parameters.

##### 5.3 Token and Governance Risk

Many yield farming strategies pay rewards in newly issued tokens. A high quoted APY can translate into a low realized return if the token price falls as new tokens unlock. Selling pressure and protocol revenue both affect the outcome.

**How the risk develops** (hypothetical scenario):

```text
The yield farming incentive trap:

Day 1: A new protocol offers governance token rewards, and APY looks high
       ├─ Users rush in, driving TVL from $1 million to $100 million
       └─ The token supply grows rapidly

Day 30: The token supply has doubled, but use cases have not expanded
        ├─ The token price falls from $1 to $0.3
        └─ The drop in token price offsets the nominal APY

Day 90: The token price plunges further to $0.01
        ├─ Users rush to exit
        └─ TVL dries up
```

**Risk assessment framework**:

| Source of Yield | Questions to Ask |
|--------|----------------|
| Lending interest | Do interest rates reflect genuine borrowing demand? Could high utilization prevent depositors from withdrawing on time? |
| Trading fees | Does the pool have genuine trading volume? Are fees enough to cover impermanent loss and gas costs? |
| New token incentives | Can the token release schedule, lockups, use cases, and buying demand sustain the value of rewards? |
| Leveraged or hedged strategies | What are the liquidation thresholds and funding rates? Who are the counterparties, and how does rebalancing work? |

##### 5.4 Liquidation and Flash Loan Risk

Borrowing to provide liquidity exposes a position to two additional risks.

1. **Liquidation triggered by price movements**: A decline in collateral prices, a rise in the price of borrowed assets, or higher interest rates can all reduce the health factor.
2. **Flash loans amplify attacks**: Attackers can temporarily mobilize large amounts of capital within a single transaction, magnifying the impact of flaws in oracles, governance, or pricing.

**Numerical example**:

```text
A user leverages an LP position through Aave (ETH at $2,000, assumed liquidation threshold of 83%):
├─ Posts 7.5 ETH ($15,000) as collateral and borrows 10,000 USDC
├─ Supplies another 5 ETH and the borrowed USDC to a constant product Uniswap ETH/USDC pool
└─ Health factor = 15,000 × 0.83 / 10,000 ≈ 1.25

ETH falls 20% to $1,600:
├─ Health factor = 12,000 × 0.83 / 10,000 ≈ 0.996, below 1, so the position can be liquidated
├─ The LP position falls from $20,000 to about $17,889 (simply holding: $18,000)
└─ Liquidation penalties, slippage, borrowing interest, and gas add to the losses
```

##### 5.5 Regulatory Risk

The regulatory impact on a protocol varies by jurisdiction. In the United States, for example, the [GENIUS Act](https://www.govinfo.gov/content/pkg/PLAW-119publ27/html/PLAW-119publ27.htm) was signed into law on 2025-07-18 as Public Law 119-27. It establishes a regulatory framework for payment stablecoins and provides that payment stablecoins from permitted issuers are not securities. See the [frontiers chapter](../15_frontiers/genius_act.md). Jurisdictions differ in their requirements for stablecoins, staking, frontend access, know your customer and anti-money laundering (KYC/AML) procedures, securities classification, and tax reporting. The specific effects depend on the protocol’s structure, the user’s location, and the asset type.

**Risk management strategies**:
- Read the protocol’s terms of service, geographic restrictions, and risk disclosures.
- Monitor changes in compliance practices among stablecoin issuers, trading frontends, DAOs, custodians, and bridges.
- Avoid blanket conclusions that a particular type of DeFi is “definitely legal” or “certain to be banned.”

#### Overall Risk Checklist

A review of a yield farming strategy should cover the sources of returns, the principal at risk, and external dependencies.

```text
Sources of yield:
├─ What share comes from trading fees, lending interest, token incentives, and funding rates?
├─ Is the APY historical, projected, or annualized from the current block?
└─ Are reward tokens subject to unlocks and selling pressure?

Risks to principal:
├─ Which contracts, oracles, cross-chain bridges, and administrator privileges are involved?
├─ Is there exposure to leverage, liquidation, rehypothecation, or counterparty risk?
└─ Are exit liquidity, slippage, and gas costs acceptable?

External risks:
├─ Could a stablecoin or collateral asset lose its peg?
├─ Could frontend changes, geographic restrictions, or regulatory changes affect access?
└─ If something goes wrong, are there pause mechanisms, insurance, compensation, or governance procedures?
```

#### Recommended Practices

1. **Start small**: Use an amount you can afford to lose to learn how deposits, withdrawals, position exits, yield settlement, and tax recordkeeping work.
2. **Diversify**: Avoid concentrating all funds in a single protocol, trading pair, cross-chain bridge, or stablecoin.
3. **Review regularly**: Check impermanent loss and actual returns to assess whether results meet expectations.
4. **Estimate net returns.** Compare yields over the same period and account for impermanent loss, changes in token prices, borrowing costs, gas, taxes, and fees. The result can be substantially lower than the advertised APY.
5. **Set exit criteria in advance**: Define acceptable losses, the degree of deviation from a peg, the margin before liquidation, strategy capacity, and the maximum holding period.

### Summary

A single strategy can combine a DEX liquidity position, a lending protocol, and a stablecoin. This ability to combine programmable financial services is known as **composability**, sometimes called “money legos.” The same connections can transmit losses between protocols. A risk assessment therefore needs to trace how each component works and what it depends on.
