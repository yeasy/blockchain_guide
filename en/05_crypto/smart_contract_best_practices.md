## Best Practices for Secure Smart Contract Development

Smart contracts are nearly impossible to modify once deployed and often control substantial funds. They therefore require higher security standards than traditional software. This section summarizes widely accepted industry practices to help developers prevent security incidents throughout the contract lifecycle.

### 1. Design Best Practices

#### 1.1 Minimize Complexity

**Core principle**: Simpler code is easier to audit and verify and tends to have fewer vulnerabilities.

**Recommendations**:
- Single responsibility: Give each contract one core function to keep it manageable.
- Modular design: Break complex logic into small, independent contracts.
- Avoid overoptimization: Prioritize readability and security over gas savings.

**Example - Poor practice**:

```solidity
pragma solidity ^0.8.24;

// One contract handles too many responsibilities: transfers, staking, governance, oracles, etc.
contract Monolith {
    // Hundreds of lines of code mix unrelated logic
    function complexFunction() public {
        // The longer the code, the more likely it is to contain vulnerabilities
    }
}
```

**Example - Good practice**:

```solidity
// Separate responsibilities and use interfaces to define clear boundaries
pragma solidity ^0.8.24;

import {IERC20} from "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import {SafeERC20} from "@openzeppelin/contracts/token/ERC20/utils/SafeERC20.sol";
import {ReentrancyGuard} from "@openzeppelin/contracts/utils/ReentrancyGuard.sol";

interface IOracle {
    function getPrice(address token) external view returns (uint256);
}

contract TransferModule {
    using SafeERC20 for IERC20;

    IERC20 public immutable token;

    constructor(IERC20 token_) {
        token = token_;
    }

    function safeTransfer(address to, uint256 amount) external {
        token.safeTransfer(to, amount);
    }
}

contract StakingModule is ReentrancyGuard {
    using SafeERC20 for IERC20;

    IERC20 public immutable token;
    mapping(address => uint256) public stakes;

    constructor(IERC20 token_) {
        token = token_;
    }

    function stake(uint256 amount) external nonReentrant {
        require(amount > 0, "Zero amount");       // Checks
        stakes[msg.sender] += amount;             // Effects
        token.safeTransferFrom(                   // Interactions
            msg.sender,
            address(this),
            amount
        );
    }
}
```

In production contracts, external entry points such as `unstake` and `claim` that share the `stakes` state should follow the same Checks-Effects-Interactions (CEI) pattern and use the same reentrancy protection. For tokens that charge transfer fees or rebase, use the change in balance for accounting.

#### 1.2 State Machine Design

**Core principle**: Define explicit rules for state transitions to prevent the contract from entering invalid states.

```solidity
pragma solidity ^0.8.0;

contract SafeAuction {
    enum State { Created, Active, Ended, Settled }
    State public state = State.Created;
    uint public endTime;
    mapping(address => uint) public bids;

    // State modifier
    modifier atState(State _state) {
        require(state == _state, "Invalid state");
        _;
    }

    function startAuction() public atState(State.Created) {
        state = State.Active;
        endTime = block.timestamp + 7 days;
    }

    function placeBid() public payable atState(State.Active) {
        require(block.timestamp < endTime, "Auction has ended");
        require(msg.value > 0, "Bid must be positive");
        bids[msg.sender] += msg.value;
    }

    function endAuction() public atState(State.Active) {
        require(block.timestamp >= endTime, "Auction not ended");
        state = State.Ended;
    }

    function settle() public atState(State.Ended) {
        state = State.Settled;
        // Settlement logic
    }
}
```

#### 1.3 Define Business Rules and Constraints Explicitly

Document all constraints clearly in the code. They will serve as the basis for subsequent audits.

```solidity
/**
 * @title SafeTokenVault
 * @notice Token custody contract
 * @dev Business constraints:
 *  1. Limit each withdrawal to 50% of the balance to prevent sudden large withdrawals
 *  2. Allow at most one withdrawal per account per day
 *  3. In an emergency (>50% of users freeze their accounts), start a cooldown period
 */
contract SafeTokenVault {
    uint public constant MAX_WITHDRAWAL_PERCENT = 50; // Withdraw at most 50%
    uint public constant WITHDRAWAL_COOLDOWN = 1 days;

    mapping(address => uint) public balances;
    mapping(address => uint) public lastWithdrawal;
    mapping(address => bool) public frozenAccounts;

    function balanceOf(address account) public view returns (uint) {
        return balances[account];
    }

    function withdraw(uint amount) external {
        require(block.timestamp >= lastWithdrawal[msg.sender] + WITHDRAWAL_COOLDOWN,
                "Too frequent withdrawals");
        require(amount <= balanceOf(msg.sender) * MAX_WITHDRAWAL_PERCENT / 100,
                "Exceeds max withdrawal limit");
        require(!frozenAccounts[msg.sender], "Account frozen");

        // Implementation
    }
}
```

