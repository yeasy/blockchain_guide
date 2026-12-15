## Analyzing Failed Projects

Studying failed projects in depth is as valuable as examining successful applications. Failures offer lessons for those who follow and expose potential pitfalls in technology, business models, and governance. This section examines two well-known cases in detail: TradeLens in supply chain management and The DAO in the field of decentralized autonomous organizations (DAOs).

### 1. TradeLens: The Decline of a Giant

IBM and shipping giant Maersk jointly launched TradeLens in 2018 as a blockchain-based logistics platform designed to connect participants in global supply chains digitally. After nearly five years in operation, the platform officially shut down in the first quarter of 2023.

#### Vision and Achievements

TradeLens sought to address the shipping industry’s burdensome paperwork and widespread information silos. At its peak, the platform connected hundreds of organizations, including carriers, ports, terminal operators, and customs authorities, and processed hundreds of millions of shipping events.

#### Why TradeLens Failed

1.  **An exclusionary business model**:
    *   **Problem**: Maersk led the effort to launch TradeLens. For competitors such as MSC and CMA CGM, joining TradeLens meant sharing sensitive data with a platform controlled by their largest rival. Although IBM later tried to emphasize the platform’s neutrality, TradeLens struggled to shake its association with Maersk.
    *   **Lesson**: A **neutral governance structure** is essential when establishing an industry consortium blockchain. If the industry leader exercises too much control over the platform, other major participants are unlikely to commit fully.

2.  **Uneven distribution of benefits**:
    *   **Problem**: The platform needed ports, customs authorities, freight forwarders, and others to upload data. Shipping lines received most of the benefits through greater operating efficiency. Data providers had too little incentive to participate, limiting engagement across the network.
    *   **Lesson**: A blockchain ecosystem needs an **incentive model that benefits all participants** and gives data contributors a fair share of the gains.

3.  **Weak digital infrastructure**:
    *   **Problem**: Digital adoption varied widely across the global shipping industry. Many ports and logistics companies in developing regions still lacked even basic information systems. Moving directly to blockchain applications would have required closing a substantial infrastructure gap.
    *   **Lesson**: Technology deployments must account for the industry’s current capabilities.

4.  **Costs that outweighed the benefits**:
    *   **Problem**: Although TradeLens achieved “commercial viability,” it fell short of “global commercial sustainability.” Maintaining a complex enterprise blockchain network was expensive, and direct financial returns did not cover those costs in the short term.

---

### 2. The DAO: A Warning About Smart Contract Security

The DAO was a decentralized venture capital fund launched on Ethereum in 2016. It was the largest crowdfunding project of its time, raising more than $150 million worth of ETH.

#### What Happened

In June 2016, an attacker exploited a reentrancy vulnerability in The DAO’s smart contract and transferred approximately 3.6 million ETH, worth about $50 million at the time, to a child DAO.

#### Why The DAO Failed

1.  **A code vulnerability and inadequate auditing**:
    *   **Problem**: The contract’s `withdrawRewardFor` function performed operations in the wrong order. It sent ether before updating the balance. This allowed the attacker to make repeated withdrawals through recursive calls before the balance reached zero. Smart contract security auditing was still in its infancy, with few mature tools or methods available.
    *   **Lesson**: **Code is law** assumes that the code itself is free of bugs. High-value contracts must undergo multiple rounds of rigorous, independent security audits before deployment.

2.  **Slow emergency response under decentralized governance**:
    *   **Problem**: When the attack occurred, the community became embroiled in heated debate. The decentralized governance process prevented a quick freeze of the attacker’s funds.
    *   **Lesson**: Decentralized systems also need an **emergency circuit breaker** that can suspend operations under extreme conditions to protect assets.

3.  **Lasting effects on the Ethereum ecosystem (hard fork)**:
    *   **Outcome**: To recover the losses, the Ethereum community ultimately decided to conduct a hard fork that reversed the transactions involved in the theft. The highly controversial decision split Ethereum into two chains: Ethereum (ETH) and Ethereum Classic (ETC).
    *   **Lesson**: The incident sparked a lasting ethical debate over the conflict between blockchain “immutability” and “justice.”

#### Summary

TradeLens primarily offers a lesson in business governance. **Technology cannot resolve fundamental conflicts over trust and the distribution of benefits.** The DAO offers a costly lesson in technical security. **Smart contract security can determine whether a project survives.** Together, these cases illustrate the substantial challenges of putting blockchain into practice.
