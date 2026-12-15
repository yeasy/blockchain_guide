## Core Concepts

Four concepts underpin Ethereum’s design—smart contracts, accounts, ether, and gas.

### Smart Contracts

A smart contract is a program that implements the terms of an agreement. Nick Szabo and others explored the idea in the 1990s. Blockchains provided a shared environment in which participants could verify the results of executing that code.

Ethereum developers typically write contracts in Solidity. Vyper is a security-oriented alternative, and the earlier Serpent language is deprecated. Compiled contracts run in the Ethereum Virtual Machine (EVM).

A transaction or a call from another contract can trigger execution. A contract can update state, call other contracts, and emit events for applications to observe. Ethereum nodes verify the resulting state changes as part of block validation.

### Accounts

Bitcoin wallets calculate balances from unspent transaction outputs. Ethereum records each account’s balance directly in its state.

Ethereum distinguishes two types of accounts.

* **Contract accounts** contain code and persistent state. No private key controls them directly. Their code determines how they respond to calls.
* **Externally owned accounts (EOAs)** are controlled by private keys. They can sign and initiate transactions.

Each entry in the state trie has four fields—`nonce`, `balance`, `storageRoot`, and `codeHash`. The last two identify the account’s storage trie and code. A conventional EOA has an empty storage trie and the hash of empty code. Since EIP-7702, an EOA can also delegate execution to code at another address.

Contract execution consumes gas, which the transaction sender pays for in ether.

*Ethereum switched from proof of work to proof of stake in September 2022. This transition, known as the Merge, replaced miners with validators.*

### Transactions

An Ethereum transaction is a signed instruction to transfer ether, call a contract, or deploy one. An EIP-1559 transaction includes the following fields.

* `chainId` identifies the network.
* `to` specifies the destination address. It is empty for contract creation.
* `value` specifies how much ether to transfer, in wei.
* `nonce` is the sender’s sequence number. It prevents the same transaction from being executed twice.
* `maxFeePerGas` caps the total price per unit of gas.
* `maxPriorityFeePerGas` caps the tip per unit of gas.
* `gasLimit` caps the amount of gas the transaction can consume.
* `data` carries call data or contract initialization code.
* `accessList` identifies addresses and storage keys the transaction expects to access.
* The signature comprises the values `yParity`, `r`, and `s`.

Ethereum charges transaction fees in ether. The base layer typically processes about 15–30 transactions per second. Layer 2 rollups such as Arbitrum, Optimism, and zkSync increase overall throughput by processing transactions in batches.

### Ether

Ether (ETH) is Ethereum’s native currency. Its smallest unit is the wei. One ether equals 10¹⁸ wei.

Before the Merge, miners earned newly issued ether and transaction fees. Under proof of stake, validators stake ETH and earn rewards for helping secure the network. EIP-1559 introduced a base fee that the protocol burns. When the amount burned exceeds new issuance, the supply of ether falls. Users can also buy ether on exchanges.

*Note: Ether prices fluctuate considerably. For current market data, consult platforms such as CoinGecko and CoinMarketCap.*

### Gas

Gas measures the work a transaction performs. Some EVM instructions have a fixed cost. Others depend on context. For example, `SLOAD` and `SSTORE` cost more on the first access to a storage slot than on subsequent accesses in the same transaction. The cost of a write also depends on the values involved. Memory expansion and value transfers through `CALL` can incur additional charges.

If a transaction runs out of gas, execution stops and the contract’s state changes revert. The sender still pays for the gas consumed.

Under EIP-1559, the price per unit of gas includes a protocol-set base fee and a priority fee for the block producer. The sender caps both the total price and the tip. Wallets usually estimate these limits based on network congestion.
