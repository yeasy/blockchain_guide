## Central Bank Digital Currencies (CBDCs)

Central bank digital currencies (CBDCs) generally fall into two categories. **Retail CBDCs** serve the public’s everyday payment needs, while **wholesale CBDCs** support clearing and settlement among financial institutions. Whether a CBDC serves as a digital form of cash (M0) depends on each central bank’s design.

China’s digital renminbi (e-CNY) was one of the first CBDCs to enter large-scale retail pilots. This section describes the architecture and design of a retail CBDC, drawing on the People’s Bank of China’s 2021 [white paper](https://www.pbc.gov.cn/goutongjiaoliu/113456/113469/4293590/2021071614200022055.pdf) (in Chinese) and the rules in force since 2026.

### What Is the Digital Renminbi (e-CNY)?

The digital renminbi is a digital form of legal tender issued by the People’s Bank of China (PBOC). Designated operators help run the system and provide exchange services to the public. It has the same value as physical renminbi and has legal tender status.

The 2021 white paper positioned the e-CNY mainly as M0. It was a liability of the central bank to the public and paid no interest. An [action plan](https://www.gov.cn/lianbo/202512/content_7053034.htm) that took effect on January 1, 2026, changed this arrangement:

*   The e-CNY in a customer’s commercial bank wallet is an account-based liability of that bank.
*   Banks pay interest on balances in real-name wallets. The balances are covered by deposit insurance and count toward the deposit base used to calculate required reserves.
*   Participating nonbank payment institutions must hold a 100% e-CNY reserve.

The PBOC describes this as a move from “digital cash” to “digital deposit money.”

### Core Design: A Two-Tier Operating System

To make use of existing financial infrastructure, encourage commercial banks to participate, and avoid financial disintermediation, the e-CNY uses a **two-tier operating system**.

1.  **First tier (issuance)**: The PBOC issues and retires e-CNY, connects the operators’ systems, and manages the wallet ecosystem.
2.  **Second tier (circulation)**: Designated operators open wallets for the public and provide exchange services. Together with other commercial institutions, they handle circulation and retail services. There were originally 10 operators: the six large state-owned commercial banks, China Merchants Bank, Industrial Bank, MYbank, and WeBank. Two rounds of expansion in 2026 [brought the total to 30](https://www.news.cn/20260818/d9654b805b5e456eaae30df0523707f0/c.html).

### Technical Architecture: A Hybrid Approach

The white paper describes a hybrid architecture in which stable and agile systems coexist and centralized and distributed designs are combined.

*   **Core system**: The system runs under the PBOC’s centralized management and uses a distributed, platform-based design to handle growing transaction volumes. The white paper does not name blockchain as part of its technical foundation. “Distributed” here describes the system architecture and does not mean a distributed ledger.
*   **Where blockchain fits**: Blockchain supports peripheral services. The e-CNY International Operation Center, which opened in Shanghai in September 2025, launched a [blockchain service platform](https://www.news.cn/fortune/20250925/cde9c376e1b347809530a97e449dc322/c.html) that relays cross-chain transaction information and provides on-chain e-CNY payments for industry blockchains.

### Key Features

#### 1. Managed Anonymity

The e-CNY follows the principle of “anonymity for small payments and traceability under the law for large payments.”

*   **Anonymity for small payments**: Wallets are graded by the strength of identity verification, and transaction and balance limits vary by grade. By default, users open a wallet of the lowest grade, which requires no identity information.
*   **Traceability for large payments**: Large and suspicious transactions are reported and can be traced under the law to prevent crimes such as telecommunications fraud, money laundering, and terrorist financing.

#### 2. Dual Offline Payments

When neither the payer nor the payee has a network signal, for example in a basement, in a remote area, or during a natural disaster, their devices can still complete a payment through short-range communication.

#### 3. Programmability (Smart Contracts)

The e-CNY can carry smart contracts that do not affect its function as money. They make payments automatically on terms agreed by both parties.

*   **Targeted payments**: For example, a government subsidy to a business can be restricted to purchases of production inputs to prevent misuse of funds.
*   **Prepaid fund management**: When consumers prepay for gym memberships or training sessions, a smart contract can hold the funds and release a payment to the merchant after each visit or session. This prevents merchants from disappearing with customers’ money.

### Cross-Border Payments: Project mBridge

Traditional cross-border payments often pass through several correspondent banks, making the process slow, expensive, and difficult to track. **Project mBridge (Multiple CBDC Bridge)** lets central banks and commercial banks in different jurisdictions settle cross-border payments and foreign exchange transactions in wholesale CBDCs on a shared distributed ledger platform.

The project was developed by the Bank for International Settlements (BIS) Innovation Hub, the Bank of Thailand, the Central Bank of the UAE, the PBOC’s Digital Currency Institute, and the Hong Kong Monetary Authority. The Saudi Central Bank joined in 2024. The 2022 pilot involved 20 banks and more than 160 real-value transactions totaling more than $22 million. The project reached the [minimum viable product (MVP) stage](https://www.hkma.gov.hk/eng/news-and-media/press-releases/2024/06/20240605-4/) in June 2024. In October 2024, the BIS announced that it was [handing the project over to the partners](https://www.bis.org/project/mbridge).

According to [figures from the PBOC](https://www.news.cn/fortune/20251229/b4769a74c4874897935a9bbd7ee2359f/c.html), the platform had processed 4,047 cross-border payments worth RMB 387.2 billion by the end of November 2025, with the e-CNY accounting for about 95.3% of the value. Volumes have grown far beyond the pilot stage but remain concentrated in one currency.

### Global Overview of CBDC Development

*   **China (e-CNY)**: By the end of November 2025, the system had processed 3.48 billion transactions worth RMB 16.7 trillion, and 230 million personal wallets had been opened through the e-CNY app.
*   **European Union (digital euro)**: The European Central Bank (ECB) completed its preparation phase in October 2025 and [plans a pilot for the second half of 2027](https://www.ecb.europa.eu/euro/digital_euro/progress/html/index.en.html). It has selected 36 payment service providers to take part. A political agreement on the digital euro Regulation was reached in December 2026, but the European Parliament and the Council must still vote on the text. The ECB’s Governing Council can decide on an issuance date only after the Regulation enters into force.
*   **United States**: An [executive order](https://www.whitehouse.gov/presidential-actions/2025/01/strengthening-american-leadership-in-digital-financial-technology/) of January 2025 prohibits federal agencies from advancing a CBDC. The [21st Century ROAD to Housing Act](https://www.govinfo.gov/app/details/PLAW-119publ101), which became law in July 2026, bars the Federal Reserve from issuing one until December 31, 2030. The Federal Reserve’s **FedNow** service is an instant payment system, not a CBDC.
*   **The Bahamas (Sand Dollar)**: The Sand Dollar launched nationwide in October 2020 and was the first retail CBDC to be officially issued.
*   **Nigeria (eNaira)**: Africa’s first CBDC launched in October 2021. In 2026, the Central Bank of Nigeria [acknowledged slow adoption](https://weetracker.com/2026/06/09/nigeria-enaira-cbn-reposition/) and plans to redirect the eNaira toward government payments and cross-border settlement.

In the BIS’s [2025 survey](https://www.bis.org/publications/cpmi-brief-14-setting-foundation---results-2025-bis-survey-tokenisation--retail-central-bank-digital), 79% of the 104 central banks that responded were exploring a retail CBDC, tokenized wholesale central bank money, or both. Overall, work has been shifting from retail to wholesale.
