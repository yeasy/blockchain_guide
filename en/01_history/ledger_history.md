## A History of Bookkeeping

Keeping accurate records is fundamental to financial technology, or fintech. International trade and everyday purchases alike depend on banks and exchanges keeping track of money and other assets as they change hands.

Bookkeeping has evolved alongside human civilization. Yet few people can explain how blockchains relate to the problems of keeping a ledger. Which problems do blockchains solve, and why do they matter so much to finance?

The history of bookkeeping falls into four broad periods.

| Stage | Approximate period | Main development |
| --- | --- | --- |
| 1. Single-entry ledgers | 3500 BCE to the 15th century | Each transaction was recorded once. |
| 2. Double-entry ledgers | 15th to mid-20th century | Merchants adopted modern double-entry bookkeeping. |
| 3. Digital ledgers | Mid-20th to early 21st century | Electronic records replaced physical ledgers. |
| 4. Distributed ledgers | 2009 onward | Blockchains gave participants a way to maintain a shared ledger. |

Developments in trade, computing, and data processing shaped each stage of this history, as shown below.

![Four stages of bookkeeping and their milestones](_images/ledger_history.svg)

### Stage 1. Single-Entry Ledgers

Some of the earliest surviving records are accounts. The Kushim tablet dates to around 3400–3000 BCE and comes from Uruk, a Sumerian city in southern Mesopotamia. The inscription is usually read as recording the receipt of 29,086 units of barley over 37 months, signed off by Kushim. Some scholars calculate 28,086 units. “Kushim” may be a person’s name, an official title, or an institution.

![The Kushim tablet from Uruk (right) and a reading of its signs (left)](_images/kushim.jpg)

Archaeologists have also found evidence of bookkeeping in ancient China, Egypt, Greece, and Rome.

Recording each transaction once is known as *single-entry bookkeeping*. The medium has varied from clay tablets and knotted cords to paper ledgers, but the method has endured.

Single-entry bookkeeping works well for a small set of simple accounts. Its limitations become apparent as the number of transactions and parties grows.

First, errors are hard to detect. With hundreds of deliveries and withdrawals, how could Kushim check that the ledger matched the barley in storage? Even if the totals differed, finding the faulty entry would be difficult.

Second, the records are easy to alter. A dishonest bookkeeper with sole custody of the ledger could conceal a theft of barley by changing an entry. Others would have little means of detecting the change.

As trade expanded, more people took part in each transaction. Owners increasingly entrusted others with running their businesses. They needed a more reliable method of accounting.

### Stage 2. Double-Entry Ledgers

Fourteenth-century Italy was a center of world trade. Merchants, scholars, artists, and artisans gathered there from many countries as the Renaissance began. Over the next three centuries, Europe saw far-reaching changes in commerce, culture, science, and the arts. Three developments in particular are worth considering together.

* **The Reformation.** Martin Luther criticized abuses in the Catholic Church and argued that believers were equal before God and needed no priest as intermediary.
* **Heliocentrism.** Astronomers abandoned the geocentric model for a heliocentric one. The Earth no longer stood at the center of the universe.
* **Double-entry bookkeeping.** As trade flourished, merchants began recording a transaction in multiple accounts. This made their books more reliable and made errors easier to trace.

These developments in religion, astronomy, and finance shared an unexpected theme. Each challenged the assumption that a single authority, location, or record had to occupy the center.

Surviving double-entry ledgers date back to the end of the 13th century. In 1494 the Italian mathematician Luca Pacioli published his *Summa de arithmetica, geometria, proportioni et proportionalita* in Venice. It was the first printed book to set out the method systematically. The book also covered arithmetic and its applications, Italian weights and measures, and elementary geometry.

The method drew on centuries of trade and mathematics. As early as 1202, Fibonacci of Pisa had introduced his readers to mathematical ideas from the East in *Liber Abaci*. He explained the decimal Hindu-Arabic numeral system and fractions, then showed how to apply them to bookkeeping and interest calculations. These methods helped finance develop.

Forms of double-entry bookkeeping include systems based on increases and decreases, receipts and payments, and debits and credits. The last is the most common today. Each transaction preserves the accounting equation, **assets = liabilities + equity**. Double-entry bookkeeping spread rapidly and became a foundation of modern accounting. Pacioli became known as the father of accounting.

