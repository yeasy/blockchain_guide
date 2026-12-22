## Health Care

Healthcare organizations need to share medical records, drug information, and trial data while protecting patient privacy. Blockchain can keep a verifiable record of how such data are authorized and transferred, but most applications are still at the research or pilot stage.

### Main Problems

*   **Data silos**: Hospitals cannot easily exchange medical records, leading to repeated tests and fragmented care.
*   **Privacy breaches**: Centrally stored records are attractive targets for attackers, and patients have little control over who uses their data.
*   **Counterfeit drugs**: Limited visibility into the supply chain makes it easier for counterfeit drugs to reach the market.

### Applications

#### 1. Sharing Electronic Health Records (EHRs)

Encrypted records remain in the databases of hospitals and other institutions. The blockchain stores only data fingerprints and access permissions, forming an index across institutions. Patients use their private keys to let a particular doctor view their records for a limited time, and each authorization is logged. MedRec, developed at the MIT Media Lab, was an early research prototype of this approach that managed access permissions through Ethereum smart contracts.

Separate recovery and emergency procedures are needed when patients lose their keys or cannot grant access during an emergency.

#### 2. Drug Tracing and Anti-Counterfeiting

Recording a drug’s path from manufacturer to distributor to hospital pharmacy helps verify its source and speeds up the recall of specific batches when quality problems arise.

The US Drug Supply Chain Security Act (DSCSA) requires prescription drugs to be traced electronically at the package level but does not mandate blockchain. In 2019, the Food and Drug Administration (FDA) selected 20 [pilot projects](https://www.fda.gov/drugs/drug-supply-chain-security-act-dscsa/dscsa-pilot-project-program) to evaluate different technologies. One was MediLedger, a blockchain network led by Chronicled. The network’s main business has since shifted to aligning drug contract prices and [settling transactions](https://www.chronicled.com/).

#### 3. Clinical Trial Data Management

Promptly recording fingerprints of trial protocols and raw data on a blockchain proves that the data existed at a given time and exposes later changes. This makes it harder to alter data or switch trial endpoints after the fact. Blockchain cannot detect data that were falsified before being recorded.

### Challenges

*   **Standardization**: Institutions use different data formats and codes. Blockchain is no substitute for healthcare data exchange standards such as HL7 FHIR; data must still be put into a common format before they can be shared.
*   **Privacy compliance**: On-chain records are difficult to delete, which conflicts with the right to erasure (“right to be forgotten”) under the EU General Data Protection Regulation (GDPR). The European Data Protection Board’s [blockchain guidelines](https://www.edpb.europa.eu/documents/guidelines/guidelines-022025-on-processing-of-personal-data-through-blockchain_en), adopted in July 2026, advise against recording personal data on-chain in plaintext, encrypted, or hashed form. Where on-chain storage is necessary, only a proof of existence, such as a cryptographic commitment or keyed hash, should be recorded, with the original data and keys kept off-chain. Even then, the hash is still considered personal data.
