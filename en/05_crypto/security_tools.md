## Smart Contract Auditing Tools

Smart contract security tools use static analysis, symbolic execution, fuzzing, and other techniques to help developers find vulnerabilities before deployment. This section explains how to use the common tools, where each fits, and whether it is still maintained.

### 1. Slither

**Overview**: Slither is a static analysis framework developed by Trail of Bits. Written in Python, it supports Solidity and Vyper and integrates with CI pipelines, Hardhat, and Foundry projects.

**Key features**:
- **Fast**: Analyzes data flow and control flow without executing the code
- **Extensive detector library**: Includes about 100 detectors for issues such as reentrancy, unchecked return values, and unprotected self-destruct
- **Graded results**: Labels each finding with an impact (high, medium, low, informational, optimization) and a confidence level

**Usage examples**:

```bash
# Install Slither (requires Python 3.10 or later; analyzing a single file also requires solc)
pip install slither-analyzer

# Analyze a single contract
slither contract.sol

# Run the analysis from the root of a Hardhat or Foundry project
slither .

# Write a JSON report
slither contract.sol --json results.json
```

**Typical detection scenarios**:
```solidity
pragma solidity ^0.8.24;

contract VulnerableContract {
    mapping(address => uint256) public balances;
    uint256 public fee;
    uint256 unusedVar; // Slither: unused state variable (unused-state)

    function deposit() external payable {
        balances[msg.sender] += msg.value;
    }

    function withdraw() external {
        uint256 amount = balances[msg.sender];
        require(amount > 0, "No balance");
        (bool success, ) = msg.sender.call{value: amount}("");
        require(success, "Transfer failed");
        balances[msg.sender] = 0; // Slither: state updated after an external call (reentrancy-eth)
    }

    // Anyone can change fee. Slither does not report missing business permissions like this one; they need manual review
    function setFee(uint256 newFee) external {
        fee = newFee;
    }
}
```

Slither reports reentrancy in the following form (file paths and line numbers omitted):

```text
Reentrancy in VulnerableContract.withdraw():
	External calls:
	- (success,None) = msg.sender.call{value: amount}()
	State variables written after the call(s):
	- balances[msg.sender] = 0
```

### 2. Mythril

**Overview**: Mythril is a symbolic execution tool for EVM bytecode developed by Consensys Diligence. It can analyze compiled Solidity code or a deployed contract. The latest release, v0.24.8, dates from March 2024 and does not support instructions introduced by Ethereum’s Cancun upgrade, such as `MCOPY`. To analyze newer contracts, set the compilation target to Shanghai or an earlier EVM version.

**Key features**:
- **Symbolic execution**: Treats inputs as symbolic variables, explores execution paths within limits on time and the number of transactions, and gives the transaction sequence that triggers a vulnerability
- **Bytecode analysis**: Works without source code
- **Assertion checking**: Reports `assert` failures that can be triggered, which can be used to verify custom properties
- **Control flow graphs**: Exported with the `-g` option

**Usage examples**:

```bash
# Install Mythril (officially supports Python 3.7–3.10)
pip install mythril

# Analyze contract source code, exploring at most 3 transactions for up to 300 seconds
myth analyze contract.sol -t 3 --execution-timeout 300

# Analyze a contract on mainnet (requires an Infura project ID; --rpc can specify another node)
myth analyze -a 0x06012c8cf97bead5deae237070f9587f8e7a266d --infura-id "$INFURA_ID"

# Write a JSON report for integration with other tools
myth analyze contract.sol -o jsonv2
```

**Limitations**:
- The number of paths grows quickly with contract size, making it unsuitable for large contracts
- Scenarios involving external calls may produce false positives, and business logic flaws still require manual review

### 3. Echidna

**Overview**: Echidna is a property-based fuzzing tool from Trail of Bits. It explores a contract’s state space by generating random sequences of transactions.

**Key features**:
- **Property testing**: Developers define properties that should always hold. Echidna tries to construct transaction sequences that violate them and automatically simplifies those it finds
- **Coverage guidance**: Keeps inputs that increase coverage, gradually reaching deeper states
- **Multicontract testing**: Can call several contracts that interact with one another