### 2. Coding Best Practices

#### 2.1 The Checks-Effects-Interactions Pattern

This is the standard pattern for preventing reentrancy attacks.

```solidity
pragma solidity ^0.8.0;

contract GoodWithdrawal {
    mapping(address => uint) public balances;

    // Poor pattern: interact first, update state afterward
    function badWithdraw(uint amount) external {
        (bool success, ) = msg.sender.call{value: amount}("");
        require(success);
        balances[msg.sender] -= amount;  // This line has not yet executed when reentry occurs
    }

    // Correct pattern: check -> update -> interact
    function goodWithdraw(uint amount) external {
        // 1. Checks: Verify preconditions
        require(balances[msg.sender] >= amount, "Insufficient balance");

        // 2. Effects: Update state
        balances[msg.sender] -= amount;

        // 3. Interactions: Make external calls
        (bool success, ) = msg.sender.call{value: amount}("");
        require(success, "Transfer failed");
    }
}
```

#### 2.2 Use a Reentrancy Guard

In complex scenarios where reentrancy cannot be ruled out entirely, use a reentrancy guard.

```solidity
pragma solidity ^0.8.24;

contract WithReentrancyGuard {
    uint private locked = 1;
    address public externalContract;

    modifier nonReentrant() {
        require(locked == 1, "No reentrancy");
        locked = 2;
        _;
        locked = 1;
    }

    function complexOperation() external nonReentrant {
        // The guard prevents reentry even when calling an untrusted external contract here
        (bool success, ) = externalContract.call("");
        require(success, "External call failed");
    }
}

// Alternatively, use OpenZeppelin's implementation
import {ReentrancyGuard} from "@openzeppelin/contracts/utils/ReentrancyGuard.sol";

contract SafeContract is ReentrancyGuard {
    function withdraw() public nonReentrant {
        // Code
    }
}
```

#### 2.3 Explicitly Handle Return Values from Low-Level Calls

```solidity
pragma solidity ^0.8.24;

import {IERC20} from "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import {SafeERC20} from "@openzeppelin/contracts/token/ERC20/utils/SafeERC20.sol";

contract ProperErrorHandling {
    using SafeERC20 for IERC20;

    address public token;

    // Poor practice: Ignore the return value
    function bad_transfer() public {
        address(0x123).call{value: 1 ether}("");  // Failures go unnoticed
        // Execution continues, potentially leaving the state inconsistent
    }

    // Good practice 1: Check the return value
    function good_transfer_v1() public {
        (bool success, ) = address(0x123).call{value: 1 ether}("");
        require(success, "Transfer failed");
    }

    // Good practice 2: Use a high-level interface
    function good_transfer_v2() public {
        require(
            IERC20(token).transfer(address(0x123), 1 ether),
            "Transfer failed"
        );
    }

    // Good practice 3: Use SafeERC20 for ERC-20 tokens that do not return a bool
    function good_transfer_v3() public {
        IERC20(token).safeTransfer(address(0x123), 1 ether);
    }
}
```

#### 2.4 Use Custom Errors to Explain Failures

Solidity 0.8.x supports custom errors in place of long error strings. Custom errors make ABI decoding and test assertions easier and help control gas costs.

```solidity
pragma solidity ^0.8.24;

contract CheckedAuction {
    enum State { Created, Active, Ended }

    error InvalidState(State expected, State actual);
    error BidMustBePositive();

    State public state = State.Created;

    modifier atState(State expected) {
        if (state != expected) {
            revert InvalidState(expected, state);
        }
        _;
    }

    function placeBid() external payable atState(State.Active) {
        if (msg.value == 0) {
            revert BidMustBePositive();
        }
        // Record the bid
    }
}
```

Tests should assert the specific error rather than simply match a string:

```typescript
await expect(auction.placeBid({ value: 0 }))
    .to.be.revertedWithCustomError(auction, "BidMustBePositive");
```

#### 2.5 Avoid Relying on block.timestamp for Critical Decisions

```solidity
pragma solidity ^0.8.0;

contract TimeDependenceIssues {
    uint lastRewardTime;

    function grantReward() private {
        // Reward distribution logic
    }

    // Poor practice: Rely solely on block.timestamp
    function vulnerable_reward() public {
        if (block.timestamp >= lastRewardTime + 1 days) {
            grantReward();
            lastRewardTime = block.timestamp;
        }
    }

    // Improved practice: Add safeguards
    function safe_reward() public {
        require(block.timestamp >= lastRewardTime + 1 days, "Too early");
        require(block.timestamp - lastRewardTime < 2 days, "Too late");
        grantReward();
        lastRewardTime = block.timestamp;
    }
}
```

#### 2.6 Enforce Strict Access Control

