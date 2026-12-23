# Blockchain Guide

Learn how distributed ledgers work, from Bitcoin and Ethereum to enterprise applications on Hyperledger Fabric.

**[Read online](https://baohua.ai/books/blockchain_guide/en/)** · [Chinese edition](https://baohua.ai/books/blockchain_guide/) · [Chinese edition on GitBook](https://yeasy.gitbook.io/blockchain_guide) · [Contents](https://github.com/yeasy/blockchain_guide/blob/master/en/SUMMARY.md) · [Download PDF](https://github.com/yeasy/blockchain_guide/releases/download/preview-pdf/blockchain_guide-en.pdf) · [Further reading](#further-reading)

## Where to Start

- **[Learn the fundamentals](02_overview/README.md).** Start with distributed ledgers, then follow [a Bitcoin transaction](06_bitcoin/design.md).
- **[Write a smart contract](07_ethereum/smart_contract_labs.md).** Review [the basics of Ethereum](07_ethereum/concept.md), then deploy and call a contract in Remix.
- **[Build a consortium network](09_fabric_deploy/start_docker.md).** Start a Fabric network, then [deploy chaincode and verify a transfer between organizations](10_fabric_op/chaincode_v2.md).

## About This Book

This book explains how blockchains work and where they are useful. Readers without a technical background can start with the basic concepts and applications. Developers can go straight to Ethereum or Fabric.

<img src="cover.png" width="150" alt="Cover of the open-source Blockchain Guide">

<a name="zheng-shi-chu-ban"></a>
<a name="jin-jie-yue-du"></a>

## Further Reading

**Blockchain: Principles, Design and Applications, 2nd edition**

The print edition, published in Chinese by China Machine Press, covers selected topics in greater depth.

[JD Books](https://item.jd.com/12935394.html) · [Douban e-book](https://read.douban.com/ebook/156307759/) · [Errata for the second edition](https://github.com/yeasy/blockchain_guide/wiki/%E3%80%8A%E5%8C%BA%E5%9D%97%E9%93%BE%E5%8E%9F%E7%90%86%E3%80%81%E8%AE%BE%E8%AE%A1%E4%B8%8E%E5%BA%94%E7%94%A8%E3%80%8B2%E7%89%88%E5%8B%98%E8%AF%AF%E8%A1%A8)

<img src="_images/blockchain_book2.png" width="165" alt="Cover of the second edition of Blockchain: Principles, Design and Applications">

<details>

<summary>How the book is organized</summary>

- **Fundamentals and applications (Chapters 1–3).** Learn how blockchains emerged, what defines them, and which problems remain open. The [case studies](03_scenario/README.md) cover finance, provenance, government services, and projects that failed.
- **How the technology works (Chapters 4–5).** Study consistency and consensus in [distributed systems](04_distributed_system/README.md), then explore [cryptography and blockchain security](05_crypto/README.md).
- **Public blockchains and enterprise applications (Chapters 6–12).** Explore Bitcoin, Ethereum, and Web3. The [Hyperledger](08_hyperledger/README.md) chapters introduce permissions, channels, and endorsement in Fabric, followed by exercises in chaincode development.
- **Architecture and emerging technologies (Chapters 13–15).** [Fabric architecture](13_fabric_design/README.md) illustrates how to design a ledger for high availability and throughput. The final chapters cover [blockchain service platforms](14_baas/README.md) and [recent developments](15_frontiers/README.md).

</details>

## Reading Paths

```mermaid
graph LR
    Start[Start here] --> Ch1[Chapter 1. The Origins of Blockchain]

    Ch1 --> Role1["New to blockchain<br/>Chapters 1–3 → 6"]
    Ch1 --> Role2["Ethereum developers<br/>Chapters 1–2 → 7 → 12"]
    Ch1 --> Role3["Enterprise developers<br/>Chapters 1–2 → 8–11 → 13"]
    Ch1 --> Role4["Architects<br/>Chapters 1–5 → 13–15"]

    Role1 --> End1["Understand the fundamentals"]
    Role2 --> End2["Develop smart contracts"]
    Role3 --> End3["Build enterprise applications"]
    Role4 --> End4["Design new systems"]
```

<details>

<summary>Local preview and draft PDF</summary>

Run [mdPress](https://github.com/yeasy/mdpress) from the repository root and open `http://localhost:9000`.

```bash
brew install --cask yeasy/tap/mdpress-cli
mdpress-cli serve
```

The [draft PDF](https://github.com/yeasy/blockchain_guide/releases/download/preview-pdf/blockchain_guide-en.pdf) tracks the default branch. See the releases page for published editions.

</details>

## Related Books

<details>

<summary>Other books in the series</summary>

| Book | Topics relevant to this guide |
|------|-------------------------------|
| [Docker Practice](https://baohua.ai/books/docker_practice/en/) | Deploying and operating blockchain nodes in containers |
| [AI Security Guide](https://baohua.ai/books/ai_security_guide/en/) | Cryptography and threats common to AI and blockchain systems |
| [Agentic AI Guide](https://baohua.ai/books/agentic_ai_guide/en/) | Applications of AI agents on blockchains |
| [AI for Beginners](https://baohua.ai/books/ai_beginner_guide/en/) | AI fundamentals for readers interested in Web3 |

</details>

## Feedback and Contributions

[Contributions](contribute.md) are welcome.

* [Version history](revision.md)
* [Contributors](https://github.com/yeasy/blockchain_guide/graphs/contributors)

<details>

<summary>Discussion and support</summary>

QQ groups for discussing blockchain technology

* Group IV — 364824846 (open)
* Group III — 414919574 (full)
* Group II — 523889325 (full)
* Group I — 335626996 (full)

To support this book, you can buy the author a coffee.

<img src="_images/coffee.jpeg" width="160" alt="QR code to buy the author a coffee">

[GitHub star history for Blockchain Guide](https://star-history.com/#yeasy/blockchain_guide&Date)

</details>

## License

This book is licensed under [CC BY-NC-SA 4.0](https://creativecommons.org/licenses/by-nc-sa/4.0/).

You may share and adapt it for noncommercial purposes with attribution. Distribute adaptations under the same license.
