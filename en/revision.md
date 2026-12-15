## Version History

> Entries appear in descending order by version number. The 1.8.x series was maintained alongside 2.x, so some 1.8.x releases have later dates.

* 2.2.5 — 2026-03-24
  * Aligned the quick start and reading paths in the README with the table of contents.
  * Clarified the version label and revised the navigation instructions.

* 2.2.4 — 2026-03-03
  * Updated the guide to cover recent developments and expanded the discussion of Byzantine fault-tolerant (BFT) consensus.

* 2.0.0 — 2026-01-12
  * Revised the guide for 2026.
  * Added Chapter 15 on emerging technologies, including AI, DePIN, and real-world assets.
  * Updated the Bitcoin chapter to cover Taproot, Ordinals, and ETFs. Expanded the Ethereum chapter to cover proof of stake, Layer 2, and account abstraction.
  * Updated the coverage of post-quantum cryptography, ZK-SNARKs, ZK-STARKs, proof of stake, and HotStuff.
  * Removed the outdated EOS chapter and consolidated the information on Hyperledger projects.

* 1.8.6 — 2026-03-04
  * Replaced “miner” with “validator” on line 19 of `07_ethereum/design.md` to reflect Ethereum’s transition to proof of stake.
  * Added a complete example of the Contract API, the recommended alternative to the shim API, in `11_app_dev/chaincode.md`.
  * Added a section on Fabric Gateway with Go examples to `10_fabric_op/sdk.md`.
  * Clarified that the deprecated REST API in `11_app_dev/chaincode_example01.md` applies only to v0.6.
  * Described the BFT ordering service in Fabric v3.0 in `13_fabric_design/design.md` and updated its performance characteristics in `13_fabric_design/performance.md`.
  * Updated the links to the Burrow archive, gRPC, Go, Remix, the new Cello repository, and the Kafka documentation.
  * Replaced the deprecated `grpc.WithInsecure()` with `insecure.NewCredentials()` in `appendix/grpc.md`.
  * Described Vyper more accurately as a security-focused alternative in `07_ethereum/concept.md` and corrected punctuation.
  * Revised the discussion of ZKML limitations in `15_frontiers/ai_web3.md` to reflect advances in 2025.
  * Corrected the date format in the section on modular blockchains in `02_overview/classify.md`.

* 1.8.5 — 2026-03-03
  * Fixed eight critical (P0) and eight high-priority (P1) issues identified in a technical review.
  * Corrected the block subsidy from 12.5 to 3.125 BTC in `06_bitcoin/mining.md` and added halving history and hash rate data.
  * Revised the discussion of proof of stake in `07_ethereum/concept.md` and removed outdated references to mining and ETH prices.
  * Removed duplicate table rows and corrected the spelling of UTXO in `07_ethereum/design.md`.
  * Updated the examples in `07_ethereum/smart_contract.md` to use Solidity `^0.8.0` syntax and Geth’s `--http` flag.
  * Corrected the description of how Prometheus pulls metrics in `10_fabric_op/operation.md`.
  * Fixed the Caliper and Grid links and updated the Fabric 3.0 release status in `08_hyperledger/project.md`.
  * Fixed the Org2 anchor peer variable name in `09_fabric_deploy/start_local.md`.
  * Corrected an import path and replaced golint with golangci-lint in `appendix/golang/tools.md`.
  * Updated the Protocol Buffers import path and `protoc` command in `appendix/grpc.md`.
  * Added a section on Tendermint BFT and a table comparing six consensus algorithms in `04_distributed_system/bft.md`.
  * Expanded `05_crypto/smart_contract_vulns.md` to discuss DeFi risks involving flash loans, MEV, cross-chain bridges, and governance.
  * Added a section on MEV to `12_web3/defi.md` and a governance case study to `12_web3/dao.md`.
  * Examined practical challenges in `12_web3/intro.md`, ZKML limitations in `15_frontiers/ai_web3.md`, and sustainability risks in `15_frontiers/depin.md`.
  * Added a regulatory checklist covering Regulation D, MiFID II, MiCA, and other frameworks in `15_frontiers/rwa.md`.
  * Added modular blockchains to the classification in `02_overview/classify.md`.
  * Updated 12 entries in `appendix/terms.md`.
  * Raised the recommended Docker version from 18.03 to 24.0 or later, noted the deprecation of Kafka, and clarified the context for Layer 2 performance figures.
  * Updated and dated the USDT and USDC market capitalization figures.
  * Clarified the notices about Cello image versions and the shutdown of the Azure service.

