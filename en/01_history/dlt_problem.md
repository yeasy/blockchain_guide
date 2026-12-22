## Distributed Ledgers and Blockchains

Finance has long been quick to adopt new information technologies. Advances in bookkeeping, in particular, have changed financial practice and, in turn, everyday life. What specific problem in bookkeeping does a blockchain solve?

### The Problem of Keeping a Shared Ledger

Trading partners have long relied on a third party they all trust to keep accurate records. Finding one becomes harder as the number of participants grows and their relationships change. A supply chain, for example, may involve hundreds of companies across dozens of industries. Could those companies keep the books together?

The simplest design gives every participant unrestricted access to read and write the ledger. Whenever a transaction occurs, a participant appends it. This works as long as everyone is honest. If anyone alters a past entry, the others have no reliable way to tell.

![Design 1. All parties read and write one ledger, and changes to old records go unnoticed](_images/dlt-01.svg)

The second design borrows a technique from information security. Each time someone appends a transaction, the participants apply a hash function to the entire transaction history. The result is a *digest*, a compact fingerprint of the records at that point. Any participant can later recompute the digest and compare it with the one they saved. A mismatch indicates that the records have changed. Comparing successive digests can help identify the first altered entry.

![Design 2. Each append hashes the entire history, so the work grows with the ledger](_images/dlt-02.svg)

This design makes tampering detectable, but it scales poorly. Every new transaction requires another pass over the entire history. As the ledger grows, even a small addition takes longer to process.

The third design exploits a useful property of the previous digest. It already represents the entire history up to that point. To extend the ledger, the participants need only hash the previous digest together with the new transaction. The cost of each update now depends on the size of the new entry, regardless of how long the ledger has been in use.

![Design 3. Each append hashes only the previous digest and the new record](_images/dlt-03.svg)

The third design has the structure of a blockchain, shown below, where the previous block’s hash serves as the previous digest. **Linking each new record to the previous digest gives participants a simple, efficient way to check the integrity of a shared history.** It does not settle who may add a record or how the participants agree on one. That is the job of a consensus mechanism, introduced in [Definitions and Principles](../02_overview/definition.md).

![Structure of a blockchain. Each block stores the previous block’s hash, so altering an old block breaks the links after it](_images/blockchain.svg)

*A linear chain is one way to organize a distributed ledger. Other designs use trees or graphs.*

### Three Waves of Interest in Blockchains

Bitcoin was the first large-scale application of a blockchain. Three waves of international interest followed its launch, as shown below.

![Three waves of interest in blockchains: around 2013, around 2016, and from 2017](_images/3-hops.svg)

The first wave came around 2013. Bitcoin had attracted little attention for much of its early life. As its price rose and other cryptocurrencies appeared, people began to examine the data structure behind them. By 2014 the term *blockchain* was increasingly common, mainly among people working on cryptocurrencies and related technologies.

The second wave came around 2016, as businesses began testing distributed ledgers for a wider range of applications. Ethereum, an open-source project launched in late July 2015, brought general-purpose smart contracts to a public blockchain and widened its uses. In October 2015 *The Economist* ran a cover story, “The Trust Machine,” that highlighted the role of blockchains in building distributed ledgers and encouraged further experiments. Late that year the Linux Foundation launched Hyperledger (see the [previous section](ledger_history.md)) for networks run by consortia, where members need control over access, privacy, and security. New ways of raising funds, including initial coin offerings (ICOs), gained momentum in the second half of 2016.

The third wave began in 2017. As more projects entered commercial use, investors in the internet sector turned to blockchain technology. Demand for specialists outpaced supply, and businesses and policymakers paid closer attention. Blockchain joined AI as a major focus of technology investment.

Each wave was closely tied to experiments with blockchains in finance.

### Why Distributed Ledgers Matter

Consider what the internet changed. The largest distributed network ever built made it possible to exchange **information** on a global scale. Its original design offered little assurance that the information itself could be trusted, which limited its use for large-scale cooperation.

A distributed ledger can help people exchange **verifiable records**. Participants can check whether they hold the same transaction history and whether anyone has altered it. That shared basis for trust could change how businesses collaborate and how they organize themselves.

In his [endorsement](https://penguinrandomhouselibrary.com/book/?isbn=9781101980149) of the book *Blockchain Revolution*, Klaus Schwab, founder of the World Economic Forum, wrote that “Blockchains are at the heart of the fourth industrial revolution.”

### Where Distributed Ledgers Stand

The internet offers a useful point of comparison. In my view, distributed ledger technology is still young, although commercial adoption is accelerating.

| Period | Internet | Blockchain | Period |
| --- | --- | --- | --- |
| 1974–1983 | Experiments on ARPANET | Early Bitcoin network | 2009–2013 |
| 1984–1993 | TCP/IP and core network infrastructure | Experiments with protocols and frameworks, including Hyperledger and Ethereum | 2014–2018 |
| 1990s–2000s | HTTP and commercial use of the internet | Faster commercial adoption, with no single dominant application | 2019–2023 |
| 2000s onward | Desktop and mobile internet, then the Internet of Things | Shared business networks | 2024 onward |

The internet progressed from experimental networks to common protocols and infrastructure, then to commercial use and widespread adoption. Each stage took roughly a decade. The second was decisive. TCP/IP replaced the Network Control Protocol and laid the technical foundation for a global network.

Distributed ledgers may follow the same four stages. Experience with earlier networks could shorten the process and help participants reach decisions faster.

Hyperledger and Ethereum have made substantial progress on protocols and frameworks. Connecting independent ledgers to one another and to existing systems remains difficult. The extent of their commercial use will depend on how well they work in practice.

Distributed ledgers already offer financial institutions new ways to work together. Shared commercial networks could eventually serve a much wider role in society.
