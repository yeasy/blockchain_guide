## Financial Services

At heart, a financial transaction transfers ownership of value. Because the parties cannot fully trust the information they give each other, they often need intermediaries to verify ownership, guarantee performance, and reconcile records afterward. This system is reliable, but it is slow, complex, and costly.

A blockchain lets multiple institutions share one record of transactions, reducing duplicate checks and reconciliation. For that reason, finance was the first industry to run large-scale trials. Many showed that the technology works, but few led to long-running services. This section presents representative cases by type of business and notes whether each remained a pilot, has ended, or is still running.

### Digital Currencies

In the conventional monetary system, central banks provide the ultimate credit backing, while commercial banks take deposits, make loans, and process payments. The system invests heavily in security procedures, hardware, and software, yet attacks and fraud still occur.

After Bitcoin and other cryptocurrencies appeared, central banks began studying digital forms of legal tender, known as central bank digital currencies (CBDCs). The People’s Bank of China began its research in 2014 and is piloting the digital renminbi (e-CNY) in multiple regions. For CBDC architectures and progress around the world, see “[Central Bank Digital Currencies](cbdc.md).”

### Payment Clearing and Settlement

When clearing and settlement involve multiple institutions, each keeps its own books and checks every entry, and cross-border transactions take especially long. Blockchain confirms a transaction as it records it, which could reduce reconciliation and disputes.

#### SWIFT’s Distributed Ledger Trial