A transaction transfers value from a source to a destination. In a simple transfer, the bookkeeper credits one account and debits another. Total debits must always equal total credits.

Suppose Kushim had used double-entry bookkeeping. On receiving barley owed to the storehouse, he would have debited barley inventory and credited barley receivable by the same amount. An auditor could total the entries in each account independently and compare the results. The entries show where the barley came from and where it went, and provide a check on the arithmetic. Bitcoin’s transaction model resembles it in this respect.

Double entry makes one bookkeeper’s records more reliable. It does little to settle disputes between parties who keep separate books. How can investors tell whether a business has falsified its accounts? If two merchants disagree about a transaction, whose ledger should prevail? These questions would persist for centuries.

*Debit and credit are bookkeeping labels. In the barley example, the debit records value entering the inventory account and the credit records value leaving the receivables account.*

### Stage 3. Digital Ledgers

The digital computer was one of the most consequential inventions of the 20th century. It created a new medium for human activity, and one of its earliest uses was processing large sets of records. In 1951 the [US Census Bureau](https://www.census.gov/about/history/bureau-history/census-innovations/technology/univac-i.html) dedicated UNIVAC I, one of the first commercial computers, and soon used it to tabulate part of the 1950 census.

Computers accelerated large-scale bookkeeping and reduced manual errors. The need to manage growing collections of records also drove the development of databases. Early network and hierarchical databases gave way to relational systems. The internet later created new demands that led to large-scale data processing and NoSQL databases.

The principles of bookkeeping changed little. What changed was the volume of records a ledger could hold, the speed at which transactions could be processed, and the complexity of the accounts that could be managed. These advances made e-commerce and online financial services possible.

### Stage 4. Distributed Ledgers

Double entry makes transactions easier to trace, but a single party still controls the ledger.

That arrangement is convenient. It also leaves the owner at risk of losing the only copy. When several parties keep separate records of a transaction, reconciling discrepancies can be difficult.

Distributed systems suggest another approach. The parties maintain a single *distributed ledger* together. Each can trace a transaction through its stages. The design also offers ways to improve capacity, efficiency, reliability, and compliance.

Two questions remained open for years. How could participants prevent one of their number from altering or destroying records? Who would decide which transactions to enter?

In January 2009 the Bitcoin network went live. It combined a blockchain with modern cryptography and distributed networking. Over the next several years, the network processed large numbers of transfers without a central operator. **A simple chain of blocks met a basic need of distributed bookkeeping.** Many distributed ledger systems followed. Because so many used a blockchain as their primary data structure, the broader field became known as blockchain technology.

From 2014 onward, specialists in finance and technology began putting distributed ledgers to commercial use. Demand grew for an open platform that could meet the needs of businesses.

In December 2015 the [Linux Foundation and 20 organizations](https://www.linuxfoundation.org/press/press-release/linux-foundation-unites-industry-leaders-to-advance-blockchain-technology), including IBM, Accenture, Intel, J.P. Morgan, DTCC, SWIFT, and Cisco, launched Hyperledger. The list of founding members announced the following February had grown to 30. The project adopted the commercially permissive Apache License 2.0 to support an open ecosystem of enterprise ledger software. In September 2024 its projects and communities joined [Linux Foundation Decentralized Trust](https://www.linuxfoundation.org/press/linux-foundation-decentralized-trust-launches-with-17-projects-100-founding-members) (LFDT). Fabric and several other projects kept the Hyperledger name.

Distributed ledgers are already in use in finance, supply chains, and health care. In my view, the field is still at a stage comparable to the early internet. Access control, privacy, performance, and interoperability remain open problems.

*Checking data by comparing successive records has a long history. Early in the Ming dynasty, China introduced household certificates that recorded each person’s name, age, and place of residence, and officials tallied the changes every year. In 1381 the government began compiling the Yellow Registers, which were revised every ten years (see the [economic treatise in the History of Ming](https://zh.wikisource.org/wiki/%E6%98%8E%E5%8F%B2/%E5%8D%B777), in Chinese).*

### The Future of Bookkeeping

Commercial needs have driven the shift from simple entries to more detailed accounts and from central control to shared ledgers. The ability to handle large volumes of transactions securely and to audit them easily will matter increasingly.

As commerce develops, I expect more organizations to need shared records and the technology for maintaining them to develop further.
