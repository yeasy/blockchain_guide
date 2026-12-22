## The GENIUS Act and the US Federal Framework for Stablecoins

### Overview and Background

The GENIUS Act (Guiding and Establishing National Innovation for U.S. Stablecoins Act, [Public Law 119-27](https://www.govinfo.gov/content/pkg/PLAW-119publ27/html/PLAW-119publ27.htm)) is the first federal stablecoin law in the United States. It sets out who may issue payment stablecoins, which assets may back them, how holders redeem them, and who supervises issuers. The bill passed [the Senate by 68 to 30](https://www.senate.gov/legislative/LIS/roll_call_votes/vote1191/vote_119_1_00318.htm) and [the House by 308 to 122](https://clerk.house.gov/Votes/2025200). It was signed on July 18, 2025, and takes effect on January 18, 2027.

#### Historical Context and Necessity

The United States previously had no federal law written for stablecoins. Issuers operated mainly under state money transmitter or trust licenses, with different reserve assets, disclosure schedules, and redemption terms. The 2022 collapse of TerraUSD also exposed the risks of algorithmic stablecoins: it relied on a companion token to hold its peg and was not fully backed by fiat reserves.

#### Legislative and Implementation Timeline

The Act takes effect on the earlier of two dates: 18 months after enactment, or 120 days after the primary federal regulators issue final rules. The Office of the Comptroller of the Currency (OCC) issued the first final rule on October 21, 2026. Because 120 days from then falls after the 18-month mark, the Act takes effect on January 18, 2027. It also required the agencies to finish their rules by July 18, 2026, but no federal agency met that deadline.

```mermaid
timeline
    title GENIUS Act Legislation and Implementation
    June-July 2025 : Passed by the Senate and the House
                   : Signed into law on July 18
    December 2025 to September 2026 : Agencies publish proposed rules
    July 18, 2026 : Statutory rulemaking deadline, missed by the federal agencies
    October 21, 2026 : OCC issues its final rule
    December 14, 2026 : FDIC final rule published in the Federal Register
                      : OCC begins accepting applications and waiver requests
    January 18, 2027 : The Act and the OCC and FDIC rules take effect
    July 18, 2028 : Service providers may offer only payment stablecoins from permitted or registered issuers
```

Progress differs by agency:

| Agency | Main entities covered | Status of rules |
|--------|-----------------------|-----------------|
| OCC | Subsidiaries of national banks, federal qualified nonbank issuers, foreign issuers | [Final rule](https://www.federalregister.gov/documents/2026/10/23/2026-21706/implementing-the-guiding-and-establishing-national-innovation-for-us-stablecoins-act-for-the) adds 12 CFR part 15 |
| Federal Deposit Insurance Corporation (FDIC) | Subsidiaries of the depository institutions it supervises | [Final rule](https://www.federalregister.gov/documents/2026/12/14/2026-25361/approval-requirements-for-issuance-of-payment-stablecoins-by-subsidiaries-of-fdic-supervised-insured) adds 12 CFR part 350, combining the application and prudential proposals |
| Federal Reserve | Subsidiaries of the depository institutions it supervises | [Implementing rules](https://www.federalregister.gov/documents/2026/09/29/2026-19860/implementing-the-federal-reserve-boards-responsibilities-under-the-genius-act) and application procedures proposed; comment period closed on November 30, 2026 |
| National Credit Union Administration (NCUA) | Subsidiaries of insured credit unions | Proposals in February and [May 2026](https://www.federalregister.gov/documents/2026/05/18/2026-09915/implementing-the-guiding-and-establishing-national-innovation-for-us-stablecoins-act-for-the), not yet final |
| Treasury | What counts as issuing and selling; recognition of state regimes | [Issuance, offer, and sale rule](https://www.federalregister.gov/documents/2026/08/18/2026-16796/genius-act-regulations-on-payment-stablecoin-issuance-offer-and-sale) proposed; [state certification procedures](https://www.federalregister.gov/documents/2026/09/30/2026-19966/forms-and-procedures-for-review-of-state-certifications-by-the-stablecoin-certification-review) issued as an interim final rule |
| FinCEN, OFAC, and others | Anti-money laundering, sanctions compliance, customer identification | [Proposals](https://www.federalregister.gov/documents/2026/04/10/2026-06963/permitted-payment-stablecoin-issuer-anti-money-launderingcountering-the-financing-of-terrorism) from April to June 2026, not yet final |

Once the Act is in effect, issuing a payment stablecoin in the United States without approval will generally carry criminal penalties. The OCC is [accepting applications and waiver requests](https://occ.gov/news-issuances/news-releases/2026/nr-occ-2026-115.html). An issuer with an application pending on the effective date may apply for a waiver of up to 12 months. The OCC generally expects to waive only the prior approval requirement, and only for issuers already operating in the United States; it has found no general reason to waive other requirements. Regulators must decide within 120 days of receiving a substantially complete application; if they do not, the application is deemed approved.

---

### Core Provisions

#### 1. Reserve Requirements

##### 1.1 100% Full Reserve Requirement

An issuer must hold identifiable reserve assets worth at least as much as its outstanding stablecoins:

```text
Total value of reserve assets ≥ Total stablecoins outstanding
```

For example, 100 million stablecoins with a face value of $1 require at least $100 million in reserves.

##### 1.2 Eligible Reserve Assets

Section 4 of the Act limits reserves to:

- US currency and balances held at a Federal Reserve Bank
- Demand deposits at insured depository institutions
- US Treasury securities issued with a maturity of 93 days or less, or with 93 days or less remaining
- Overnight repurchase and reverse repurchase agreements backed by Treasuries
- Government money market funds invested solely in the assets above
- Other similarly liquid federal government-issued assets approved by the regulator
- Tokenized forms of these assets that comply with the law, except for repurchase and reverse repurchase agreements

Corporate bonds, equities, and crypto assets are not on the list. Reserves generally may not be pledged or reused, with a few exceptions such as meeting redemption liquidity needs.

##### 1.3 Concentration and Liquidity

The Act sets no percentages for individual asset classes and leaves the details to regulators. The OCC rule requires at least 5% of reserves to be held as demand deposits or Federal Reserve Bank balances and limits exposure to any one counterparty to 40% of reserves. The FDIC uses the same 40% limit. Exposure to the US government and centrally cleared repos are exempt from the limit.

#### 2. Audit and Reporting Standards

##### 2.1 Monthly Reserve Disclosure and Examination

Each month, an issuer must publish on its website the number of stablecoins outstanding and the amount, composition, average maturity, and custody location of its reserves. A registered public accounting firm must examine the previous month-end report, and the chief executive and chief financial officers must certify its accuracy to the regulator. Knowingly certifying a false report is a crime.

##### 2.2 Annual Financial Audit

A monthly examination is not a financial statement audit. An issuer with more than $50 billion outstanding that does not already file periodic reports under US securities law must also prepare and publish audited annual financial statements.

##### 2.3 On-Chain Reporting

The Act does not require real-time on-chain reporting. During rulemaking, the OCC received suggestions that on-chain proofs should satisfy the reserve requirements. Its final rule still relies on monthly public disclosure, confidential weekly reports, and quarterly financial reports. Issuers may publish proof of reserves voluntarily, but not as a substitute for these reports.

#### 3. Licensing and Authorization

##### 3.1 Types of Permitted Issuers

- **Subsidiaries of insured depository institutions**, approved by the parent institution’s federal regulator.
- **Federal qualified issuers**, which include nonbanks, uninsured national banks, and federal branches of foreign banks, approved by the OCC.
- **State qualified issuers**, which may choose state supervision while they have no more than $10 billion outstanding, provided the state regime is found substantially similar to the federal framework. Above that size, an issuer must move to the federal framework within 360 days or stop issuing new coins, unless the regulator grants a waiver.

A public company whose main business is not financial also needs a unanimous vote of the Stablecoin Certification Review Committee.

##### 3.2 Capital and Liquidity Requirements

The Act authorizes regulators to set capital requirements that reflect an issuer’s business model and risk profile. The OCC and FDIC final rules both require minimum capital of at least $5 million and require a separate operational backstop equal to 12 months of total expenses.

##### 3.3 Disqualification Criteria

A person convicted of a felony involving insider trading, embezzlement, cybercrime, money laundering, terrorist financing, or financial fraud may not serve as an officer or director of an issuer. A regulator may deny an application only if it finds the applicant’s activities unsafe or unsound. Issuing on an open public blockchain is not by itself a ground for denial.

#### 4. Legal Status

##### 4.1 How Payment Stablecoins Differ from Deposits, Securities, and Commodities

A **payment stablecoin** is a digital asset used for payment or settlement. Its issuer is obligated to redeem it for a fixed amount of money and represents that it will maintain a stable value. Payment stablecoins from permitted issuers are not securities under federal securities law or commodities under the Commodity Exchange Act.

| Attribute | Traditional deposit | Payment stablecoin |
|-----------|---------------------|--------------------|
| Federal insurance or guarantee | FDIC or NCUA insurance up to the limit | None, and issuers may not suggest otherwise |
| Interest | Allowed | Issuers may not pay interest or yield solely for holding, using, or retaining the stablecoin |
| Issuer insolvency | Handled under deposit insurance and bank resolution rules | Holders have a priority claim on the reserves |
| Supervisor | Federal or state banking regulator | Federal or state stablecoin regulator, depending on the issuer |

The interest ban applies to issuers. The Act does not say whether trading platforms may offer rewards to their users. The OCC’s proposal would have presumed that certain arrangements between issuers and their affiliates or related third parties violated the ban; the final rule drops that presumption in favor of case-by-case supervision. Stablecoin yield was also one of the disputes behind the CLARITY Act, a digital asset market structure bill that has [stalled in the Senate](https://www.orrick.com/en/Insights/2026/10/The-CLARITY-Act-Stalls-in-the-Senate-Whats-Next-for-Digital-Asset-Regulation).

##### 4.2 Holder Rights

- **Redemption**: An issuer must publish its redemption policy and fees, and give at least seven days’ notice of fee changes. OCC and FDIC rules require redemption within two business days of a request, although the issuer may complete customer checks first. If redemption requests exceed 10% of the outstanding amount within 24 hours, the issuer must notify its regulator and may request an extension.
- **Priority in insolvency**: Holders’ claims on the required reserves rank ahead of those of other creditors. If the reserves fall short, the unpaid part also has priority against the bankruptcy estate. This does not guarantee full repayment.
- **Disclosure**: Holders can review the monthly reserve reports, redemption policy, and fees.

##### 4.3 Cross-Border Provisions

A foreign issuer whose stablecoin is offered through US digital asset service providers must meet four conditions: Treasury has found its home regime comparable to the US regime; it is registered with the OCC; it holds enough reserves at US financial institutions to meet demand from US customers; and its home country is neither subject to comprehensive US sanctions nor designated a primary money laundering concern. It must also be able to comply with lawful US orders, such as freezes and seizures.

Service providers have a transition period after the Act takes effect. The full ban on offering stablecoins from nonqualifying issuers to people in the United States begins on July 18, 2028. Restrictions on foreign stablecoins that cannot comply with lawful orders apply from the effective date.

---

### Impact on Major Stablecoins

According to [DefiLlama](https://defillama.com/stablecoins), about $280 billion of dollar stablecoins were outstanding in the second half of December 2026. USDT accounted for about $170 billion and USDC for about $69 billion, or roughly 85% together.

#### 1. USDT (Tether)

USDT is issued from outside the United States. Its [reserves at the end of September 2026](https://news.bitcoin.com/finance/tether-reports-1-5b-q3-profit-total-reserves-reach-191-5b/) totaled about $191.5 billion, mostly US Treasuries, but also about $19.1 billion in precious metals, $8.4 billion in bitcoin, and $14.2 billion in secured loans. Those three categories are not eligible reserves under the GENIUS Act. Tether is pursuing two tracks. [USA₮](https://tether.io/news/tether-announces-the-launch-of-usat-the-federally-regulated-dollar-backed-stablecoin-made-in-america/), launched in January 2026, is issued by Anchorage Digital Bank in the United States. USDT continues to circulate worldwide, and the company says it is moving toward compliance.

Tether had previously published only quarterly reserve attestations. In August 2026 it [announced that KPMG had completed its first full financial audit](https://www.theblock.co/news/business/2026-08-13-tether-kpmg-first-full-audit-usdt-clean-opinion-411760), with an unqualified opinion on its 2025 statements.

#### 2. USDC (Circle)

USDC reserves consist mainly of cash, short-dated US Treasuries, and Treasury repos, which is close to what the Act requires. In the EU, Circle’s French subsidiary issues USDC and EURC under an [electronic money institution license](https://www.circle.com/en/pressroom/circle-is-first-global-stablecoin-issuer-to-comply-with-mica-eus-landmark-crypto-law) and holds separate reserves for the [USDC it issues in the European Economic Area](https://www.circle.com/legal/mica-usdc-whitepaper). The same stablecoin therefore has to meet issuer and reserve requirements in two jurisdictions.

#### 3. Other Dollar Stablecoins

Fiat-backed stablecoins such as PYUSD, USDG, and RLUSD need an issuer that has obtained permitted status. USDe is backed by [hedged crypto positions, lending, and other strategies](https://docs.ethena.fi/), which do not meet the reserve requirements for payment stablecoins. BUSD is an earlier example of a project ended by regulatory action: Paxos stopped minting it in February 2023 [on the order of the New York State Department of Financial Services](https://www.dfs.ny.gov/consumers/alerts/Paxos_and_Binance).

---

### The GENIUS Act Compared with the EU’s MiCA

| Dimension | GENIUS Act (United States) | MiCA (European Union) |
|-----------|----------------------------|------------------------|
| **Scope** | Payment stablecoins | E-money tokens (EMTs, pegged to one official currency) and asset-referenced tokens (ARTs) |
| **Supervisor** | OCC, FDIC, Federal Reserve, NCUA, or a state, depending on the issuer | National competent authorities, with the European Banking Authority involved for significant tokens |
| **Issuer** | Subsidiaries of depository institutions, federal or state qualified issuers, registered foreign issuers | EMTs only from credit institutions or electronic money institutions; ART issuers need authorization |
| **Reserves** | Only listed assets such as cash, deposits, and Treasuries of 93 days or less | For EMTs, at least 30% in separate accounts at credit institutions, with the rest in low-risk, highly liquid assets |
| **Redemption** | Timely; generally no more than two business days under OCC and FDIC rules | EMT holders may redeem at par at any time |
| **Interest** | Issuers may not pay it | EMT issuers and crypto-asset service providers may not pay it |
| **Cross-border** | Foreign issuers must register and come from a comparable regime | Authorization allows business across EU member states |
| **Application** | Takes effect on January 18, 2027 | Stablecoin provisions since June 30, 2024, the rest since December 30, 2024; transition for service providers ended by July 1, 2026 |

The MiCA column is based on Articles 16, 48 to 54, 143, and 149 of the [regulation](https://eur-lex.europa.eu/eli/reg/2023/1114/oj).

---

### Stablecoin Regulation Worldwide

| Jurisdiction | Status |
|--------------|--------|
| Canada | The [Stablecoin Act](https://www.parl.ca/DocumentViewer/en/45-1/bill/C-15/royal-assent) received royal assent on March 26, 2026; its provisions come into force on dates still to be set. Issuers that are not financial institutions must register with the Bank of Canada, hold sufficient high-quality liquid assets, redeem at par, and pay no interest |
| United Kingdom | The Financial Conduct Authority (FCA) published [final stablecoin issuance rules](https://www.fca.org.uk/publications/policy-statements/cryptoasset-regime) in June 2026; the new regime starts on October 25, 2027 |
| Singapore | The Monetary Authority of Singapore (MAS) settled its framework in August 2023. It covers single-currency stablecoins issued in Singapore and pegged to the Singapore dollar or a G10 currency. MAS consulted on [implementing legislation](https://www.mas.gov.sg/news/media-releases/2026/mas-consults-on-legislative-amendments-to-implement-stablecoin-regulatory-framework) in September 2026 |
| Hong Kong, China | The Stablecoins Ordinance took effect on August 1, 2025. The Hong Kong Monetary Authority [granted the first licenses](https://www.hkma.gov.hk/eng/news-and-media/press-releases/2026/04/20260410-4/) on April 10, 2026, to Anchorpoint Financial Limited and The Hongkong and Shanghai Banking Corporation Limited |
| Japan | Fiat-pegged stablecoins are regulated as “electronic payment instruments” under the Payment Services Act, and intermediaries must register |
| Mainland China | In February 2026, the People’s Bank of China and seven other agencies [reiterated](https://www.pbc.gov.cn/tiaofasi/144941/3581332/2026020619591971323/index.html) that virtual currency business is illegal financial activity, and barred any organization or individual from issuing renminbi-pegged stablecoins overseas without approval |

```mermaid
timeline
    title Milestones in Stablecoin Regulation
    August 2023 : Singapore's MAS settles its stablecoin framework
    June 2024 : MiCA stablecoin provisions start to apply in the EU
    July 2025 : GENIUS Act signed in the United States
    August 2025 : Hong Kong's Stablecoins Ordinance takes effect
    March 2026 : Canada's Stablecoin Act receives royal assent
    April 2026 : Hong Kong grants its first stablecoin issuer licenses
    June 2026 : UK FCA publishes final rules
    January 2027 : GENIUS Act takes effect
    October 2027 : New UK regime starts
```

These regimes take similar approaches to full backing, redemption at par, and issuer licensing. They differ mainly in eligible reserves, access for foreign issuers, and effective dates.

---

### Impact on DeFi

#### 1. Protocols, Front Ends, and Service Providers

The Act regulates issuers and the digital asset service providers that exchange, transfer, or hold assets for customers. Ledger protocols, the development of self-custody software, transaction validation, and participation in liquidity pools do not count as service provider activity. Direct transfers between individuals without an intermediary and transactions through self-custody wallets also fall outside the restrictions in Section 3. Within one DeFi application, the contract deployer, website operator, and custodian may therefore have different obligations, depending on what each of them does.

#### 2. Lending Protocols and Decentralized Exchanges

Lending protocols and liquidity pools often use several stablecoins at once. Beyond price and liquidity, asset selection should consider:

- Whether the issuer has been approved or has an application pending
- Whether the target users can redeem directly or can only sell on the secondary market
- Whether the contract includes freeze or blocklist functions, and what happens if the protocol’s own balance is frozen
- Whether the token is issued natively or wrapped by a cross-chain bridge, which adds bridge risk (see [Cross-Chain Protocols and Interoperability](interoperability.md))

#### 3. DAI and Other Decentralized Stablecoins

The definition of a payment stablecoin requires an issuer that is obligated to redeem for a fixed amount. Users generate DAI by [depositing excess collateral](https://makerdao.com/en/whitepaper/) in the Maker protocol, now called Sky, and can [upgrade it to USDS at 1:1](https://www.theblock.co/news/ecosystems/2024-08-27-makerdao-mkr-sky-dai-stablecoin-usds-313235). DAI has no issuing company in the usual sense, and regulators have not clearly settled whether it falls within the definition.

The Act does not directly ban stablecoins that are not payment stablecoins. It directs Treasury to study their types, reserves, algorithms, and governance risks, including stablecoins that rely solely on another token created by the same originator to hold their price. TerraUSD had this kind of design.

---

### Summary

The GENIUS Act treats a payment stablecoin as a payment instrument issued by a permitted issuer, fully backed by short-term assets, and redeemable at par. The OCC and FDIC have completed their main rules, while those of the Federal Reserve, NCUA, and Treasury, along with the anti-money laundering rules, are still pending. To judge whether a stablecoin can be used in the United States, first check the issuer’s approval status, then its reserve reports, redemption terms, and the version of the token on the chain in question.

---

### References

- [Text of the GENIUS Act](https://www.govinfo.gov/content/pkg/PLAW-119publ27/html/PLAW-119publ27.htm)
- [OCC final rule announcement](https://www.occ.gov/news-issuances/bulletins/2026/bulletin-2026-50.html)
- [OCC guidance on applications and waivers](https://www.occ.gov/news-issuances/bulletins/2026/bulletin-2026-65.html)
- [FDIC final rule](https://www.federalregister.gov/documents/2026/12/14/2026-25361/approval-requirements-for-issuance-of-payment-stablecoins-by-subsidiaries-of-fdic-supervised-insured)
- [Text of the EU MiCA regulation](https://eur-lex.europa.eu/eli/reg/2023/1114/oj)
