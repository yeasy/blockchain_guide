## Smart Contract Vulnerabilities

Once deployed to a blockchain, smart contracts are generally immutable unless they include an upgrade mechanism. Their code is also publicly visible. These characteristics demand great care when writing contracts. The following are some common smart contract vulnerabilities.

### 1. Reentrancy Attacks

Reentrancy is one of the best-known and most damaging vulnerabilities, as illustrated by the attack on The DAO.

**How it works**:
An attacker creates a malicious contract that calls the victim contract’s withdrawal function. If the victim contract sends funds before updating the user’s balance, the malicious contract can call the withdrawal function again from its `fallback` function. The calls recur until the victim contract runs out of funds.

**Prevention**:
*   **Checks-Effects-Interactions pattern**: Check the conditions first, update the state next (deduct the balance), and perform the interaction last (send ether).
*   Use a reentrancy guard.

```solidity
// Vulnerable code
function withdraw() public {
    uint balance = userBalances[msg.sender];
    require(balance > 0);
    (bool success, ) = msg.sender.call{value: balance}(""); // Interaction
    require(success);
    userBalances[msg.sender] = 0; // Effect (Too late!)
}

// Safe code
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
Before Solidity 0.8.0, adding 1 to a `uint8` variable with a value of 255 produced 0 (overflow). Subtracting 1 from a value of 0 produced 255 (underflow). Attackers could exploit this behavior to alter balances or bypass restrictions.

**Prevention**:
*   Use Solidity 0.8.0 or later, which includes built-in overflow checks.
*   Legacy code written for Solidity versions before 0.8.0 can use `SafeMath` from OpenZeppelin Contracts v4. The current v5 release has removed the `SafeMath` methods superseded by Solidity 0.8.0’s built-in checks.

### 3. Short Address Attacks

**How it works**:
Early Ethereum nodes automatically padded undersized parameters with zeros when processing transaction data. A maliciously crafted short address could shift parameter boundaries during contract decoding, causing the contract to calculate the transfer amount incorrectly.

**Prevention**:
*   Check input parameter lengths in the contract.
*   Modern wallets and nodes have generally fixed this issue.

### 4. Timestamp Dependence

**How it works**:
Miners can manipulate `block.timestamp` slightly, typically by less than 20 seconds. If contract logic such as random number generation or a lottery drawing relies entirely on the timestamp, miners can try to profit by manipulating block production times.

**Prevention**:
*   Avoid relying solely on `block.timestamp` in critical logic.
*   When randomness is required, use an oracle service such as Chainlink VRF.

### 5. Improper Access Control

**How it works**:
Anyone can call critical functions, such as those that change ownership, mint tokens, or withdraw funds, if they lack appropriate access modifiers such as `onlyOwner`.

**Prevention**:
*   Carefully review the access requirements of every public/external function.
*   Use OpenZeppelin’s `Ownable` or `AccessControl` library. When following the current v5 examples, explicitly pass `initialOwner` to the `Ownable` constructor.

### 6. Other Common Vulnerabilities

*   **TX.Origin attacks**: Using `tx.origin` instead of `msg.sender` for authorization can expose users to phishing attacks.
*   **Unchecked return values**: Low-level calls such as `call` return false on failure without throwing an exception. If the contract does not check the return value, execution continues.
*   **Front-running**: Attackers monitor unconfirmed transactions in the mempool and pay higher gas fees to get their own transactions executed first. Examples include buying an NFT ahead of another buyer and carrying out sandwich attacks.

### 7. New Attacks in the DeFi Era

As the DeFi ecosystem has matured, several new attack vectors have emerged:

*   **Flash-loan-enabled attacks**: Flash loans often give attackers access to substantially more capital within a single transaction, allowing them to manipulate thinly traded markets, oracle prices, governance votes, or liquidation paths. Detecting flash loan use is an unreliable defense. The priority is to keep business logic secure even when users temporarily control large amounts of capital. Use manipulation-resistant price oracles that draw on multiple sources or a time-weighted average price (TWAP) over a sufficiently long window. Limit price impact and slippage per transaction, introduce circuit breakers or delays, and use property-based testing to cover extreme liquidity conditions.

*   **Maximal extractable value (MEV) attacks**: Miners or validators extract additional value by reordering, inserting, or censoring transactions. Common forms include sandwich attacks (placing transactions before and after a user’s transaction to profit from arbitrage) and immediate liquidations (front-running a liquidation transaction to collect the reward). The Ethereum community works to mitigate MEV through approaches such as proposer-builder separation (PBS) and Flashbots.

*   **Cross-chain bridge attacks**: Cross-chain bridges are high-value targets because they manage large amounts of locked assets and interact with multiple blockchains. Notable examples include Ronin Bridge (2022, $620 million) and Wormhole (2022, $320 million). Defenses require mechanisms such as multisignature authorization, zero-knowledge proof verification, and delayed withdrawals.

*   **Governance attacks**: Attackers use flash loans to temporarily acquire large quantities of governance tokens and pass malicious proposals in DAO votes. Defenses include voting lockup periods, timelocks, and snapshots.
