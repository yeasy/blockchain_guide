## Lessons from Failed Projects

This section examines two well-known failures: TradeLens in supply chain management and The DAO, an early decentralized autonomous organization (DAO). The first failed as a business. The second failed because of a flaw in its code.

### 1. TradeLens: A Working Platform Without a Viable Business

IBM and shipping giant Maersk jointly launched TradeLens in 2018. The blockchain-based logistics platform was meant to replace the shipping industry’s burdensome paperwork and connect carriers, ports, freight forwarders, and customs authorities. Maersk [announced the shutdown](https://www.maersk.com/news/articles/2022/11/29/maersk-and-ibm-to-discontinue-tradelens) in November 2022, and the platform went offline in the first quarter of 2023.

TradeLens did not lack users. By [June 2021](https://www.maersk.com/news/articles/2021/06/24/hapag-lloyd-and-ocean-network-express-complete-tradelens-integration), five of the world’s six largest carriers were connected, more than 300 organizations were taking part, and the platform had processed nearly 2.2 billion events.

#### Why TradeLens Failed

Maersk’s explanation was that the platform itself was viable but that “the need for full global industry collaboration has not been achieved.” As a result, TradeLens had not reached the commercial viability needed to continue or to meet financial expectations as an independent business. Three factors stand out:

1.  **Neutral governance**: Maersk and IBM led the platform, and competitors were wary of handing data to a system controlled by their largest rival. MSC and CMA CGM did not complete their integration until October 2020, two years after launch. An industry consortium blockchain should settle on a **neutral governance structure** at the design stage. Otherwise, other major participants will be slow to join.
2.  **Distribution of benefits**: Ports, customs authorities, and freight forwarders had to invest in new systems to upload data, but the efficiency gains did not necessarily go to them. Without a return that matches each party’s contribution, the data will remain incomplete however many organizations connect.
3.  **Costs and revenue**: Participants and events are not revenue. A platform can last only if someone is willing to pay for it and the income covers development and operating costs.

### 2. The DAO: A Warning About Smart Contract Security

The DAO was a decentralized venture capital fund launched on Ethereum in 2016. It raised ETH worth more than $150 million, making it the largest crowdfunding project of its time.

On June 17, 2016, an attacker exploited a reentrancy vulnerability in the contract and transferred approximately 3.6 million ETH, worth about $50 million at the time, to a child DAO.

#### Causes and Response

1.  **Payment before the balance update**: The `splitDAO` function in the [contract](https://github.com/blockchainsllc/DAO/blob/v1.0/DAO.sol) called `withdrawRewardFor`, which made an external payment, before setting the caller’s balance to zero. On receiving the payment, the attacker called `splitDAO` again. Because the balance was still intact, the attacker could withdraw funds repeatedly. For how this vulnerability works and how to prevent it, see “[Smart Contract Vulnerabilities](../05_crypto/smart_contract_vulns.md).”
2.  **No emergency stop**: Once the vulnerability was known, the contract could be neither paused nor upgraded immediately, so it had no way to stop the outflow. High-value contracts need independent audits before deployment. They also need an **emergency circuit breaker**, with clear rules on who can trigger it and how it is lifted.
3.  **Recovery through a hard fork**: Under the contract’s rules, the funds in the child DAO could not be withdrawn for about a month, which gave the community time to debate. On July 20, 2016, Ethereum [carried out a hard fork](https://blog.ethereum.org/2016/07/20/hard-fork-completed) at block 1,920,000. An irregular state change moved about 12 million ETH into a recovery contract, from which token holders could redeem their share. No past transactions were reversed, but changing account state directly was still controversial. Those who rejected the fork continued on the original chain, now Ethereum Classic (ETC).

### Summary

TradeLens shows that working technology is not the same as a viable business. **A blockchain cannot replace an agreement among participants on data, control, and revenue.** The DAO shows that contracts are hard to change after deployment. **Security design and emergency measures must be in place before launch.**