**Usage example**:

The `transfer` function below caches both balances before writing them back. When an account transfers to itself, the second write overwrites the first, and the balance grows out of nowhere.

```bash
cat > Token.sol << 'EOF'
pragma solidity ^0.8.24;

contract Token {
    uint256 public constant TOTAL = 10_000;
    mapping(address => uint256) public balances;

    constructor() {
        balances[msg.sender] = TOTAL;
    }

    function transfer(address to, uint256 amount) public {
        uint256 fromBalance = balances[msg.sender];
        uint256 toBalance = balances[to];
        require(fromBalance >= amount);
        balances[msg.sender] = fromBalance - amount;
        balances[to] = toBalance + amount;
    }

    // Property functions start with echidna_; returning false means the property is violated
    function echidna_balance_within_total() public view returns (bool) {
        return balances[msg.sender] <= TOTAL;
    }
}
EOF

# Run in the official image after selecting a solc version
docker run --rm -v "$(pwd)":/src ghcr.io/crytic/echidna/echidna \
  bash -c "solc-select install 0.8.24 && solc-select use 0.8.24 && echidna /src/Token.sol --contract Token"
```

**Limitations**:
- Passing the tests does not mean there are no vulnerabilities. Effectiveness depends on the quality of the property definitions

Foundry’s `forge test` also supports fuzzing and [invariant testing](https://www.getfoundry.sh/guides/invariant-testing) (functions that start with `invariant_`). Projects already using Foundry can rely on it directly.

### 4. Hardhat and OpenZeppelin Upgrades

**Overview**: Hardhat is a framework for development, testing, and deployment. It has no vulnerability detection rules of its own, so run Slither and Mythril separately as CLI tools, pre-commit hooks, or CI steps. OpenZeppelin’s `@openzeppelin/hardhat-upgrades` plugin deploys and upgrades proxy contracts and checks that the storage layouts of the old and new implementations are compatible.

The following examples use Hardhat 3. Its configuration and assertions differ from those in Hardhat 2.

```bash
# Initialize the project (requires Node.js 22.13 or later) and choose the Mocha + Ethers template
npx hardhat --init

# Install the OpenZeppelin contract library and upgrades plugin
npm install --save-dev @openzeppelin/contracts @openzeppelin/contracts-upgradeable @openzeppelin/hardhat-upgrades
```

```typescript
// hardhat.config.ts
import { defineConfig } from "hardhat/config";
import hardhatToolboxMochaEthers from "@nomicfoundation/hardhat-toolbox-mocha-ethers";
import hardhatUpgrades from "@openzeppelin/hardhat-upgrades";

export default defineConfig({
  plugins: [hardhatToolboxMochaEthers, hardhatUpgrades],
  solidity: "0.8.24"
});
```

```bash
# Run tests
npx hardhat test

# Run coverage analysis
npx hardhat test --coverage

# Run security scans as separate steps
slither .
myth analyze contracts/VulnerableContract.sol -o jsonv2
```

**Test example**:

An attack contract can show whether a tool’s warning is real. Place the following contract in the same file as the `VulnerableContract` shown earlier:

```solidity
contract ReentrancyAttack {
    VulnerableContract private immutable target;

    constructor(VulnerableContract target_) {
        target = target_;
    }

    function attack() external payable {
        target.deposit{value: msg.value}();
        target.withdraw();
    }

    // Withdraw again on receiving funds until the target contract runs short
    receive() external payable {
        if (address(target).balance >= msg.value) {
            target.withdraw();
        }
    }
}
```

```typescript
import { expect } from "chai";
import { network } from "hardhat";

const { ethers } = await network.create();

describe("VulnerableContract", function () {
    it("lets a reentrancy attack take other users' deposits", async function () {
        const [, depositor, attacker] = await ethers.getSigners();
        const target = await ethers.deployContract("VulnerableContract");
        await target.connect(depositor).deposit({ value: ethers.parseEther("5") });

        const attack = await ethers.deployContract("ReentrancyAttack", [await target.getAddress()]);
        await attack.connect(attacker).attack({ value: ethers.parseEther("1") });

        // The attacker deposits 1 ETH and withdraws 6 ETH
        expect(await ethers.provider.getBalance(await attack.getAddress()))
            .to.equal(ethers.parseEther("6"));
    });
});
```

After the contract is fixed with the CEI pattern, the second withdrawal fails because the balance is zero, and the entire attack transaction reverts. Change the assertion to `await expect(attack.attack(...)).to.revert(ethers)`.

### 5. Manticore

Manticore is a symbolic execution tool developed by Trail of Bits that supports EVM bytecode, Linux ELF binaries, and WASM. Its [official repository](https://github.com/trailofbits/manticore) was archived in June 2026, and the last release, 0.3.7, dates from 2022. It is suitable only for reproducing earlier research. New projects should choose tools that are still maintained.

### 6. Comprehensive Security Audit Practices

Projects usually combine several tools:

```text
1. Development (every commit)
   ├─ Hardhat or Foundry: Unit and integration tests
   └─ Slither: Quickly identify common vulnerabilities

2. In-depth testing
   ├─ Echidna or Foundry: Long property-testing runs to find edge cases
   ├─ Mythril: Symbolic execution of critical contracts
   └─ Tests on a mainnet fork

3. Manual review
   ├─ Code review (verify logic and check permissions)
   └─ Design review (architecture security and upgrade mechanisms)

4. Before and after launch
   ├─ Audit by an independent security firm
   ├─ Operation on a testnet
   └─ Bug bounty program and on-chain monitoring
```

### 7. Tool Comparison

| Tool | Type | Best Use | Main Limitation |
|------|------|---------|---------|
| Slither | Static analysis | Quick screening on every commit | Findings need manual triage; rarely finds business logic flaws |
| Mythril | Symbolic execution | In-depth analysis of a single contract or on-chain bytecode | Slow; does not support newer EVM instructions |
| Echidna | Fuzzing | Checking properties that must hold after many transactions | Depends on the property definitions; cannot prove the absence of vulnerabilities |
| Foundry | Development and testing framework | Unit, fuzz, and invariant tests written in Solidity | Same as Echidna |
| Hardhat | Development and testing framework | Compilation, testing, local mainnet forks | No vulnerability detection rules |
| Manticore | Symbolic execution (archived) | Reproducing earlier results | No longer maintained |

Another tool, Securify, is not recommended for new projects. The v1 repository is deprecated and points to [Securify v2](https://github.com/eth-sri/securify2), which has itself seen almost no updates since 2021.

### 8. Security Classifications and Acceptance Criteria

- **OWASP Smart Contract Security**: [SCSVS, SCSTG, and SCWE](https://scs.owasp.org/) provide a security requirements checklist, a testing guide, and a weakness enumeration for development, testing, and acceptance reviews. The 2026 edition of the [Smart Contract Top 10](https://scs.owasp.org/sctop10/) lists access control vulnerabilities first.
- **EEA EthTrust Security Levels**: Defines three security levels (S, M, and Q) and the requirements for each. It helps audit teams and project owners agree on acceptance criteria. [Version 3](https://entethalliance.org/specs/ethtrust-sl/), the current release, was published in March 2025.
- **SWC Registry**: Useful for looking up historical vulnerability identifiers and mapping findings from older reports. The [official site](https://swcregistry.io/) states that the content has not been thoroughly updated since 2020. It should not serve as the sole acceptance baseline.

### 9. Recommended Best Practices

1. **Start early**: Add security checks to the CI/CD pipeline during development
2. **Cross-check findings**: Each tool has its own blind spots, so do not rely on only one
3. **Manage false positives**: Record the reason once a false positive is confirmed, then exclude it in the configuration
4. **Use mature libraries**: Prefer audited libraries such as OpenZeppelin over custom implementations
5. **Document intent**: Comment complex logic so auditors can check it against the code

Tools can reduce the number of vulnerabilities, but they cannot replace a manual audit.
