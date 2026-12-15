## Central Bank Digital Currency (CBDC)

As the digital economy grows and cryptoasset technology evolves, many central banks continue to study central bank digital currencies (CBDCs). CBDCs generally fall into two categories. **Retail CBDCs** serve the public’s everyday payment needs, while **wholesale CBDCs** support clearing and settlement among financial institutions. Whether a CBDC serves as a digital form of cash (M0) depends on each central bank’s institutional design.

Among the countries exploring CBDCs, China was one of the first to launch large-scale retail pilots with its digital renminbi (e-CNY). This section examines the technical architecture and design principles of a retail CBDC using the e-CNY design described in the People’s Bank of China’s 2021 white paper.

### What Is the Digital Renminbi (e-CNY)?

The digital renminbi is a digital form of legal tender issued by the People’s Bank of China (PBOC). Designated operators help run the system and provide exchange services to the public. The e-CNY has the same value as physical renminbi, has legal tender status, and is intended primarily as a retail CBDC.

Unlike decentralized cryptoassets such as bitcoin, CBDCs are issued by central banks or backed by central bank liabilities. Their institutional status differs from that of private cryptoassets. The PBOC designed the e-CNY primarily as a form of M0. It is a central bank liability and pays no interest. Third-party services such as Alipay and WeChat Pay primarily provide payment tools and account systems, with underlying funds held as commercial bank deposits, customer reserve funds, or similar arrangements.

### Core Design: A Two-Tier Operating System

To make full use of existing financial infrastructure, encourage commercial banks to participate, and avoid financial disintermediation, the e-CNY uses a **two-tier operating system involving the central bank and commercial banks**.

1.  **First tier (issuance)**: **People’s Bank of China**.
    *   The PBOC issues and retires e-CNY, builds systems for interoperability, and manages information.
    *   The central bank plays the central role, sets technical standards, safeguards the system, and sits at the top of the chain of trust.

2.  **Second tier (circulation)**: **Designated operators**.
    *   These primarily include state-owned commercial banks such as Industrial and Commercial Bank of China, Agricultural Bank of China, Bank of China, China Construction Bank, Bank of Communications, and Postal Savings Bank of China, as well as selected online banks such as MYbank and WeBank.
    *   They provide exchange services to the public, develop digital wallet applications, and manage the circulation of e-CNY.

### Technical Architecture: A Hybrid Approach

The e-CNY design does not prescribe a single technology. It uses a hybrid architecture that **combines stable and agile systems**.

*   **Core system (transaction processing)**: To handle the high volume of concurrent retail transactions, the core transaction registry uses a proven **centralized architecture** rather than relying entirely on blockchain. Current blockchain performance still falls short of the demands of nationwide, real-time retail payments.
*   **Supporting systems and specific use cases**: Blockchain technology is used primarily to verify the authenticity of e-CNY, trace transactions, and support **smart contracts** for applications such as targeted fund disbursements and supply chain finance. It helps keep information immutable and traceable.

### Key Features

#### 1. Managed Anonymity

The e-CNY follows the principle of “anonymity for small payments and traceability under the law for large payments.”
*   **Anonymity for small payments**: Members of the public can open a Category 4 wallet with just a mobile phone number and use it for small payments. Transaction information is kept confidential from merchants and third-party platforms to protect user privacy.
*   **Traceability for large payments**: The central bank has the legal authority to trace and monitor large, suspicious transactions to prevent crimes such as telecommunications fraud, money laundering, and terrorist financing.
*   This approach balances personal privacy with efforts to combat financial crime.

#### 2. Dual Offline Payments

The e-CNY supports **dual offline payments** through near-field communication (NFC) and trusted execution environment (TEE) technology on smartphones. As with cash, the payer and payee can complete a transaction even when neither phone has a network signal, for example, in a basement, in a remote area, or during a natural disaster. This substantially improves the payment system’s resilience and accessibility.

#### 3. Programmability (Smart Contracts)

The e-CNY supports smart contracts. This innovative feature allows payment conditions to be programmed directly into the currency.
*   **Targeted payments**: For example, a government subsidy to a business can be restricted to purchases of production inputs to prevent misuse of funds.
*   **Prepaid fund management**: When consumers purchase gym memberships or training sessions, a smart contract can hold the funds and release a payment to the merchant after each visit or session. This prevents merchants from disappearing with customers’ money.

### Cross-Border Payments: Project mBridge

Beyond domestic retail payments, cross-border payments are another major area of CBDC research. The PBOC has participated in **Project mBridge (Multiple CBDC Bridge)**. The Bank for International Settlements (BIS) Innovation Hub and several central banks initially led the project together. It tests wholesale CBDCs for cross-border payments and foreign exchange transactions between commercial banks.

Traditional cross-border payments often pass through several correspondent banks, making the process slow, expensive, and difficult to track. mBridge uses distributed ledger technology (DLT) to explore how central banks and commercial banks in different jurisdictions could settle transactions on a single platform. The goal is to make cross-border payments faster, less expensive, and more transparent. Publicly available information does not support claims that the system operates at “zero cost” or has already entered large-scale commercial use.

According to public disclosures, the BIS reported that its 2022 pilot involved 20 banks and 164 real-value payment and foreign exchange transactions totaling more than $22 million. In 2024, the Hong Kong Monetary Authority announced that the project had reached the minimum viable product (MVP) stage. It said participating commercial banks had conducted real-value transactions on the MVP platform in preparation for a formal launch. The project is therefore best understood as an interim pilot of cross-border settlement using wholesale CBDCs.

### Global Overview of CBDC Development

CBDCs have become a major topic in financial technology worldwide. Progress varies across major economies:

*   **China (e-CNY)**: One of the first CBDCs to enter large-scale retail pilots, the e-CNY has been used for retail payments, government services, and transportation in multiple locations. For official statistics and their scope, consult the PBOC’s periodic disclosures.
*   **European Union (digital euro)**: In October 2025, the European Central Bank (ECB) announced that it had completed the preparation phase and moved to the next phase. Once the relevant legislation passes, the ECB Governing Council will make the final decision on whether and when to issue a digital euro. Under the ECB’s assumptions, if EU co-legislators adopt the regulation in 2026, a pilot and initial transactions could begin in 2027. The Eurosystem aims to be ready for a potential first issuance in 2029.
*   **United States**: The Federal Reserve has taken a relatively cautious approach, focusing on research and evaluation. Although its **FedNow** instant payment system is not a CBDC, it reflects the Federal Reserve’s emphasis on modernizing payment systems.
*   **The Bahamas (Sand Dollar)**: In 2020, the Bahamas became the first country to officially issue a retail CBDC.
*   **Nigeria (eNaira)**: Africa’s first CBDC launched in 2021 to improve financial inclusion.

According to the BIS’s 2024 survey, published in 2025, 91% of the 93 central banks surveyed were exploring retail CBDCs, wholesale CBDCs, or both. Progress, intended uses, and designs varied considerably across jurisdictions.
