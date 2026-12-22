## Writing Secure Smart Contracts

Smart contracts are hard to modify once deployed and often control substantial funds, so they require higher security standards than ordinary software. This section covers common practices in five stages: design, coding, testing, auditing, and postdeployment. The code examples use OpenZeppelin Contracts v5 and Hardhat 3.

### 1. Design Best Practices

#### 1.1 Minimize Complexity

**Core principle**: Simpler code is easier to audit and verify.

**Recommendations**:
- Single responsibility: Give each contract one core function
- Modular design: Break complex logic into small, independent contracts
- Avoid overoptimization: Prioritize readability and security over gas savings

For example, the following contract only records stakes. Other contracts handle rewards, governance, and similar functions:

```solidity
pragma solidity ^0.8.24;

import {IERC20} from "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import {SafeERC20} from "@openzeppelin/contracts/token/ERC20/utils/SafeERC20.sol";
import {ReentrancyGuard} from "@openzeppelin/contracts/utils/ReentrancyGuard.sol";

contract StakingModule is ReentrancyGuard {
    using SafeERC20 for IERC20;

    IERC20 public immutable token;
    mapping(address => uint256) public stakes;

    constructor(IERC20 token_) {
        token = token_;
    }

    function stake(uint256 amount) external nonReentrant {
        require(amount > 0, "Zero amount");                        // Checks
        stakes[msg.sender] += amount;                              // Effects
        token.safeTransferFrom(msg.sender, address(this), amount); // Interactions
    }

    function unstake(uint256 amount) external nonReentrant {
        require(amount > 0, "Zero amount");
        require(stakes[msg.sender] >= amount, "Insufficient stake");
        stakes[msg.sender] -= amount;
        token.safeTransfer(msg.sender, amount);
    }
}
```

This contract assumes that tokens arrive in the full transfer amount. For tokens that charge a transfer fee, record the difference in the contract’s balance before and after the transfer. For tokens whose balances adjust automatically (rebasing tokens), account in shares or do not support them.

#### 1.2 State Machine Design

**Core principle**: Define explicit rules for state transitions to prevent the contract from entering invalid states.

```solidity
pragma solidity ^0.8.24;

contract SafeAuction {
    enum State { Created, Active, Settled }

    State public state = State.Created;
    address public immutable seller;
    uint256 public endTime;
    address public highestBidder;
    uint256 public highestBid;
    mapping(address => uint256) public pendingWithdrawals;

    constructor() {
        seller = msg.sender;
    }

    modifier atState(State expected) {
        require(state == expected, "Invalid state");
        _;
    }

    function startAuction() external atState(State.Created) {
        require(msg.sender == seller, "Not seller");
        state = State.Active;
        endTime = block.timestamp + 7 days;
    }

    function placeBid() external payable atState(State.Active) {
        require(block.timestamp < endTime, "Auction has ended");
        require(msg.value > highestBid, "Bid too low");
        // Only record the amount. The payee withdraws it, so refusing payment cannot block the auction
        pendingWithdrawals[highestBidder] += highestBid;
        highestBidder = msg.sender;
        highestBid = msg.value;
    }

    function withdraw() external {
        uint256 amount = pendingWithdrawals[msg.sender];
        require(amount > 0, "Nothing to withdraw");
        pendingWithdrawals[msg.sender] = 0;
        (bool success, ) = msg.sender.call{value: amount}("");
        require(success, "Withdrawal failed");
    }

    function settle() external atState(State.Active) {
        require(block.timestamp >= endTime, "Auction not ended");
        state = State.Settled;
        pendingWithdrawals[seller] += highestBid;
    }
}
```

#### 1.3 Define Business Rules and Constraints Explicitly

State all constraints in the code as a basis for later audits. Every constraint in a comment should have a matching implementation.

