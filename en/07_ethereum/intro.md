## The Ethereum Project

<img src="_images/ethereum_logo.png" width="240" alt="Ethereum logo">

Ethereum was conceived as a shared platform for running smart contracts. Its designers wanted applications to execute as written, with minimal risk of downtime, censorship, fraud, or outside interference.

Ethereum builds on several of Bitcoin’s design principles. Independent nodes maintain the network. They run compatible clients written in languages such as Go, Rust, Java, and C#.

Developers use Solidity and related tools to build decentralized applications (DApps). The contracts behind these applications run in the Ethereum Virtual Machine (EVM). Users pay in ether for the gas each transaction consumes.

For an overview of the project, see the [official Ethereum website](https://ethereum.org). The source code is hosted under the [Ethereum organization on GitHub](https://github.com/ethereum).

### A Brief History of Ethereum

In the fall of 2013, Vitalik Buterin proposed a more general protocol to the Mastercoin team, which [chose not to change direction](https://vitalik.eth.limo/general/2017/09/14/prehistory.html). That November he wrote the Ethereum white paper, arguing that a blockchain should run Turing-complete programs, not just the limited scripts Bitcoin supports. Gavin Wood, Jeffrey Wilcke, and other developers joined around December.

In April 2014, Gavin Wood released the Yellow Paper, a technical definition of the protocol. The ether presale opened on July 22 and raised more than $18 million worth of bitcoin over 42 days. The Ethereum Foundation, based in Switzerland, managed the funds and used them to develop the platform.

On July 30, 2015, the Ethereum network launched with its first phase, Frontier. Frontier used a proof-of-work (PoW) consensus mechanism similar to Bitcoin’s and already supported smart contracts. Most early users were developers.

On March 14, 2016, the second phase, Homestead, activated at block 1,150,000. It improved the protocol and the networking layer and prepared Ethereum for later upgrades.

On June 17, 2016, an attacker exploited a recursive call vulnerability in The DAO, which had completed a crowdfunding campaign on Ethereum. The attacker drained more than 3.6 million ether, worth about $50 million at the time. On July 20, the community carried out a hard fork that moved the funds to a contract from which participants could withdraw them. Those who rejected the fork continued the original chain as Ethereum Classic.

On February 28, 2017, companies including JPMorgan, Microsoft, and Intel joined ConsenSys and other startups to [form the Enterprise Ethereum Alliance (EEA)](https://entethalliance.org/enterprise-ethereum-alliance-launches/).

In November 2017, a library contract used by Parity’s multisignature wallets was accidentally destroyed. The incident froze about 514,000 ether in 587 wallets.

On December 1, 2020, the Beacon Chain launched. Users could stake ether to become validators in preparation for the move to proof of stake (PoS).

On August 5, 2021, the London upgrade introduced EIP-1559, under which the protocol burns the base fee portion of each transaction fee. The supply of ether falls when more is burned than issued.

On September 15, 2022, Ethereum completed the Merge, switching its consensus mechanism from PoW to PoS and cutting its energy consumption by more than 99%.

On April 12, 2023, the Shanghai upgrade (Shanghai/Shapella) enabled validators to withdraw staked ether.

On March 13, 2024, the Dencun upgrade introduced EIP-4844. Its data blobs reduced the cost of publishing data for Layer 2 networks.

On May 23, 2024, the U.S. SEC approved the rule changes that exchanges needed to list spot ether funds. The first funds began trading on July 23.

On May 7, 2025, the Pectra upgrade introduced EIP-7702, which lets externally owned accounts delegate execution to contract code. It also raised the target number of blobs per block from three to six and the maximum effective balance of a validator from 32 ETH to 2,048 ETH.

On December 3, 2025, the Fusaka upgrade activated PeerDAS (Peer Data Availability Sampling), so nodes no longer need to download all blob data.

The next upgrade, Glamsterdam, is scheduled for mainnet on January 26, 2027. See [Layer 2 and Scaling](layer2.md) for details.

### Key Features

Ethereum is open to everyone. Anyone can run a node, maintain a copy of the ledger, and verify contract execution.

Compared with Bitcoin, Ethereum has several distinctive technical features:

* It supports Turing-complete smart contracts through the EVM and the Solidity programming language, both designed for Ethereum.
* It uses accounts and a world state in place of UTXOs, making it easier to support complex logic.
* It uses gas to limit the work each transaction can perform, preventing attacks that rely on endless loops.
* It uses proof-of-stake (PoS) consensus. Validators who stake ether propose blocks and vote on them.
* It has a block slot every 12 seconds, far shorter than Bitcoin’s interval of about 10 minutes.

The Ethereum mainnet has limited throughput, so Layer 2 networks such as Arbitrum, Base, and Optimism process a large share of transactions. Many DeFi and non-fungible token (NFT) applications run on Ethereum and its Layer 2 networks.