```solidity
pragma solidity ^0.8.24;

import {Ownable} from "@openzeppelin/contracts/access/Ownable.sol";
import {AccessControl} from "@openzeppelin/contracts/access/AccessControl.sol";

// Simple cases: Use Ownable
contract SimpleAccess is Ownable {
    constructor(address initialOwner) Ownable(initialOwner) {}

    function criticalFunction() public onlyOwner {
        // Only the owner can call this function
    }
}

// Complex cases: Use AccessControl to support multiple roles
contract ComplexAccess is AccessControl {
    bytes32 public constant ADMIN_ROLE = keccak256("ADMIN_ROLE");
    bytes32 public constant MODERATOR_ROLE = keccak256("MODERATOR_ROLE");

    constructor(address admin) {
        _grantRole(DEFAULT_ADMIN_ROLE, admin);
        _grantRole(ADMIN_ROLE, admin);
    }

    function withdraw() public onlyRole(ADMIN_ROLE) {
        // Only administrators can call this function
    }

    function moderate() public onlyRole(MODERATOR_ROLE) {
        // Only moderators can call this function
    }
}
```

### 3. Testing Best Practices

#### 3.1 Comprehensive Unit Tests

```typescript
// test/SafeAuction.test.ts
import { expect } from "chai";
import { network } from "hardhat";

const { ethers } = await network.create();

describe("SafeAuction", function () {
    let auction;
    let owner, bidder1, bidder2;

    beforeEach(async function () {
        [owner, bidder1, bidder2] = await ethers.getSigners();
        const Auction = await ethers.getContractFactory("SafeAuction");
        auction = await Auction.deploy();
        await auction.waitForDeployment();
    });

    describe("State transitions", function () {
        it("Should not allow bidding before auction starts", async function () {
            await expect(
                auction.connect(bidder1).placeBid({ value: ethers.parseEther("1") })
            ).to.be.revertedWith("Invalid state");
        });

        it("Should transition to Active state", async function () {
            await auction.startAuction();
            expect(await auction.state()).to.equal(1); // Active
        });
    });

    describe("Bid placement", function () {
        beforeEach(async function () {
            await auction.startAuction();
        });

        it("Should accept valid bids", async function () {
            const bidAmount = ethers.parseEther("1");
            await auction.connect(bidder1).placeBid({ value: bidAmount });
            expect(await auction.bids(bidder1.address)).to.equal(bidAmount);
        });

        it("Should reject bids after auction ends", async function () {
            // Advance time past the auction deadline
            await ethers.provider.send("evm_increaseTime", [7 * 24 * 60 * 60 + 1]);
            await ethers.provider.send("evm_mine");

            await expect(
                auction.connect(bidder1).placeBid({ value: ethers.parseEther("1") })
            ).to.be.revertedWith("Auction has ended");
        });
    });

    describe("Attack vectors", function () {
        it("Should prevent reentrancy in settlement", async function () {
            // Deploy the attack contract and run the test
            const AttackFactory = await ethers.getContractFactory("ReentrancyAttack");
            const attack = await AttackFactory.deploy(await auction.getAddress());
            await attack.waitForDeployment();
            // Test code
        });
    });

    describe("Edge cases", function () {
        it("Should handle zero amount bids", async function () {
            await auction.startAuction();
            await expect(
                auction.connect(bidder1).placeBid({ value: 0 })
            ).to.be.revertedWith("Bid must be positive");
        });

        it("Should handle uint256 overflow", async function () {
            // Test boundary values
            await auction.startAuction();
            const maxUint = ethers.MaxUint256;
            // Test logic
        });
    });
});
```

#### 3.2 Coverage Targets

```bash

# Run the coverage check
npx hardhat test --coverage

# Sample output:
# ¦ contracts/SafeAuction.sol ¦ 96.5 % ¦
# Targets: >95% statement coverage, >90% branch coverage
```

### 4. Auditing Best Practices

#### 4.1 Internal Audit Checklist

```markdown

## Smart Contract Audit Checklist

### Security Checks
- [ ] No reentrancy vulnerabilities (use the CEI pattern or a reentrancy guard)
- [ ] Integer overflow and underflow are handled (Solidity 0.8.0+ has built-in checks; consider SafeMath only for legacy v4 code)
- [ ] Access control is correct (all public functions check permissions)
- [ ] All external calls check return values
- [ ] Authentication does not rely on tx.origin
- [ ] No insecure random number generation
- [ ] Oracle data is validated (multiple sources, TWAP, etc.)

### Code Quality
- [ ] No unused variables or functions
- [ ] Events are emitted correctly for on-chain indexing
- [ ] Constants are marked constant/immutable
- [ ] Security libraries are up to date
- [ ] Code comments are clear, especially for complex logic

### Functional Verification
- [ ] The code implements all business rules
- [ ] State transitions work as expected
- [ ] Boundary conditions are handled correctly
- [ ] Gas optimizations do not compromise security
```

