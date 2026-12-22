## Tokenizing Real-World Assets

Real-world asset (RWA) tokenization uses legal documents and smart contracts to represent off-chain assets, such as government bonds, fund shares, stocks, private credit, gold, and real estate interests, as tokens that can be transferred and settled on-chain. Whether a token represents ownership, a right to income, or a claim against the issuer depends on the offering documents, custody arrangements, and local law, not on the token’s name.

According to [RWA.xyz](https://app.rwa.xyz/) in late December 2026, tokenized assets that can move between wallets were worth about $41.4 billion, excluding stablecoins. US Treasury products accounted for about $15.2 billion, credit for $7.7 billion, commodities for $7.2 billion, and stocks for $3.7 billion. The site separately counts [tokens that cannot leave the issuing platform](https://docs.rwa.xyz/frameworks/tokenization-type) as “represented” assets, worth about $272.4 billion; there, the blockchain serves mainly for recordkeeping and reconciliation. Any market size figure should state whether it includes these assets and stablecoins.

In 2022, [Boston Consulting Group and ADDX](https://www.ledgerinsights.com/bcg-addx-estimate-asset-tokenization-to-reach-16-trillion-by-2030/) estimated that the tokenization of illiquid assets could reach about $16 trillion by 2030. That is a scenario projection and far above the actual figures here.

### Why Tokenize Assets? The Core Value Proposition

* **Smaller minimum holdings**: Assets such as commercial real estate and private equity can be divided into smaller shares, reducing the amount needed for one investment. Whether an active secondary market develops still depends on transfer restrictions, trading venues, and the number of buyers. Tokenization does not create liquidity by itself.
* **Simpler settlement and reconciliation**: The US securities market [moved from T+2 to T+1](https://www.sec.gov/files/rules/final/2023/34-96930.pdf) on May 28, 2024. Tokenization can settle securities and cash in the same process and reduce reconciliation between parties. Whether settlement is truly real-time depends on the payment method, custody arrangements, and legal settlement finality.
* **Use in on-chain finance**: Tokenized Treasuries and money market funds can serve as collateral or hold idle cash. They usually come with identity checks, transfer allowlists, and redemption windows, so they do not circulate as freely as USDC or DAI.

### Main RWA Segments and Examples

#### 1. Stablecoins and Tokenized Treasuries

Fiat-backed stablecoins are supported by reserves such as cash, deposits, and short-term government debt. They are RWAs in a broad sense but are usually counted separately. The [GENIUS Act section](genius_act.md) covers the regulatory requirements.

Tokenized Treasury products differ widely in eligible investors and legal structure:

* **BlackRock BUIDL**: Launched with Securitize in 2024, with its first share class on Ethereum. [Digital asset security tokens represent the fund shares](https://www.sec.gov/Archives/edgar/data/2094496/000121390026042685/ea026411904ex10-9.htm). It is open only to US qualified purchasers and has [about $2.3 billion in assets and about 100 holders](https://app.rwa.xyz/assets/BUIDL).
* **Ondo OUSG**: Available to qualified investors who have completed onboarding. It [invests in funds from BlackRock, Franklin Templeton, and other managers](https://docs.ondo.finance/qualified-access-products/ousg/overview) and holds bank deposits and USDC for liquidity.
* **Ondo USDY**: A [tokenized note](https://docs.ondo.finance/general-access-products/usdy/overview) issued by a British Virgin Islands company, secured by short-term US Treasuries and bank deposits, and offered only to eligible investors outside the United States.

#### 2. Private Credit

On-chain credit protocols pool stablecoins and lend them to companies or institutions. The main risks are off-chain: whether borrowers repay and whether collateral can be sold.

* **Centrifuge**: It began with pools of assets such as invoices and mortgages. It now mainly issues tokenized funds for asset managers, such as [JAAA, a fund that invests in AAA-rated collateralized loan obligations](https://app.rwa.xyz/assets/JAAA).
* **Maple Finance**: Its lending arm underwrites loans to [crypto institutions that post digital assets as collateral](https://docs.maple.finance/syrupusdc-usdt-usdg-for-lenders/introduction).
* **Goldfinch**: It made about $100 million in loans without requiring full digital asset collateral. Several borrower pools later ran into serious repayment problems. A [June 2026 governance proposal](https://gov.goldfinch.finance/t/gip-87-maintenance-mode-of-goldfinch-operations-and-wind-down-goldfinch-prime/2202) called for a maintenance mode limited to collecting on existing loans, and its newer product, Goldfinch Prime, has since [stopped accepting deposits](https://www.goldfinch.finance/).

#### 3. Securities Market Infrastructure

After receiving a no-action letter from SEC staff, the US securities depository DTC [launched a tokenization service](https://www.dtcc.com/press-releases/2026/dtcc-tokenization-service-goes-live) on October 28, 2026. It covers [Russell 1000 stocks, ETFs tracking major indices, and US Treasuries](https://www.marketsmedia.com/dtcc-tokenization-service-goes-live/). Such a service creates on-chain records for securities already in custody. It differs from third-party tokens that only track a stock’s price.

#### 4. Gold and Real Estate

* **Gold tokens**: Each [PAXG](https://www.paxos.com/assets/paxg) or XAUT token corresponds to one troy ounce of London Good Delivery gold. Paxos holds the gold for PAXG, while XAUT bars are stored in Switzerland. Physical delivery has minimums; for XAUT it is [430 tokens](https://app.rwa.xyz/assets/XAUT). Check the custodian, proof of reserves, redemption fees, and issuer credit.
* **Real estate tokens**: Projects usually hold property through a limited liability company (LLC) and issue tokens representing interests in it. RealT shows how much depends on off-chain management. In July 2025, Detroit sued over housing violations at hundreds of its properties, and [a court restricted its rent collection](https://detroitmi.gov/news/city-scores-major-win-tenants-living-troubled-real-token-properties-are-subject-sweeping-lawsuit). In April 2026, about 700 properties [were placed under a court-approved fiduciary](https://www.michiganpublic.org/economy/2026-05-02/crypto-real-estate-company-cedes-control-of-portfolio-to-third-party). The tokens can still be transferred on-chain, but a contract cannot collect the rent or repair the houses.

### Main Obstacles and Responses

#### 1. Recognition of Rights and Cross-Border Enforcement

A blockchain can record who holds a token, but it cannot replace property registries, securities registries, custody agreements, or court enforcement. If the underlying asset defaults or the issuer goes bankrupt, token holders’ rights depend on the offering documents, asset segregation, and local law.

Most major jurisdictions apply existing law according to a token’s economic substance:

* **United States**: A tokenized security is still a security, subject to the Securities Act of 1933, the Securities Exchange Act of 1934, and state securities laws. Issuers often rely on the Regulation D exemption for private offerings or the Regulation S exemption for offshore offerings. A January 2026 [SEC staff statement](https://www.cooley.com/news/insight/2026/2026-02-04-statement-on-tokenized-securities) distinguishes tokens sponsored by the issuer from those sponsored by third parties; holders of the latter also bear the third party’s credit risk.
* **European Union**: Tokens that qualify as financial instruments fall under securities rules such as MiFID II, not MiCA.
* **United Kingdom**: The Financial Services and Markets Act 2000 and Financial Conduct Authority rules apply.
* **Singapore**: Tokens that are capital markets products fall under the Securities and Futures Act, as set out in the Monetary Authority of Singapore’s [tokenization guide](https://www.mas.gov.sg/regulation/guidelines/guide-on-tokenisation-of-cmps).
* **Hong Kong, China**: The Securities and Futures Ordinance applies. In April 2026, the Securities and Futures Commission [allowed secondary trading of tokenized authorized funds](https://apps.sfc.hk/edistributionWeb/gateway/EN/news-and-announcements/news/doc?refNo=26PR174), and the first products began trading in October.
* **Japan**: Security tokens fall under the Financial Instruments and Exchange Act.
* **Mainland China**: A February 2026 [notice from eight agencies](https://www.pbc.gov.cn/tiaofasi/144941/3581332/2026020619591971323/index.html) prohibits RWA tokenization and related intermediary and IT services within mainland China, except for approved activity on designated financial infrastructure. Overseas tokenization based on domestic assets requires approval from, or filing with, the relevant authorities.

#### 2. Verifying Off-Chain Assets

A smart contract cannot tell whether collateral, a custody account, or rental income actually exists. It relies on audit reports, custody attestations, proof of reserve (PoR), and oracles for data. Proof of reserve makes assets easier to verify, but does not replace asset segregation, legal custody, or ongoing audits.

### References

- [RWA.xyz classification and methodology](https://docs.rwa.xyz/frameworks/tokenization-type)
- [SEC final rule on the T+1 settlement cycle](https://www.sec.gov/files/rules/final/2023/34-96930.pdf)
- [DTCC announcement of its tokenization service](https://www.dtcc.com/press-releases/2026/dtcc-tokenization-service-goes-live)
- [Monetary Authority of Singapore tokenization guide](https://www.mas.gov.sg/regulation/guidelines/guide-on-tokenisation-of-cmps)