```solidity
pragma solidity ^0.8.24;

/**
 * @title CappedVault
 * @notice Ether custody contract
 * @dev Business constraints:
 *  1. Each withdrawal is limited to 50% of the account balance, so one withdrawal cannot empty it
 *  2. An account must wait at least 1 day between withdrawals
 */
contract CappedVault {
    uint256 public constant MAX_WITHDRAWAL_PERCENT = 50;
    uint256 public constant WITHDRAWAL_COOLDOWN = 1 days;

    mapping(address => uint256) public balances;
    mapping(address => uint256) public lastWithdrawal;

    function deposit() external payable {
        balances[msg.sender] += msg.value;
    }

    function withdraw(uint256 amount) external {
        require(block.timestamp >= lastWithdrawal[msg.sender] + WITHDRAWAL_COOLDOWN,
                "Too frequent withdrawals");
        require(amount <= balances[msg.sender] * MAX_WITHDRAWAL_PERCENT / 100,
                "Exceeds max withdrawal limit");

        lastWithdrawal[msg.sender] = block.timestamp;
        balances[msg.sender] -= amount;
        (bool success, ) = msg.sender.call{value: amount}("");
        require(success, "Transfer failed");
    }
}
```

### 2. Coding Best Practices

#### 2.1 The Checks-Effects-Interactions Pattern

The standard way to prevent reentrancy attacks is to check conditions first, update state next, and perform external interactions last. The preceding examples all follow this order. For how reentrancy works and code before and after a fix, see [Smart Contract Vulnerabilities](smart_contract_vulns.md).

#### 2.2 Use a Reentrancy Guard

When several functions share state, or an external call is hard to move to the end, add a reentrancy guard in addition to CEI:

```solidity
pragma solidity ^0.8.24;

import {ReentrancyGuard} from "@openzeppelin/contracts/utils/ReentrancyGuard.sol";

contract GuardedVault is ReentrancyGuard {
    mapping(address => uint256) public balances;

    function deposit() external payable nonReentrant {
        balances[msg.sender] += msg.value;
    }

    function transfer(address to, uint256 amount) external nonReentrant {
        balances[msg.sender] -= amount; // Reverts on underflow if the balance is too low
        balances[to] += amount;
    }

    function withdraw(uint256 amount) external nonReentrant {
        balances[msg.sender] -= amount;
        (bool success, ) = msg.sender.call{value: amount}("");
        require(success, "Transfer failed");
    }
}
```

A reentrancy guard protects only the functions that carry the modifier. If a function that shares the balances, such as `transfer`, is left out, an attacker may still exploit it during a callback. It does not protect view functions either. If a contract makes an external call before it finishes updating its state, another protocol that reads that state during the callback may see an intermediate value (read-only reentrancy). The example above updates `balances` before sending funds, so reading `balances` is not affected. Functions marked `nonReentrant` cannot call one another. On chains that support transient storage (EIP-1153), `ReentrancyGuardTransient` can be used instead. OpenZeppelin plans to replace `ReentrancyGuard` with it in v6.

#### 2.3 Explicitly Handle Return Values from Low-Level Calls

```solidity
pragma solidity ^0.8.24;

import {IERC20} from "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import {SafeERC20} from "@openzeppelin/contracts/token/ERC20/utils/SafeERC20.sol";

contract PaymentExample {
    using SafeERC20 for IERC20;

    // Poor practice: ignores the return value, so execution continues even if the transfer fails
    function payUnchecked(address to) external payable {
        to.call{value: msg.value}("");
    }

    // Good practice: check the return value
    function pay(address to) external payable {
        (bool success, ) = to.call{value: msg.value}("");
        require(success, "Transfer failed");
    }

    // Use SafeERC20 for ERC-20 transfers. It handles tokens that do not return a bool and reverts on failure
    function payToken(IERC20 token, address to, uint256 amount) external {
        token.safeTransferFrom(msg.sender, to, amount);
    }
}
```