#### 4.2 Automated Auditing

```bash

# Run Slither
slither contracts/SafeAuction.sol

# Run Mythril
myth analyze contracts/SafeAuction.sol

# Run Echidna (requires property definitions)
echidna contracts/SafeAuction.sol --solc-args "--optimize"
```

### 5. Postdeployment Best Practices

#### 5.1 Contract Verification

```bash

# Verify the source code on a block explorer
npx hardhat verify --network mainnet --constructor-args-path constructor-args.ts 0xContractAddress
```

#### 5.2 Monitoring and Alerts

```solidity
pragma solidity ^0.8.0;

contract MonitorableAuction {
    address public owner = msg.sender;

    modifier onlyOwner() {
        require(msg.sender == owner, "Not owner");
        _;
    }

    event AuctionStarted(uint startTime, uint endTime);
    event BidPlaced(address indexed bidder, uint amount);
    event AuctionEnded(uint finalBid);
    event UnusualActivity(string reason);

    function startAuction() public onlyOwner {
        uint endTime = block.timestamp + 7 days;
        emit AuctionStarted(block.timestamp, endTime);
    }

    function placeBid() external payable {
        if (msg.value > 1000 ether) {
            emit UnusualActivity("Unusually large bid");
        }
        emit BidPlaced(msg.sender, msg.value);
    }
}
```

Off-chain monitoring example:

```python
import requests
from web3 import Web3

w3 = Web3(Web3.HTTPProvider('http://localhost:8545'))
contract = w3.eth.contract(address=CONTRACT_ADDRESS, abi=CONTRACT_ABI)

# Listen for unusual activity events
def monitor_events():
    while True:
        logs = w3.eth.get_logs({
            'address': CONTRACT_ADDRESS,
            'topics': [w3.keccak(text='UnusualActivity(string)')]
        })
        for log in logs:
            print(f"Alert: Unusual activity detected!")
            # Send an alert
```

#### 5.3 Upgrade Mechanisms

```solidity
pragma solidity ^0.8.24;

import {Initializable} from "@openzeppelin/contracts-upgradeable/proxy/utils/Initializable.sol";
import {OwnableUpgradeable} from "@openzeppelin/contracts-upgradeable/access/OwnableUpgradeable.sol";
import {UUPSUpgradeable} from "@openzeppelin/contracts-upgradeable/proxy/utils/UUPSUpgradeable.sol";

contract UpgradeableAuction is Initializable, OwnableUpgradeable, UUPSUpgradeable {
    uint256 public version;

    function initialize(address initialOwner) public initializer {
        __Ownable_init(initialOwner);
        __UUPSUpgradeable_init();
        version = 1;
    }

    function _authorizeUpgrade(address newImplementation) internal onlyOwner override {
        // Upgrade authorization logic
    }
}
```

### 6. Quick Reference for Common Vulnerabilities

| Vulnerability | Symptom | Safeguards | Detection Tools |
|------|------|--------|---------|
| Reentrancy | A balance is debited repeatedly | CEI pattern, reentrancy guard | Slither, Mythril |
| Integer overflow | A balance wraps around to a very large value (or from a very large value to 0) | Solidity 0.8.0+ | Slither |
| Missing access control | Anyone can call critical functions | onlyOwner, AccessControl | Slither |
| Ignored external call failures | Inconsistent state | Check return values, use SafeERC20 | Slither |
| Timestamp dependence | Miners can manipulate timestamps | Time windows, oracles | Mythril |
| Flash loan manipulation | Oracle data or liquidity is briefly distorted | Multisource oracles, TWAP, price impact limits, circuit breakers | Property-based testing, on-chain monitoring |
| MEV front-running | Another transaction jumps ahead of the original transaction | Batching, commit-reveal | On-chain analysis |

### 7. Resources and Toolchain

**Essential reading**:
- OpenZeppelin Contracts: An audited contract library. Examples use v5 paths and constructors by default.
- Official Solidity documentation: Language specification and security warnings.
- OWASP SCSVS / SCSTG / SCWE: Smart contract security requirements, testing guidance, and a catalog of weaknesses.
- EEA EthTrust Security Levels: A baseline for security levels in audits and acceptance reviews.
- SWC Registry: A reference for historical vulnerability IDs. It should not be the sole baseline for current assessments.

**Tools**:
- Hardhat: A development and testing framework.
- Truffle: An established development suite. ConsenSys announced its sunset in September 2023. Existing projects can consult the migration guide. Hardhat or Foundry is recommended for new projects.
- Foundry: A high-performance toolkit written in Rust.
- etherscan API: Access to on-chain data.

Applying these practices consistently helps secure smart contracts throughout design, coding, testing, auditing, and deployment.
