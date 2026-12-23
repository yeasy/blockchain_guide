## How Bitcoin Brought the Pieces Together

The history of the blockchain begins with Bitcoin. The history of Bitcoin reaches back several decades, to the first attempts to design a cryptocurrency.

### Early Cryptocurrencies

With the arrival of electronic computers such as ENIAC in 1946, researchers began exploring ways to make payments more efficient. Banks introduced payment cards, and by the 1980s researchers were also studying how cryptography could support digital money.

Over more than three decades, several proposals helped shape the field. Among the most influential were [eCash](https://doi.org/10.1007/978-1-4757-0602-4_18), [Hashcash](http://www.hashcash.org/), [b-money](http://www.weidai.com/bmoney.txt), and Bit Gold.

![David Chaum](_images/David_Chaum.jpg)

In 1983 [David Chaum](https://en.wikipedia.org/wiki/David_Chaum), then at the University of California, Santa Barbara, published “Blind Signatures for Untraceable Payments,” which laid the basis for [eCash](https://doi.org/10.1007/978-1-4757-0602-4_18). He founded [DigiCash](https://en.wikipedia.org/wiki/DigiCash) in 1989. His invention, the blind signature, allowed a bank to sign a digital coin without being able to trace its subsequent use. Several banks tried eCash for small payments.

The system offered anonymity but still depended on banks. Credit cards were gaining ground rapidly, and DigiCash filed for bankruptcy in 1998. For his pioneering work, some call Chaum the “father of digital cash.”

![Adam Back](_images/Adam_Back.jpg)

In 1997 Adam Back proposed [Hashcash](http://www.hashcash.org/) to deter spam and denial-of-service (DoS) attacks on email systems. The idea later found use in filtering spam comments on blogs. A sender performed a small amount of computation to obtain a digital stamp. Bitcoin later adopted this principle, known as *proof of work* (PoW). Cynthia Dwork and Moni Naor had described a similar idea in “Pricing via Processing or Combatting Junk Mail,” published in 1993.

![Wei Dai](_images/Wei_Dai.jpg)

In 1998 [Wei Dai](http://www.weidai.com/) proposed [b-money](http://www.weidai.com/bmoney.txt), an early design for anonymous digital money without a central issuer. Anyone could create money by presenting the solution to a difficult computational problem. The amount issued would be proportional to the cost of solving it. Dai left the choice of computation open.

All participants, or a subset of them, would maintain copies of the ledger on a rudimentary peer-to-peer (P2P) network. Users would broadcast signed messages to transfer money. Dai acknowledged two weaknesses. A ledger kept by everyone would need a synchronous broadcast channel that no one could jam, which was impractical. Agreeing on the cost of a computation, and hence on how much money to issue, was also difficult. The system was never implemented, but it is the first reference in the Bitcoin white paper.

<div align="center"><img src="_images/Nick_Szabo.jpg" width="311" alt="Nick Szabo"></div>

That same year, [Nick Szabo](https://unenumerated.blogspot.com/) proposed another decentralized currency, [Bit Gold](https://unenumerated.blogspot.com/2005/12/bit-gold.html). To create a unit, a participant had to produce a proof of work from a public challenge string. The result would be timestamped, recorded in a distributed registry of property titles, and used to derive the next challenge string. This design, too, remained a proposal.

Earlier systems either relied on a central authority or remained theoretical. Bitcoin used a blockchain to record transactions and the P2P techniques that had emerged since 1999 to synchronize copies of the ledger. Economic incentives encouraged participants to follow the rules. Modern cryptography tied these components together. **Bitcoin was the first decentralized, open-source digital currency to work in practice.** Its influence was such that many people came to use *digital currency* as a synonym for *cryptocurrency*.

Bitcoin has no central operator. Cryptographic checks let participants verify transactions. The protocol governs issuance, the computing power contributed by miners protects the ledger, and supply and demand determine value. The design prompted fresh questions about who should issue digital money and how to measure its worth.

Bitcoin inspired a large number of other cryptocurrencies. Meanwhile, many countries began studying central bank digital currencies (CBDCs). China has piloted its digital renminbi (e-CNY) in many regions. Under a [new framework](https://www.gov.cn/lianbo/202512/content_7053034.htm) in effect since January 1, 2026, banks pay interest on balances in verified wallets (see [Central Bank Digital Currencies](../03_scenario/cbdc.md)).

Centralized payment services such as PayPal and Alipay, and virtual currencies such as Tencent’s Q Coins, also remain in use. By working with established payment networks, they can process transactions efficiently. Which model will prevail remains open.

*The “crypto” in cryptocurrency refers to cryptography. Digital signatures authorize payments. The transaction details themselves need not be encrypted.*

### The Launch of Bitcoin

At 2:10 p.m. Eastern time on Friday, October 31, 2008, someone using the name Satoshi Nakamoto announced the white paper “Bitcoin: A Peer-to-Peer Electronic Cash System” on the [Metzdowd cryptography mailing list](https://www.metzdowd.com/pipermail/cryptography/2008-October/014810.html). Nakamoto released the initial implementation in 2009. Bitcoin’s first block bears the timestamp January 3, 2009, 18:15:05 UTC. At least two years passed before the project attracted widespread public interest.

The open-source project soon attracted other developers. Bitcoin has no official website. The [Bitcoin Core](https://bitcoincore.org/en/about/) project maintains the main client software. [Bitcoin.org](https://bitcoin.org/en/about-us) is an independent open-source site with introductory material and information about tools.

The identity of Satoshi Nakamoto remains unknown. Some suspect the name belonged to a team.

### Why Bitcoin Matters

Bitcoin remains controversial. As a social experiment, it stands out in the history of digital money and of finance more broadly.

The network has operated worldwide without a central operator since 2009. In May 2024 it [passed one billion transactions](https://www.theblock.co/post/292579/bitcoin-surpasses-one-billion-transactions-processed-eight-hundred-weeks-after-launch). It has also weathered serious incidents. In August 2010 someone exploited a [value overflow bug](https://en.bitcoin.it/wiki/Value_overflow_incident) (CVE-2010-5139) to create about 184 billion bitcoins. Developers released a fix within hours, and the branch containing the transaction was abandoned. In March 2013 an incompatibility between version 0.8 and earlier versions [split the chain](https://github.com/bitcoin/bips/blob/master/bip-0050.mediawiki). The network converged again after two large mining pools went back to version 0.7.

Many nodes independently check the rules, and miners around the world participate in the network. Its security rests primarily on the cumulative proof of work behind the valid chain and the assumption that honest miners control most of the computing power. Counting nodes alone reveals little about security.

Bitcoin demonstrated that a decentralized digital currency could operate reliably over the long term. That achievement helps explain the interest it has attracted in financial technology.

In a [2009 post](https://satoshi.nakamotoinstitute.org/posts/p2pfoundation/1/) introducing Bitcoin, Nakamoto wrote that the root problem with conventional currency was the trust it required.

* Central banks might debase the currency.
* Banks held and transferred people’s money but lent most of it out.
* Users had to trust banks with their privacy and the security of their accounts.

A system that avoids these problems needs a reliable record of transactions and a credible method of issuing new units.

The ledger must record transactions accurately and impartially and resist tampering. Banks charge for keeping such records. When all parties accept a bank’s database as authoritative, settling a dispute is straightforward. But what happens when money moves across several banks? Which bank could guarantee that its systems would always be available and its records universally accepted?

Bitcoin’s answer was a distributed ledger that anyone could inspect. As long as honest miners control a majority of the computing power, it is difficult for any single participant to rewrite transaction records after multiple confirmations. Its blockchain allows participants to check the integrity of the transaction history.

The Bitcoin protocol also limits supply to about 21 million bitcoins. The subsidy for each new block halves every 210,000 blocks, or roughly every four years. Economic conditions do not alter this schedule. What changes automatically is the mining difficulty. Every 2,016 blocks the protocol adjusts it to keep the average interval between blocks near ten minutes. The supply cap means the long-run rate of issuance approaches zero. Market demand and supply still determine price and purchasing power, so the issuance schedule alone cannot predict inflation or deflation. See [The Bitcoin Project](../06_bitcoin/intro.md).

Bitcoin’s success as a social experiment has inspired useful technologies and commercial applications. Its own future role in commerce is less certain. Its price can fluctuate sharply. Analysis of the public ledger can sometimes link transactions to real people, and some aspects of governance still depend on centralized arrangements.

### The Wider Significance of Blockchain

Beginning in 2014, attention shifted toward the blockchain behind Bitcoin. Its design addressed a basic difficulty of keeping records across independent sites, encouraged a new generation of distributed ledgers, and offered a way to build more efficient and secure business networks.

Applications have since appeared in finance, trade, credit reporting, the Internet of Things, and the sharing economy. Today, the term *blockchain* applies to a broad class of systems, many with no direct connection to Bitcoin.