`call` also [returns true](https://docs.soliditylang.org/en/v0.8.39/control-structures.html) when the target address has no code. If the target should be a contract, check that its code exists first.

#### 2.4 Use Custom Errors to Explain Failures

Custom errors, introduced in Solidity 0.8.4, can carry parameters, which makes test assertions easier. They also [cost less gas than strings](https://soliditylang.org/blog/2021/04/21/custom-errors/) both at deployment and when a call reverts. In the auction contract from Section 1.2, two `require` statements can be rewritten as follows:

```solidity
error InvalidState(State expected, State actual);
error BidTooLow(uint256 highestBid, uint256 bid);

modifier atState(State expected) {
    if (state != expected) revert InvalidState(expected, state);
    _;
}

function placeBid() external payable atState(State.Active) {
    if (msg.value <= highestBid) revert BidTooLow(highestBid, msg.value);
    // The remaining logic is unchanged
}
```

Tests should assert the specific error type and its arguments:

```typescript
await auction.startAuction();
await expect(auction.placeBid({ value: 0 }))
    .to.be.revertedWithCustomError(auction, "BidTooLow")
    .withArgs(0, 0);
```

#### 2.5 Use block.timestamp Correctly

Timestamps suit deadlines measured in hours or days, such as the auction deadline in Section 1.2. They are predictable, so they cannot serve as a source of randomness, and they are a poor fit for decisions that need precision to the second.

```solidity
pragma solidity ^0.8.24;

contract TimestampUsage {
    uint256 public lastRewardTime = block.timestamp;

    // Poor practice: the result can be computed in advance
    function drawLottery() external view returns (uint256) {
        return uint256(keccak256(abi.encode(block.timestamp, msg.sender))) % 100;
    }

    // Reasonable use: an error of a few seconds does not matter for an interval measured in days
    function grantReward() external {
        require(block.timestamp >= lastRewardTime + 1 days, "Too early");
        lastRewardTime = block.timestamp;
        // Distribute the reward
    }
}
```

#### 2.6 Enforce Strict Access Control

```solidity
pragma solidity ^0.8.24;

import {Ownable} from "@openzeppelin/contracts/access/Ownable.sol";
import {AccessControl} from "@openzeppelin/contracts/access/AccessControl.sol";

// Simple cases: use Ownable
contract SimpleAccess is Ownable {
    constructor(address initialOwner) Ownable(initialOwner) {}

    function criticalFunction() public onlyOwner {
        // Only the owner can call this function
    }
}

// Complex cases: use AccessControl to define roles
contract ComplexAccess is AccessControl {
    bytes32 public constant TREASURER_ROLE = keccak256("TREASURER_ROLE");
    bytes32 public constant MODERATOR_ROLE = keccak256("MODERATOR_ROLE");

    constructor(address admin, address treasurer, address moderator) {
        _grantRole(DEFAULT_ADMIN_ROLE, admin); // Can grant and revoke other roles
        _grantRole(TREASURER_ROLE, treasurer);
        _grantRole(MODERATOR_ROLE, moderator);
    }

    function withdraw() public onlyRole(TREASURER_ROLE) {
        // Only treasurers can call this function
    }

    function moderate() public onlyRole(MODERATOR_ROLE) {
        // Only moderators can call this function
    }
}
```

The owner and administrators should preferably be multisignature contracts. To transfer ownership, consider `Ownable2Step`. The new owner must accept the transfer, which prevents ownership from going to an address that cannot act on it.

### 3. Testing Best Practices

#### 3.1 Comprehensive Unit Tests

Tests should cover normal flows, state transitions, permissions, and boundary conditions. The following tests target `SafeAuction` from Section 1.2:

```typescript
// test/SafeAuction.test.ts
import { expect } from "chai";
import { network } from "hardhat";

const { ethers, networkHelpers } = await network.create();

async function deployAuction() {
    const [, bidder1, bidder2] = await ethers.getSigners();
    const auction = await ethers.deployContract("SafeAuction");
    return { auction, bidder1, bidder2 };
}

async function startAuction() {
    const context = await deployAuction();
    await context.auction.startAuction();
    return context;
}

describe("SafeAuction", function () {
    it("rejects bids before the auction starts", async function () {
        const { auction, bidder1 } = await networkHelpers.loadFixture(deployAuction);
        await expect(auction.connect(bidder1).placeBid({ value: 1 }))
            .to.be.revertedWith("Invalid state");
    });

    it("allows only the seller to start the auction", async function () {
        const { auction, bidder1 } = await networkHelpers.loadFixture(deployAuction);
        await expect(auction.connect(bidder1).startAuction())
            .to.be.revertedWith("Not seller");
    });

    it("rejects bids that do not exceed the highest bid", async function () {
        const { auction, bidder1 } = await networkHelpers.loadFixture(startAuction);
        await expect(auction.connect(bidder1).placeBid({ value: 0 }))
            .to.be.revertedWith("Bid too low");
    });

    it("lets an outbid bidder withdraw a refund", async function () {
        const { auction, bidder1, bidder2 } = await networkHelpers.loadFixture(startAuction);
        await auction.connect(bidder1).placeBid({ value: 100 });
        await auction.connect(bidder2).placeBid({ value: 200 });
        await expect(auction.connect(bidder1).withdraw())
            .to.changeEtherBalance(ethers, bidder1, 100);
    });

    it("rejects bids and can be settled after the deadline", async function () {
        const { auction, bidder1 } = await networkHelpers.loadFixture(startAuction);
        await networkHelpers.time.increase(7 * 24 * 60 * 60);
        await expect(auction.connect(bidder1).placeBid({ value: 1 }))
            .to.be.revertedWith("Auction has ended");
        await auction.settle();
        expect(await auction.state()).to.equal(2); // Settled
    });
});
```

For a reentrancy test, see [Smart Contract Auditing Tools](security_tools.md).

#### 3.2 Coverage Targets

`npx hardhat test --coverage` prints coverage in the terminal and generates an HTML report in the `coverage` directory. A project can require at least 90% line and statement coverage. Hardhat 3 does not report branch coverage; use Foundry’s `forge coverage` if you need it. Coverage shows only that code was executed, not that the assertions are sufficient. Key properties still need fuzzing or invariant tests.

### 4. Auditing Best Practices

#### 4.1 Internal Audit Checklist

```markdown
### Security Checks
- [ ] No reentrancy vulnerabilities (use the CEI pattern or a reentrancy guard)
- [ ] Arithmetic uses the built-in checks in Solidity 0.8.0+; every `unchecked` block and narrowing type conversion has been reviewed
- [ ] The permitted callers of every public/external function have been confirmed
- [ ] All external calls check return values
- [ ] Authentication does not rely on tx.origin
- [ ] Block variables are not used to generate random numbers
- [ ] Oracle data is validated (multiple sources, TWAP, freshness, etc.)

### Code Quality
- [ ] No unused variables or functions
- [ ] Key operations emit events for off-chain indexing and monitoring
- [ ] Constants are marked constant/immutable
- [ ] The compiler and dependencies have no known vulnerabilities that affect this contract
- [ ] Complex logic is clearly commented

### Functional Verification
- [ ] The code implements all business rules
- [ ] State transitions work as expected
- [ ] Boundary conditions are handled correctly
- [ ] Gas optimizations do not compromise security
```

#### 4.2 Automated Auditing

For the commands and uses of tools such as Slither, Mythril, and Echidna, see [Smart Contract Auditing Tools](security_tools.md).

### 5. Postdeployment Best Practices

#### 5.1 Contract Verification

Publish and verify the source code so that users can check that it matches the on-chain bytecode:

```bash
# First configure the mainnet network and an Etherscan API key in hardhat.config.ts.
# The build profile must match the one used for deployment
npx hardhat verify --network mainnet --build-profile production --constructor-args-path constructor-args.ts 0xContractAddress
```

#### 5.2 Monitoring and Alerts

Contracts should emit events for key operations. For example, add the following to the contract in Section 1.2:

```solidity
event BidPlaced(address indexed bidder, uint256 amount);

// At the end of placeBid
emit BidPlaced(msg.sender, msg.value);
```

An off-chain program reads the events and decides whether they are abnormal. The threshold can be changed at any time without upgrading the contract:

```python
import time
from web3 import Web3

w3 = Web3(Web3.HTTPProvider("http://localhost:8545"))
auction = w3.eth.contract(address=CONTRACT_ADDRESS, abi=CONTRACT_ABI)
THRESHOLD = Web3.to_wei(1000, "ether")

def monitor(from_block):
    while True:
        latest = w3.eth.block_number
        if latest >= from_block:
            events = auction.events.BidPlaced().get_logs(from_block=from_block, to_block=latest)
            for event in events:
                if event["args"]["amount"] > THRESHOLD:
                    print(f"Large bid in block {event['blockNumber']}")  # Send an alert
            from_block = latest + 1
        time.sleep(12)
```

The script reads the latest block, so alerts are prompt, but a reorganization can replace that block. Read the `finalized` block when you need a final result.

#### 5.3 Upgrade Mechanisms

The following UUPS example applies to OpenZeppelin Contracts 5.5 and later. `_disableInitializers()` prevents the implementation contract from being initialized directly and taken over by someone else.

```solidity
pragma solidity ^0.8.24;

import {OwnableUpgradeable} from "@openzeppelin/contracts-upgradeable/access/OwnableUpgradeable.sol";
import {Initializable} from "@openzeppelin/contracts/proxy/utils/Initializable.sol";
import {UUPSUpgradeable} from "@openzeppelin/contracts/proxy/utils/UUPSUpgradeable.sol";

contract UpgradeableAuction is Initializable, OwnableUpgradeable, UUPSUpgradeable {
    /// @custom:oz-upgrades-unsafe-allow constructor
    constructor() {
        _disableInitializers();
    }

    function initialize(address initialOwner) external initializer {
        __Ownable_init(initialOwner);
    }

    // Only the owner can upgrade the contract
    function _authorizeUpgrade(address) internal override onlyOwner {}
}
```

When deploying the proxy, call `initialize` in the same transaction so that no one else can initialize it first. Before an upgrade, check the storage layout with the OpenZeppelin Upgrades plugin. Upgrade authority should preferably be controlled by both a multisignature contract and a timelock.

### 6. Quick Reference for Common Vulnerabilities

| Vulnerability | Symptom | Safeguards | Detection Tools |
|------|------|--------|---------|
| Reentrancy | The same balance is withdrawn repeatedly | CEI pattern, reentrancy guard | Slither, Mythril |
| Integer overflow | A balance wraps around to a very large value or to 0 | Solidity 0.8.0+, careful use of `unchecked` | Mythril |
| Missing access control | Anyone can call critical functions | `onlyOwner`, `AccessControl` | Slither finds some cases; the rest need manual review |
| Ignored external call failures | Inconsistent state | Check return values, use SafeERC20 | Slither, Mythril |
| Timestamp dependence | Random results are predictable | Verifiable random functions, tolerance in time conditions | Slither, Mythril |
| Flash loan manipulation | Oracle prices or liquidity are briefly distorted | Multisource oracles, TWAP, price impact limits, circuit breakers | Property-based testing, on-chain monitoring |
| Front-running | Another transaction jumps ahead | Batch auctions, commit-reveal | On-chain analysis |

### 7. Resources and Toolchain

**References**:
- [OpenZeppelin Contracts](https://docs.openzeppelin.com/contracts/5.x/): An audited contract library and its documentation
- [Solidity Security Considerations](https://docs.soliditylang.org/en/latest/security-considerations.html): Security guidance in the official documentation
- Classification and acceptance standards from OWASP, the EEA, and others: See [Smart Contract Auditing Tools](security_tools.md)

**Tools**:
- Hardhat: A JavaScript/TypeScript development and testing framework
- Foundry: A development toolchain written in Rust that supports tests written in Solidity
- Truffle: [Consensys announced its sunset in September 2023](https://consensys.com/blog/consensys-announces-the-sunset-of-truffle-and-ganache-and-new-hardhat), and the repository has been archived. Existing projects should migrate to Hardhat or Foundry
- Etherscan API: Queries on-chain data
