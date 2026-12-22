## Digital Government

Government work often requires departments to verify one another’s documents and leave an auditable record. Blockchain can give multiple agencies a shared record that resists tampering. Whether the entries are true and what legal force they carry are still determined by law and the competent authorities.

### 1. Electronic Certificates and Identity Authentication

Paper certificates are easy to lose or forge, and checking them across departments is cumbersome. Decentralized identifiers (DIDs) and verifiable credentials offer an alternative. The issuer signs a credential and gives it to the holder, and a verifier checks the signature and revocation status directly instead of contacting each issuer. For example, employers can verify a degree credential issued by a school, and with a resident’s authorization, documents checked by one department can be used by others. Holders should keep the credentials themselves, leaving only public information such as issuers’ public keys and revocation status on-chain.

The European Blockchain Services Infrastructure ([EBSI](https://ebsi.eu/)) uses this approach to support cross-border verification of diplomas and other credentials. It is now operated by Europeum-EDIC, a consortium of member states, with ten states taking part in its governance. The EU’s electronic identity regulation ([eIDAS](https://eur-lex.europa.eu/eli/reg/2014/910/2024-05-20/eng)), as amended in 2024, requires member states to offer citizens a digital identity wallet by the end of 2026. It also recognizes electronic ledgers as a trust service and presumes that data records in a qualified electronic ledger are intact and in a unique, accurate chronological order. The wallet itself does not require blockchain.

### 2. Judicial Evidence

Electronic contracts, evidence of online infringement, and chat logs are easy to alter, so their authenticity is often disputed in litigation. Recording a hash of the data on a blockchain when it is collected makes it possible to check later whether the data have changed.

China’s Supreme People’s Court recognized blockchain-preserved evidence in its 2018 provisions on cases heard by internet courts. Its [Online Litigation Rules](https://www.court.gov.cn/fabu/xiangqing/309551.html) (in Chinese), in force since 2021, go further. When technical verification finds a match, a court may find that the data have not been altered since being recorded, unless contrary evidence is sufficient to rebut this. If a party disputes the authenticity of the data before it was recorded, the court must still examine that separately. The Beijing Internet Court’s Tianping Chain (“Balance Chain”), launched in September 2018, is used to preserve and verify electronic evidence.

### 3. Bidding and Government Procurement

Bidding is often criticized for a lack of transparency. Recording fingerprints of tender notices, encrypted bids, opening results, and evaluation records on a blockchain in sequence means later changes leave a trace, which helps auditors and supervisors. It cannot stop bidders from colluding off-chain.

### 4. Real Estate Registration

In countries with weak land registration systems, records may be altered, so blockchain has been used to protect them. Since 2016, Georgia’s National Agency of Public Registry has worked with Bitfury to [anchor hashes](https://www.newamerica.org/insights/project-capsule-georgia-land-titling-system/) of land registration documents to the Bitcoin blockchain alongside its existing system, so anyone can check whether a document has changed. Title is still determined by the agency’s registry. The blockchain only proves integrity and cannot correct ownership that was registered incorrectly in the first place.
