## Smart Contract Vulnerabilities

Smart contracts generally cannot be changed after deployment unless they include an upgrade mechanism, and their bytecode is visible to everyone. Finding vulnerabilities before deployment is therefore especially important. The following are some common smart contract vulnerabilities.

### 1. Reentrancy Attacks

Reentrancy is one of the best-known and most damaging vulnerabilities. It was the cause of the 2016 attack on The DAO, in which [more than 3.6 million ETH](https://ethereum.org/ethereum-forks/) was drained.

**How it works**:
An attacker calls the victim contract’s withdrawal function from a malicious contract. If the victim sends the funds before updating the balance, the malicious contract can call the withdrawal function again from its `receive` or `fallback` function, which runs when the funds arrive. The calls repeat until the victim contract runs out of funds.

**Prevention**:
*   **Checks-Effects-Interactions (CEI) pattern**: Check the conditions first, update the state next (deduct the balance), and perform the external interaction last (send ether).
*   Use a reentrancy guard and apply it to every external function that shares the same state.

```solidity
// Vulnerable code
function withdraw() public {
    uint balance = userBalances[msg.sender];
    require(balance > 0);
    (bool success, ) = msg.sender.call{value: balance}(""); // Interaction
    require(success);
    userBalances[msg.sender] = 0; // Effect (too late)
}

// Fixed code
function withdraw() public {
    uint balance = userBalances[msg.sender];
    require(balance > 0);
    userBalances[msg.sender] = 0; // Effect
    (bool success, ) = msg.sender.call{value: balance}(""); // Interaction
    require(success);
}
```

### 2. Integer Overflow and Underflow

**How it works**:
Before Solidity 0.8.0, adding 1 to a `uint8` variable with a value of 255 produced 0 (overflow), and subtracting 1 from a value of 0 produced 255 (underflow). Attackers could exploit this behavior to alter balances or bypass restrictions.

**Prevention**:
*   Use Solidity 0.8.0 or later, where arithmetic that overflows reverts by default. Code in `unchecked` blocks and explicit type conversions such as `uint8(x)` are not protected. Use OpenZeppelin’s `SafeCast` when converting to a narrower type.
*   Legacy code written for Solidity versions before 0.8.0 can use `SafeMath` from OpenZeppelin Contracts v3 or earlier. [`SafeMath` in v4](https://github.com/OpenZeppelin/openzeppelin-contracts/blob/v4.9.6/contracts/utils/math/SafeMath.sol) relies on the checks built into 0.8 and does not work with older compilers. It was removed in v5.

### 3. Short Address Attacks

**How it works**:
When the EVM reads past the end of calldata, it returns zeros. If the address parameter is missing its trailing bytes, the amount that follows shifts forward and is padded with zeros at the end, which inflates the transfer amount.

**Prevention**:
*   Use Solidity 0.5.0 or later. Its ABI decoder [reverts when calldata is too short](https://docs.soliditylang.org/en/v0.5.0/050-breaking-changes.html).
*   Wallets and exchanges should validate the address length before building a transaction.

### 4. Timestamp Dependence

**How it works**:
On a PoW chain, miners can adjust `block.timestamp` slightly. Since Ethereum moved to PoS, the timestamp has been [determined by the slot](https://github.com/ethereum/consensus-specs/blob/master/specs/bellatrix/beacon-chain.md). Proposers cannot choose it, although they can decline to produce a block. In both cases the timestamp is predictable, so it must not be used to generate random numbers or decide a lottery.

**Prevention**:
*   When randomness is required, use a verifiable random function service such as Chainlink VRF v2.5.
*   Time conditions must tolerate some error. On some layer 2 networks, the sequencer sets the timestamp, and [the permitted deviation can be hours](https://docs.arbitrum.io/arbitrum-essentials/arbitrum-vs-ethereum/block-numbers-and-time).

### 5. Improper Access Control

**How it works**:
Critical functions, such as those that change ownership, mint tokens, or withdraw funds, lack an access modifier such as `onlyOwner`, so anyone can call them.

**Prevention**:
*   Review the access requirements of every public/external function.
*   Use OpenZeppelin’s `Ownable` or `AccessControl`. In v5, the `Ownable` constructor requires an explicit `initialOwner`.

### 6. Other Common Vulnerabilities

*   **`tx.origin` phishing**: When a contract uses `tx.origin` instead of `msg.sender` for authorization, an attacker can lure a user into calling a malicious contract, which then passes the check as that user.
*   **Unchecked return values**: Low-level calls such as `call` return false on failure and do not revert. If the contract does not check the return value, execution continues.
*   **Front-running**: Attackers monitor unconfirmed transactions in the mempool and pay a higher priority fee to get their own transactions executed first, for example, to buy an NFT ahead of someone else.

### 7. New Attacks in the DeFi Era

*   **Flash-loan-enabled attacks**: Attackers often use flash loans to increase their capital within a single transaction and then manipulate low-liquidity markets, oracle prices, governance votes, or liquidations. Detecting whether a transaction uses a flash loan is unreliable. Business logic should withstand temporary capital of any size: use oracles that draw on multiple sources or a time-weighted average price (TWAP) over a sufficiently long window, limit price impact and slippage per transaction, add circuit breakers or delays, and use property-based testing to cover extreme liquidity conditions.

*   **Maximal extractable value (MEV) attacks**: Block builders, validators, or searchers extract additional value by reordering, inserting, or censoring transactions. Common forms include sandwich attacks and racing to perform liquidations. See [DeFi Protocols and Applications](../12_web3/defi.md) for details. Ethereum validators can use [MEV-Boost](https://docs.flashbots.net/flashbots-mev-boost/introduction) to implement proposer-builder separation (PBS). It eases the validator centralization caused by MEV but does not stop sandwich attacks. Users still need to set slippage limits or use private transaction pools.

*   **Cross-chain bridge attacks**: Bridges hold large amounts of locked assets and depend on verifying messages between chains, which makes them high-value targets. In 2022, attackers obtained 5 of the 9 validator private keys of the [Ronin Bridge](https://www.chainalysis.com/blog/axie-infinity-ronin-bridge-dprk-hack-seizure/) and took 173,600 ETH and 25.5 million USDC, worth about $620 million. In the same year, attackers bypassed signature verification in [Wormhole](https://www.certik.com/blog/wormhole-bridge-exploit-incident-analysis) on Solana and took about $320 million. Multisignature schemes work only when the keys are held independently and the verification logic is correct. Bridges should also impose withdrawal delays and limits. For case studies, see [Cross-Chain Protocols and Interoperability](../15_frontiers/interoperability.md).

*   **Governance attacks**: Attackers use flash loans to temporarily acquire large quantities of governance tokens and vote through malicious proposals. In April 2022, [Beanstalk](https://bean.money/blog/beanstalk-governance-exploit) lost about $77 million this way. Defenses include counting votes from a snapshot taken before the proposal, voting lockup periods, and timelocks.
