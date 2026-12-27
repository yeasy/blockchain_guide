## Summary

Each area in this chapter ties off-chain assets, devices, or computation to on-chain records. A blockchain can enforce rules and preserve records, but it cannot prove by itself that off-chain information is true.

### AI and Blockchain

AI agents can use on-chain accounts to make payments and call contracts. ERC-8004 identifies agents. Agents can use x402 and MPP to pay for services and the Agentic Commerce Protocol (ACP), co-developed by Stripe, for checkout. None of these protocols guarantees service quality. Exclude placeholder registrations when counting active agents. When estimating actual payment volume, exclude self-dealing and transfers that route funds back to the payer. Off-chain computation can be checked through scoring, validity proofs, fraud proofs, or repeated execution, each with different costs and trust assumptions. ZKML can prove that a given model produced an output. It cannot prove that the conclusion is right, and new systems should avoid the BN254 curve, which is no longer secure. When an agent manages assets, deterministic code and contracts should limit its permissions.

### DePIN: Decentralized Physical Infrastructure

DePIN uses tokens to encourage individuals and companies to supply wireless coverage, storage, computing power, and other resources. Token issuance subsidizes supply during early growth. In the long run, what matters is whether customer payments cover node costs. When assessing a project, count token rewards and actual revenue separately, and check whether nodes fake their hardware or location.

### RWA: Tokenizing Real-World Assets

Tokenized Treasuries, credit, and gold have reached a meaningful scale, and the US securities depository has begun offering a tokenization service. A token holder’s rights depend on the offering documents, custody arrangements, and local law. Tokenization can simplify settlement and lower investment minimums. It does not automatically create liquidity or prove that the underlying asset exists.

### Cross-Chain Interoperability

The security of a cross-chain protocol depends on how the destination chain verifies events on the source chain. External validators, light clients, and hash time locks rest on different trust assumptions. The Ronin and KelpDAO incidents show that concentrated validators, permissions that are not revoked in time, and reliance on a single verifier can all lead to major losses. Applications must also handle timeouts, retries, and duplicate delivery.

### Stablecoin Regulation

The GENIUS Act requires payment stablecoins to have full backing in eligible reserves, redemption at par, and regular disclosure. It also bars issuers from paying interest. The act takes effect on January 18, 2027. The OCC and FDIC have issued final rules, while some rules from other agencies are still pending. Regulatory regimes around the world are fairly similar on full reserves and redemption at par, but differ more on eligible reserves and access for foreign issuers.

---
> 📝 **Found an error or have a suggestion?** Please open an [issue](https://github.com/yeasy/blockchain_guide/issues) or submit a [pull request](https://github.com/yeasy/blockchain_guide/pulls).
