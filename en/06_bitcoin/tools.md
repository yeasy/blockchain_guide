## Bitcoin Tools

Bitcoin tools include clients, wallets, and mining hardware.

### Clients

Bitcoin clients differ in how they obtain and verify transaction data.

* Full clients verify blocks and transactions independently. Archival nodes keep the full history, while pruned nodes can discard older block data after validation.
* Lightweight clients request transaction data and proofs from other nodes.
* Online clients provide browser access to services hosted by third parties.

Bitcoin Core, the most widely used full client, is available from the [project's website](https://bitcoincore.org/en/download/). Verify the signatures after downloading it. The project maintains only the latest three major versions, and older ones no longer receive security fixes. Many clients include a wallet.

### Wallets

Bitcoin wallets store and protect users' private keys. They also let users check their bitcoin balances and send and receive bitcoin. Wallets fall into several main categories based on how they manage private keys:

* Offline wallets, also called cold wallets, store private keys offline. They generally offer the strongest security but are less convenient because they cannot send transactions directly.
* Local wallets store private keys on a local device. They are easy to use and can send transactions directly to the Bitcoin network, but the device is vulnerable to attack.
* Online wallets store private keys on a wallet server, encrypted with the user's password. Some providers hold the keys directly. These wallets are easy to use, but the servers are also vulnerable to attack.
* Multisignature wallets let several parties jointly manage a wallet address. For example, in a 2-of-3 setup, two of the three administrators can use their private keys to authorize a transaction.

Bitcoin.org, a community website, maintains a [list of wallets](https://bitcoin.org/en/choose-your-wallet).

### Mining Hardware

Early mining rigs used GPUs. Modern Bitcoin mining relies on application-specific integrated circuits (ASICs) designed for hashing.

The key specifications are hash rate, measured in hashes per second, and power consumption. To estimate whether mining will cover its costs, miners must also consider electricity prices, bitcoin’s market price, and their share of the network’s total hash rate.