* 1.8.4 — 2026-01-13
  * Reviewed the manuscript for publication and checked all chapters against developments through 2025.
  * Completed the section on Chinese monetary history in `06_bitcoin/currency.md`.
  * Completed the migration note in `10_fabric_op/upgrade.md` and clarified that Kafka was deprecated.

* 1.8.3 — 2026-01-12
  * Reviewed the manuscript for publication.
  * Added the missing files `10_fabric_op/node.md` and `12_web3/summary.md`.
  * Corrected the Go appendix links in `SUMMARY.md` and added the Web3 summary.
  * Revised `07_ethereum/design.md` to cover the transition from proof of work to proof of stake and the role of rollups in scaling.
  * Rewrote the Geth installation instructions in `07_ethereum/install.md`.
  * Updated Go and Docker versions in `08_hyperledger/contribute.md`.
  * Resolved outstanding editorial notes in `03_scenario/finance.md` and `03_scenario/others.md`.
  * Updated the case studies for 2026 to cover the closure of TradeLens, JPM Coin and Onyx, and the use of DePIN in the Internet of Things.
  * Checked over 110 image references in `_images/` and more than 120 external links.

* 1.8.2 — 2026-01-11
  * Added sections on Layer 2, CBDC projects worldwide, Web3, DeFi, DAOs, and zero-knowledge proofs.
  * Revised the NFT discussion to cover developments from 2022 to 2025, including Ordinals, NFTFi, and soulbound tokens.
  * Rewrote the Fabric chaincode lifecycle for v2.x to cover packaging, installation, approval, and commitment.
  * Updated the sections on Hardhat, Foundry, MetaMask, Go modules, and GOPROXY.
  * Revised the Fabric installation guide to cover `install-fabric.sh` and compare LevelDB with CouchDB.
  * Corrected the Bitcoin block reward, the status of SHA-3, total value locked in DeFi, and the value of the bitcoins spent on pizza.
  * Added a version note to the Fabric architecture chapter and refreshed the resource links in the appendix.

* 1.8.0 — 2026-01-10
  * Updated Bitcoin statistics and the history of ETFs and halvings.
  * Updated the Ethereum chapter to cover the Merge and the Dencun upgrade.
  * Revised the coverage of Hyperledger Fabric v2.5 LTS and v3.0 and updated the project’s status.
  * Updated the sections on IBM Blockchain Platform and Azure.

* 1.7.0 — 2025-12-28
  * Updated project status information and fixed typos and links.

* 1.6.0 — 2021-12-01
  * Revised the wording and fixed typos.

* 1.5.0 — 2021-01-21
  * Added a chapter on operations, revised the wording, and fixed typos.

* 1.4.0 — 2020-06-18
  * Revised the Fabric deployment instructions for v2.0.
  * Updated the overview of the Hyperledger community and its projects.
  * Added an operations guide and recommended practices.

* 1.3.0 — 2019-12-31
  * Expanded the coverage of cryptographic techniques and updated the sections on Go, development tools, and Bitcoin.

* 1.2.0 — 2018-12-31
  * Added common Go tools and development tips.
  * Revised the cryptography chapter and added Bloom filters.
  * Updated the chapters on Hyperledger projects and distributed systems.

* 1.1.0 — 2018-04-24
  * Revised the discussion of group signatures and the history of blockchains and distributed ledgers.
  * Updated the Bitcoin and Ethereum chapters.

* 1.0.0 — 2017-12-31
  * Revised the design of blockchain service platforms, updated the appendix, and clarified the text.

* 0.9.0 — 2017-08-24
  * Revised the text and added coverage of Fabric 1.0.
  * Published *Blockchain: Principles, Design and Applications*.

* 0.8.0 — 2017-03-07
  * Expanded the coverage of applications, distributed systems, and cryptography.
  * Revised the Hyperledger instructions to match the code.

* 0.7.0 — 2016-09-10
  * Expanded the discussion of consensus and revised the wording.

* 0.6.0 — 2016-08-05
  * Revised the text and added smart contracts and business applications.

* 0.5.0 — 2016-07-10
  * Added Hyperledger, Ethereum, Bitcoin, and blockchain as a service (BaaS).
  * Introduced the Lightning Network and explained its key mechanisms.

* 0.4.0 — 2016-06-02
  * Added an analysis of blockchain applications.

* 0.3.0 — 2016-05-12
  * Added an analysis of digital currency issuance.

* 0.2.0 — 2016-04-07
  * Introduced Hyperledger.

* 0.1.0 — 2016-01-17
  * Introduced blockchain technology.
