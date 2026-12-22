## Core Concepts

Four concepts underpin Ethereum’s design: smart contracts, accounts, ether, and gas.

### Smart Contracts

A smart contract is a program that implements the terms of an agreement. Nick Szabo and others explored the idea in the 1990s. Blockchains provided a shared environment in which participants could verify the results of executing that code.

Ethereum developers typically write contracts in Solidity. Vyper is a security-oriented alternative, and the earlier Serpent language is deprecated. Compiled contracts run in the Ethereum Virtual Machine (EVM).

A transaction or a call from another contract can trigger execution. A contract can update state, call other contracts, and emit events for applications to observe. Ethereum nodes verify the resulting state changes as part of block validation.

### Accounts

Bitcoin wallets calculate balances from unspent transaction outputs. Ethereum records each account’s balance directly in its state.

Ethereum distinguishes two types of accounts.

* **Contract accounts** contain code and persistent state. No private key controls them directly. Their code determines how they respond to calls.
* **Externally owned accounts (EOAs)** are controlled by private keys. They can sign and initiate transactions.

Each entry in the state trie has four fields—`nonce`, `balance`, `storageRoot`, and `codeHash`. The last two identify the account’s storage trie and code. A conventional EOA has an empty storage trie and the hash of empty code. Since the Pectra upgrade introduced EIP-7702, an EOA can also delegate execution to the code of a contract at another address.

Contract execution consumes gas, which the transaction sender pays for in ether.

*Ethereum switched from proof of work to proof of stake in September 2022. This transition, known as the Merge, replaced miners with validators.*

### Transactions

An Ethereum transaction is a signed instruction to transfer ether, call a contract, or deploy one. An EIP-1559 transaction includes the following fields.

* `chainId` identifies the network and prevents replay on other chains.
* `to` specifies the destination address. It is empty for contract creation.
* `value` specifies how much ether to transfer, in wei.
* `nonce` is the sender’s sequence number. It prevents the same transaction from being executed twice.
* `maxFeePerGas` caps the total price per unit of gas.
* `maxPriorityFeePerGas` caps the tip per unit of gas.
* `gasLimit` caps the amount of gas the transaction can consume.
* `data` carries call data or contract initialization code.
* `accessList` identifies addresses and storage keys the transaction expects to access.
* The signature comprises the values `yParity`, `r`, and `s`.

The Ethereum mainnet (Layer 1) typically processes about 15–30 transactions per second. Layer 2 networks increase overall throughput by processing transactions in batches.

### Ether

Ether (ETH) is Ethereum’s native currency. Its smallest unit is the wei. One ether equals 10¹⁸ wei.

Ether pays transaction fees and serves as stake. Before the Merge, new ether came from PoW mining. Under proof of stake, validators stake ETH to participate in consensus and earn newly issued ether and priority fees. The base fee introduced by EIP-1559 is burned by the protocol and does not go to validators.

### Gas

Gas measures the work a transaction performs. Some EVM instructions have a fixed cost. Others depend on context. For example, `SLOAD` and `SSTORE` cost more on the first access to a storage slot than on subsequent accesses in the same transaction. The cost of a write also depends on the values involved. Memory expansion and value transfers through `CALL` can incur additional charges.

If a transaction runs out of gas, execution stops and the contract’s state changes revert. The sender still pays for the gas consumed.

The figure compares the two outcomes when externally owned account A calls contract C and transfers ether to it.

![On success, A pays the transfer amount and the fee, and C’s balance and storage are updated. If gas runs out, C’s state is unchanged but A still pays for the gas consumed.](_images/transaction_state_change.svg)

*The letters n, a, c, and s are values before execution, and v is the transfer amount.*

Under EIP-1559, the effective price per unit of gas is

`min(maxFeePerGas, baseFee + maxPriorityFeePerGas)`

The protocol adjusts `baseFee` automatically according to the gas used in the previous block. Suppose the base fee is 10 gwei, the priority fee cap is 2 gwei, and the total fee cap is 30 gwei. The effective price is 12 gwei. A plain transfer to an existing account uses 21,000 gas and costs 252,000 gwei, or 0.000252 ETH, of which 0.00021 ETH is burned. Wallets usually estimate these parameters based on network congestion.