In March 2018, SWIFT and 34 banks completed a proof of concept that used Hyperledger Fabric 1.0 to reconcile the banks’ accounts with overseas correspondents in real time and improve liquidity management. SWIFT concluded that Fabric could meet requirements for governance, security, and data privacy. It also [noted](https://treasurytoday.com/insight-and-analysis/press-release-swift-completes-landmark-dlt-poc/) that the technology needed further progress before it could support large-scale, mission-critical financial infrastructure and that banks would first have to upgrade their back-office systems.

#### IBM’s Cross-Border Payment Network

In 2018, IBM launched World Wire, a cross-border payment network that used the Stellar protocol and was designed to clear and settle payments in seconds. It explored stablecoins with banks such as Banco Bradesco in Brazil and Busan Bank in South Korea. In late 2020, IBM [stopped running the network](https://www.ibm.com/think/topics/cross-border-payments-blockchain) and released the code as open source.

#### Barclays’ Trade Document Trial

In international trade, buyers and sellers often use letters of credit to make up for a lack of mutual trust, but preparing, checking, and mailing the documents takes time.

In September 2016, Barclays and the startup Wave used a blockchain to transfer the documents for a letter-of-credit transaction. The exporter was the Irish dairy company Ornua, the importer was a trading company in Seychelles, and the goods were cheese and butter worth less than $100,000. The documents were processed in under four hours, compared with the usual 7 to 10 days. The letter of credit itself was still issued through SWIFT, and [funds were released in the traditional way](https://www.gtreview.com/news/global/first-live-blockchain-trade-transaction-conducted/). The blockchain shortened only the document process.

#### Banking Applications in China

In October 2016, Postal Savings Bank of China and IBM launched an asset custody system based on Hyperledger so that clients, asset managers, and custodians could share information. According to the two companies, removing repeated credit checks shortened existing processes by about 60% to 80%.

In July 2017, China Minsheng Bank and China CITIC Bank launched a system for domestic letters of credit based on Hyperledger. It handled one transaction worth 100 million yuan on its first day. CITIC, Bank of China, and Minsheng later built a blockchain forfaiting platform for transferring claims under domestic letters of credit. When the PBOC’s China National Clearing Center signed a cooperation agreement with the three banks in August 2020, the platform had 43 members and had handled more than [300 billion yuan](https://www.chinanews.com/cj/2020/08-05/9257331.shtml) in business.

In June 2018, Ant Financial launched a blockchain-based cross-border remittance service between electronic wallets in Hong Kong. AlipayHK users could send money to GCash, a wallet in the Philippines, within seconds, with Standard Chartered as the settlement bank.

#### J.P. Morgan’s Deposit Token

J.P. Morgan announced JPM Coin in 2019, initially to provide institutional clients with round-the-clock payments and settlement on its own permissioned blockchain. In November 2024, it renamed its blockchain business from Onyx to Kinexys. The product on its permissioned blockchain is now called Blockchain Deposit Accounts.

In November 2025, J.P. Morgan launched a [US dollar deposit token](https://www.jpmorgan.com/payments/newsroom/jpm-coin-usd-deposit-token-institutional-clients) for institutional clients on Base, a public blockchain, under the name JPM Coin (ticker JPMD). It [extended the token to Ethereum](https://www.jpmorgan.com/payments/newsroom/jpm-coin-live-on-ethereum) in October 2026. The token represents a client’s deposit at the bank and can be transferred only between vetted parties, which distinguishes it from stablecoins such as USDT and USDC.

#### Central Bank Experiments and Other Payment Services

Project Ubin (2016–2020), led by the Monetary Authority of Singapore, tested blockchain for interbank payments, securities settlement, and cross-border payments in multiple currencies. Project Stella (2016–2020), a joint effort by the Bank of Japan and the European Central Bank, compared distributed ledgers with conventional real-time gross settlement (RTGS) systems. Both were research projects that did not go directly into production.

Stablecoins have become the main tool for on-chain payments. They are used for exchange settlement, cross-border remittances, and moving corporate funds. For the types and risks, see “[Other Applications](others.md).” Ripple and similar companies provide cross-border payment networks to banks and payment institutions. SBI Remit, a remittance company in Japan’s SBI Group, uses Ripple’s services with a cryptocurrency as a bridge between fiat currencies.

### Post-Trade Processing of Securities

A securities transaction has two stages: execution and post-trade processing. High-performance systems execute trades, processing tens of thousands of orders per second or more, which is generally beyond the reach of public blockchains. Post-trade processing includes clearing (calculating what each party owes), settlement (transferring securities and funds), and custody. It involves repeated reconciliation among many institutions, making it a better candidate for a shared ledger.

A [paper](https://www.ecb.europa.eu/pub/pdf/scpops/ecbop172.en.pdf) published by the European Central Bank in 2016 argued that distributed ledgers could reduce reconciliation costs, streamline post-trade processes, and make better use of collateral. It also concluded that institutions would still have to perform certain post-trade processes whatever technology was used, and that the technology was still at an early stage.

Later experience confirmed how hard it is to replace core infrastructure:

* **Nasdaq Linq**: A blockchain platform launched by Nasdaq in 2015 to record private shares of unlisted companies. The first issuance was completed at the end of that year. It was not used for trading on public markets.
* **Australian Securities Exchange (ASX)**: In 2017, ASX decided to replace CHESS, its clearing and settlement system, with distributed ledger technology from Digital Asset. After repeated delays, it halted the project in November 2022 and wrote off about A$250 million. It is now replacing CHESS in stages with a product from Tata Consultancy Services (TCS).
* **tZERO**: Founded by the US online retailer Overstock around the idea that “the trade is the settlement,” tZERO now runs a regulated alternative trading system for tokenized securities.

Attention has more recently shifted to tokenizing existing securities. In October 2026, the US Depository Trust & Clearing Corporation (DTCC) [launched a tokenization service](https://www.dtcc.com/press-releases/2026/dtcc-tokenization-service-goes-live) that lets eligible participants convert certain securities held by its depository subsidiary into on-chain tokens. For more, see “[Tokenizing Real-World Assets](../15_frontiers/rwa.md).”

### Supply Chain Finance

In supply chain finance, banks usually provide financing to upstream and downstream companies on the strength of genuine trade and a core company’s credit. The main practical difficulties are:

* Suppliers wait a long time to be paid and face cash flow pressure, but smaller ones lack collateral. Banks are usually willing to finance only a core company’s direct suppliers and distributors.
* A chain can include dozens or even hundreds of companies. Banks struggle to verify trades several tiers away, and bills and contracts may be forged.
* If the core company runs into trouble, the risk spreads along the chain.

A common consortium blockchain approach is for the core company to issue electronic receivables certificates. Suppliers can split a certificate and transfer part of it to their own suppliers or use it to obtain bank financing. Every transfer is signed, timestamped, and traceable. Piaolian (“Bill Chain”), launched in March 2017 and first piloted in Jiangxi Province, helped small and medium-sized enterprises (SMEs) obtain financing against small bank acceptance bills.

Blockchain cannot guarantee that the underlying trade was genuine. Yijian (Easy Visible) launched a blockchain supply chain finance platform in 2017 that served multiple industries. The China Securities Regulatory Commission later [found](https://www.csrc.gov.cn/csrc/c101928/c7402396/content.shtml) false statements in the company’s annual reports for 2015 through 2020. The company had forged contracts and corporate seals and fabricated payment-agency and factoring business. Its shares were delisted in June 2022.

In April 2025, the PBOC and five other authorities issued [new rules for supply chain finance](https://www.gov.cn/zhengce/zhengceku/202505/content_7022105.htm) that took effect on June 15. Electronic receivables certificates should generally be payable within six months and must be payable within one year. They must be based on genuine trade. Platforms that provide information services may not offer payment settlement, guarantees, factoring, or loans without a license, nor may they pool funds. The provisions on electronic receivables certificates have a two-year transition period.

### Tax Services

Value-added tax invoices are prone to false issuance and duplicate reimbursement, and tax authorities, companies, and banks lack shared information. Recording the issuance, transfer, and reimbursement of invoices on a shared ledger helps confirm that an invoice is unique and has not already been claimed.

On August 10, 2018, a restaurant in Shenzhen’s Guomao Building issued China’s first blockchain-based electronic invoice in a project led by the Shenzhen tax authority with technology from Tencent. By 2021, Shenzhen had issued more than 47 million. In December 2024, China began nationwide use of fully digital electronic invoices issued through the tax authority’s unified platform.

### Crowdfunding

In an initial coin offering (ICO), a project raises money by selling newly issued tokens to the public, usually in exchange for bitcoin or ether. ICOs bypassed conventional securities issuance, so they were quick and had low barriers to entry, which also made them easy to abuse for fraud.

The first ICO is generally considered to be the Mastercoin crowdfunding campaign that began at the end of July 2013 and raised about 4,700 bitcoins. In 2014, Ethereum funded its development by selling ether. The DAO raised ether worth about $150 million at the time in 2016 and was then attacked. For what happened, see “[Lessons from Failed Projects](failure.md).”

ICOs surged in 2017. Estimates of the total raised that year range from $3.7 billion to about $10 billion, depending on the methodology. Many projects had only a white paper and no usable product. In early 2018, Telegram raised about $1.7 billion by selling accredited investors the right to future tokens. After the US Securities and Exchange Commission (SEC) sued, the two sides settled in 2020. Telegram [returned more than $1.2 billion to investors](https://www.sec.gov/news/press-release/2020-146) and paid an $18.5 million penalty.

Regulators soon tightened oversight:

* **United States**: In July 2017, the SEC published its investigative report on The DAO. It found that The DAO’s tokens were securities and that their issuance and trading had to comply with securities laws. Many unregistered token offerings have since faced enforcement action.
* **China**: In September 2017, the PBOC and six other authorities declared token fundraising to be, in essence, unauthorized illegal public financing and ordered it to stop immediately. In February 2026, eight authorities [issued a notice](https://www.csrc.gov.cn/c100028/c7614318/content.shtml) replacing a 2021 notice. It reaffirmed that activities such as exchanging virtual currencies and raising funds through tokens are illegal financial activities and strictly prohibited in mainland China. Article 9 of China’s Securities Law also requires public offerings of securities to be registered and prohibits unregistered public offerings.

Where such activity is allowed, tokenized fundraising has gradually shifted to offerings made under securities rules and limited to qualified investors.

### Decentralized Exchanges

Centralized exchanges hold users’ assets and match trades, so users must trust that an exchange will not misuse their assets or be hacked. Decentralized exchanges (DEXs) let users trade directly from their own wallets through smart contracts. By how they handle orders, they fall into three broad types:

* **On-chain order books**: Orders and trades are both recorded on the blockchain, as in Stellar’s built-in exchange. The rules are transparent, but every order uses on-chain resources, and others may front-run public orders.
* **Off-chain order books with on-chain settlement**: Orders are matched off-chain, and only completed trades are recorded on-chain, as in the 0x protocol and early versions of dYdX. This saves fees, but matching depends on an operator.
* **Automated market makers (AMMs)**: Users trade against a pool of funds in a contract, and a formula determines the price, as in Uniswap and Bancor. Liquidity providers (LPs) deposit the funds and earn fees. They may suffer impermanent loss when prices move sharply.

DEXs reduce custody risk, but contract vulnerabilities, thin liquidity, front-running, and fake tokens remain risks. For the main protocols, pricing mechanisms, and risks, see “[DeFi Protocols and Applications](../12_web3/defi.md).”
