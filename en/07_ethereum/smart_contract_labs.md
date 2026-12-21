## Smart Contract Development Lab Guide

These labs cover writing, deploying, and calling smart contracts on a local test chain. The exercises use no real ether. The optional public testnet exercise at the end of Lab 5 requires an internet connection and test tokens.

### Lab 0: Set Up the Development Environment

#### 0.1 Use Remix IDE (No Local Installation Required)

Open [Remix IDE](https://remix.ethereum.org) in your browser.

**Advantages**:
- Runs in your browser without installation
- Includes a compiler and debugger
- Connects directly to local blockchains and testnets

**Create your first contract**:

1. Open Remix IDE.
2. In the file pane on the left, click “+” to create a file.
3. Name it `HelloWorld.sol`.
4. Enter the following code:

```solidity
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

contract HelloWorld {
    string public message = "Hello, Blockchain!";

    function updateMessage(string memory newMessage) public {
        message = newMessage;
    }

    function getMessage() public view returns (string memory) {
        return message;
    }
}
```

5. Click the “Solidity Compiler” icon on the left (it looks like a building block).
6. Select compiler version `0.8.0` or later.
7. Click “Compile HelloWorld.sol”.
8. Once compilation succeeds, open [Deploy & Run](https://remix-ide.readthedocs.io/en/latest/run.html). Select **Remix VM** as the environment, choose `HelloWorld`, and click **Deploy**. This exercise runs entirely in your browser.
9. Expand the deployed instance and click `getMessage`. It should return `Hello, Blockchain!`.
10. Enter `"Hello, Remix!"` next to `updateMessage` and click the button. Once the transaction completes, call `getMessage` again. It should return `Hello, Remix!`.

You can stop here for the browser exercise. The remaining labs use Hardhat locally.

#### 0.2 Set Up a Local Hardhat Development Environment

Hardhat is a widely used Ethereum development framework that supports testing, debugging, deployment, and local blockchain simulation. This lab uses the Hardhat 3 toolchain with TypeScript, Mocha, and ethers.js.

First, run `node --version`. According to [Hardhat’s Node.js support policy](https://hardhat.org/docs/reference/nodejs-support), Hardhat 3 supports Node.js 22.x starting with 22.13.0, as well as subsequent even-numbered major versions that are still maintained.

**Installation steps**:

```bash
# Create the project directory
mkdir ethereum-learning
cd ethereum-learning

# Initialize a Hardhat 3 project in the empty directory
npx hardhat@3 --init --template mocha-ethers
```

**Project structure**:

```text
ethereum-learning/
├── contracts/
│   ├── Counter.sol           # Sample contract
│   └── Counter.t.sol         # Solidity tests (optional)
├── ignition/
│   └── modules/
│       └── Counter.ts        # Hardhat Ignition deployment module
├── test/
│   └── Counter.ts            # TypeScript test file
├── scripts/
│   └── send-op-tx.ts         # Sample script included in the template
├── hardhat.config.ts         # Hardhat configuration
└── package.json
```

#### 0.3 Verify the Environment

```bash

# Compile the contracts
npx hardhat compile

# Run the tests
npx hardhat test
```

If both commands succeed, your development environment is ready.

### Lab 1: Deploy and Call a Simple Contract

**Objective**: Understand the basic structure of a contract, how to deploy it, and how to query its state.

**Contract code** (`contracts/SimpleStorage.sol`):

```solidity
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

contract SimpleStorage {
    // State variable: stored persistently on the blockchain
    uint256 public storedValue;

    // Event: off-chain applications can listen for it
    event ValueChanged(uint256 indexed newValue, address indexed changer);

    // Function: modifies state (costs gas)
    function setValue(uint256 newValue) public {
        storedValue = newValue;
        emit ValueChanged(newValue, msg.sender);
    }

    // Function: queries state (costs no gas)
    function getValue() public view returns (uint256) {
        return storedValue;
    }

    // Function: performs a calculation without modifying state
    function add(uint256 a, uint256 b) public pure returns (uint256) {
        return a + b;
    }
}
```

**Write the tests** (`test/SimpleStorage.test.ts`):

```typescript
import { expect } from "chai";
import { network } from "hardhat";

describe("SimpleStorage", function () {
    let ethers: any;
    let storage: any;
    let owner: any;

    // Run before each test
    beforeEach(async function () {
        ({ ethers } = await network.create());
        [owner] = await ethers.getSigners();
        storage = await ethers.deployContract("SimpleStorage");
        await storage.waitForDeployment();
    });

    describe("Initial state", function () {
        it("should have an initial value of 0", async function () {
            expect(await storage.getValue()).to.equal(0n);
        });

        it("should allow direct access to storedValue", async function () {
            expect(await storage.storedValue()).to.equal(0n);
        });
    });

    describe("setValue function", function () {
        it("should set a new value", async function () {
            await storage.setValue(42);
            expect(await storage.getValue()).to.equal(42n);
        });

        it("should emit a ValueChanged event", async function () {
            // Listen for the event
            await expect(storage.setValue(100))
                .to.emit(storage, "ValueChanged")
                .withArgs(100n, owner.address);
        });

        it("should overwrite the previous value on each call", async function () {
            await storage.setValue(10);
            expect(await storage.getValue()).to.equal(10n);

            await storage.setValue(20);
            expect(await storage.getValue()).to.equal(20n);
        });
    });

    describe("add function", function () {
        it("should add correctly", async function () {
            expect(await storage.add(5, 3)).to.equal(8n);
        });

        it("should handle large numbers", async function () {
            const big = 10n ** 18n;
            expect(await storage.add(big, big)).to.equal(big * 2n);
        });
    });

    describe("Gas usage analysis", function () {
        it("setValue is a state-changing transaction", async function () {
            const tx = await storage.setValue(50);
            const receipt = await tx.wait();
            if (receipt === null) throw new Error("Transaction not confirmed");
            console.log("Gas used by setValue:", receipt.gasUsed.toString());
            expect(receipt.gasUsed > 0n).to.equal(true);
        });

        it("getValue is a read-only call", async function () {
            // No gas is charged
            const result = await storage.getValue();
            expect(result).to.equal(0n);
        });
    });
});
```

**Run the tests**:

```bash
npx hardhat test test/SimpleStorage.test.ts
```

**Expected output**:

```text
SimpleStorage
  Initial state
    ✓ should have an initial value of 0
    ✓ should allow direct access to storedValue
  setValue function
    ✓ should set a new value
    ✓ should emit a ValueChanged event
    ✓ should overwrite the previous value on each call
  add function
    ✓ should add correctly
    ✓ should handle large numbers
  Gas usage analysis
    Gas used by setValue: <gasUsed from this transaction receipt>
    ✓ setValue is a state-changing transaction
    ✓ getValue is a read-only call

9 passing
```

### Lab 2: Token Contracts (ERC-20)

**Objective**: Understand standard contract interfaces and basic token operations (transfers and approvals).

For real-world projects, use the `ERC20` implementation in OpenZeppelin Contracts v5 instead of implementing the entire standard from scratch. Typical v5 examples import `ERC20` from `@openzeppelin/contracts/token/ERC20/ERC20.sol` and define the supply mechanism in a derived contract. For example:

```solidity
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {ERC20} from "@openzeppelin/contracts/token/ERC20/ERC20.sol";

contract MyToken is ERC20 {
    constructor(uint256 initialSupply) ERC20("Simple Token", "STK") {
        _mint(msg.sender, initialSupply * 10 ** decimals());
    }
}
```

The following `SimpleToken` contract is a minimal teaching example that illustrates the core state variables and events of ERC-20. Do not reuse it directly in production.

**Contract code** (`contracts/SimpleToken.sol`):

```solidity
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

contract SimpleToken {
    string public name = "Simple Token";
    string public symbol = "STK";
    uint8 public decimals = 18;
    uint256 public totalSupply;

    // Account balances
    mapping(address => uint256) public balanceOf;

    // Allowances: owner => spender => amount
    mapping(address => mapping(address => uint256)) public allowance;

    // Events
    event Transfer(address indexed from, address indexed to, uint256 value);
    event Approval(address indexed owner, address indexed spender, uint256 value);

    // Constructor: initialize the token supply
    constructor(uint256 initialSupply) {
        totalSupply = initialSupply * 10 ** uint256(decimals);
        balanceOf[msg.sender] = totalSupply;
    }

    // Transfer function
    function transfer(address to, uint256 value) public returns (bool) {
        require(to != address(0), "Invalid address");
        require(balanceOf[msg.sender] >= value, "Insufficient balance");

        balanceOf[msg.sender] -= value;
        balanceOf[to] += value;

        emit Transfer(msg.sender, to, value);
        return true;
    }

    // Approval function: allow spender to spend your tokens
    function approve(address spender, uint256 value) public returns (bool) {
        allowance[msg.sender][spender] = value;
        emit Approval(msg.sender, spender, value);
        return true;
    }

    // Delegated transfer: spender transfers the owner's tokens
    function transferFrom(address from, address to, uint256 value) public returns (bool) {
        require(from != address(0), "Invalid address");
        require(to != address(0), "Invalid address");
        require(balanceOf[from] >= value, "Insufficient balance");
        require(allowance[from][msg.sender] >= value, "Insufficient allowance");

        balanceOf[from] -= value;
        balanceOf[to] += value;
        allowance[from][msg.sender] -= value;

        emit Transfer(from, to, value);
        return true;
    }
}
```

**Test code** (`test/SimpleToken.test.ts`):

```typescript
import { expect } from "chai";
import { network } from "hardhat";

describe("SimpleToken", function () {
    let ethers: any;
    let token: any;
    let owner: any, alice: any, bob: any;

    beforeEach(async function () {
        ({ ethers } = await network.create());
        [owner, alice, bob] = await ethers.getSigners();

        token = await ethers.deployContract("SimpleToken", [1000]); // Initial supply of 1000 tokens
        await token.waitForDeployment();
    });

    describe("Initialization", function () {
        it("should have the correct total supply", async function () {
            const expected = ethers.parseEther("1000");
            expect(await token.totalSupply()).to.equal(expected);
        });

        it("should allocate the entire initial supply to the owner", async function () {
            const balance = await token.balanceOf(owner.address);
            expect(balance).to.equal(await token.totalSupply());
        });
    });

    describe("Transfers", function () {
        it("should transfer tokens", async function () {
            const amount = ethers.parseEther("100");
            await token.transfer(alice.address, amount);

            expect(await token.balanceOf(alice.address)).to.equal(amount);
            expect(await token.balanceOf(owner.address)).to.equal(
                ethers.parseEther("900")
            );
        });

        it("should emit a Transfer event", async function () {
            const amount = ethers.parseEther("50");
            await expect(token.transfer(bob.address, amount))
                .to.emit(token, "Transfer")
                .withArgs(owner.address, bob.address, amount);
        });

        it("should reject transfers that exceed the balance", async function () {
            const tooMuch = ethers.parseEther("2000");
            await expect(
                token.transfer(alice.address, tooMuch)
            ).to.be.revertedWith("Insufficient balance");
        });
    });

    describe("Approvals and delegated transfers", function () {
        it("should grant an allowance", async function () {
            const amount = ethers.parseEther("100");
            await token.approve(alice.address, amount);

            expect(await token.allowance(owner.address, alice.address)).to.equal(amount);
        });

        it("should allow delegated transfers", async function () {
            const amount = ethers.parseEther("100");

            // owner authorizes alice to spend 100 tokens
            await token.approve(alice.address, amount);

            // alice transfers tokens to bob on behalf of owner
            await token.connect(alice).transferFrom(owner.address, bob.address, amount);

            expect(await token.balanceOf(bob.address)).to.equal(amount);
            expect(await token.allowance(owner.address, alice.address)).to.equal(0n);
        });

        it("should reject transfers that exceed the allowance", async function () {
            const approved = ethers.parseEther("50");
            const attempted = ethers.parseEther("100");

            await token.approve(alice.address, approved);

            await expect(
                token.connect(alice).transferFrom(owner.address, bob.address, attempted)
            ).to.be.revertedWith("Insufficient allowance");
        });
    });
});
```

**Run the tests**:

```bash
npx hardhat test test/SimpleToken.test.ts
```

### Lab 3: Set Up a Local Testnet with Hardhat Network or Anvil

Ganache and its legacy CLI have been discontinued and are no longer the default choice for a local blockchain in new projects. Use Hardhat Network for new projects. If you need a high-performance standalone local node, use Foundry Anvil.

**Hardhat Network (recommended default)**:

```bash
# In terminal 1, start a local JSON-RPC node from the project root
npx hardhat node
```

Leave the node running in this terminal. For Labs 4 and 5, use the same project directory in terminal 2 and the node’s preconfigured test accounts and balances. The `--network localhost` option connects both scripts to the same [local Hardhat node](https://hardhat.org/docs/guides/hardhat-node). If you restart the node, redeploy the contract before interacting with it again.

Hardhat Network features:
- Provides 20 test accounts by default, each with ample test ETH
- Integrates closely with Hardhat tests, debugging, stack traces, and console.log
- Supports testing features such as mainnet forks, snapshots, and time adjustments

**Foundry Anvil (optional standalone local node)**:

```bash
# After installing Foundry, start Anvil
anvil
```

If you choose Anvil, use it in place of the Hardhat node in this section. Both listen on port 8545 by default. If you need to start an experiment from the state of a remote chain, pass `--fork-url` and your RPC URL to Anvil.

Anvil features:
- Starts quickly and works well with Foundry, Forge, and Cast
- Provides 10 test accounts by default, each with 10,000 ETH
- Typically uses `http://127.0.0.1:8545` as the default RPC URL
- Supports forking, pinning a block number, automatic mining, and interval mining

Leave Anvil running. In terminal 2, you can run the `--network localhost` commands in Labs 4 and 5 without changing the template’s compiler configuration.

### Lab 4: Deploy a Contract to a Local Node

Make sure the local node from Lab 3 is still running. In terminal 2, go to the project root containing `hardhat.config.ts`. Use `contracts/SimpleStorage.sol` from Lab 1.

**Deployment script** (`scripts/deploy.ts`):

```typescript
import fs from "node:fs";
import { network } from "hardhat";

console.log("Starting deployment...");

const { ethers } = await network.create();

// Deploy the contract
const storage = await ethers.deployContract("SimpleStorage");
await storage.waitForDeployment();

const address = await storage.getAddress();
console.log(`SimpleStorage deployed to: ${address}`);

// Save the address by chain ID so the interaction script can read it on the same chain
const { chainId } = await ethers.provider.getNetwork();
fs.writeFileSync(
    `deployed-${chainId}.json`,
    JSON.stringify({ SimpleStorage: address }, null, 2)
);
```

**Run the deployment**:

```bash
npx hardhat run scripts/deploy.ts --network localhost
```

The script prints the contract address and writes it to `deployed-31337.json` in the project root for the next lab to read. The local node’s default chain ID is 31337.

### Lab 5: Interact with the Contract

**Create the interaction script** (`scripts/interact.ts`):

```typescript
import fs from "node:fs";
import { network } from "hardhat";

const { ethers } = await network.create();
const { chainId } = await ethers.provider.getNetwork();
const deployment = JSON.parse(fs.readFileSync(`deployed-${chainId}.json`, "utf8"));
const contractAddress = deployment.SimpleStorage;
const [signer] = await ethers.getSigners();
console.log(`Using account: ${signer.address}`);

// Connect to the deployed contract
const storage = await ethers.getContractAt("SimpleStorage", contractAddress, signer);

// Query the initial value
let value = await storage.getValue();
console.log(`Initial value: ${value}`);

// Set a new value (this triggers a transaction)
console.log("\nSetting the new value to 42...");
const tx = await storage.setValue(42);
console.log(`Transaction hash: ${tx.hash}`);

// Wait for transaction confirmation
const receipt = await tx.wait();
if (receipt === null) throw new Error("Transaction not confirmed");
console.log(`Transaction confirmed in block: ${receipt.blockNumber}`);

// Query the new value
value = await storage.getValue();
console.log(`New value: ${value}`);

// Add two numbers
const result = await storage.add(10, 20);
console.log(`\n10 + 20 = ${result}`);
```

**Run the interaction script**:

```bash
npx hardhat run scripts/interact.ts --network localhost
```

On the first run after deployment, you should see the initial value `0`, the new value `42`, and the sum `30`, in that order. If you run the interaction script again on the same node, the initial value will be `42`, the value written on the previous run.

#### Optional: Deploy, Interact with, and Verify a Contract on a Public Testnet

**Choose a testnet**:

- **Sepolia** (recommended): The default testnet for Ethereum application and smart contract development
- **Hoodi**: A testnet for validators, staking, and protocol upgrades. It is not the default choice for typical DApps.
- **Polygon Amoy**: The current Polygon PoS testnet, which replaces the previous Polygon PoS testnet

**Get test tokens only for the network you selected**:

```bash
# Visit a Sepolia faucet
# https://sepoliafaucet.com
# https://www.alchemy.com/faucets/ethereum-sepolia

# For Polygon Amoy test POL, use a third-party faucet listed in the Polygon documentation
# https://docs.polygon.technology/tools/gas/matic-faucet/
```

The Mocha + ethers template already defines the `sepolia` network in `hardhat.config.ts`. It reads the RPC URL and signing account from `SEPOLIA_RPC_URL` and `SEPOLIA_PRIVATE_KEY`. Keep the project’s existing compiler and build settings. If you switch to Polygon Amoy, add an HTTP network to the same `networks` object, set `chainId` to `80002`, and configure a separate RPC URL and test account for it.

The following example uses Sepolia. Set up a dedicated testnet account and get test ETH from a faucet. Enter the configuration for this test account when prompted:

```bash
npx hardhat keystore set SEPOLIA_RPC_URL
npx hardhat keystore set SEPOLIA_PRIVATE_KEY
```

Run the following commands in order from the project root. Both scripts use Sepolia and its chain ID to save and retrieve the contract address.

```bash
npx hardhat run scripts/deploy.ts --network sepolia --build-profile production
npx hardhat run scripts/interact.ts --network sepolia
```

To verify the public source code on Etherscan, add a `verify` field to `defineConfig` in the template’s `hardhat.config.ts`:

```diff
 export default defineConfig({
+  verify: { etherscan: { apiKey: configVariable("ETHERSCAN_API_KEY") } },
```

First, store your Etherscan API key in the keystore. Then replace `CONTRACT_ADDRESS` with the address printed by the deployment script in the previous step. Use the same build profile for verification that you used for deployment.

```bash
npx hardhat keystore set ETHERSCAN_API_KEY
npx hardhat verify --network sepolia --build-profile production CONTRACT_ADDRESS
```

### Lab 6: Analyze Gas Optimization

**Compare the contract before and after optimization**:

```solidity
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

// Unoptimized version
contract Unoptimized {
    uint256 public counter;

    function increment() public {
        counter = counter + 1;  // SLOAD + ADD (with overflow check) + SSTORE
    }
}

// Optimized version
contract Optimized {
    uint256 public counter;

    function increment() public {
        unchecked {  // Overflow checks are enabled by default as of 0.8.0. Disable them only if overflow is impossible.
            ++counter;  // This saves the overflow check, not SLOAD. For state variables, ++counter and counter+1 generate the same number of reads and writes.
        }
    }
}
```

**Analyze gas usage with a test script**:

```typescript
import { network } from "hardhat";

describe("Gas optimization", function () {
    it("compares ++ and +1", async function () {
        const { ethers } = await network.create();

        const unopt = await ethers.deployContract("Unoptimized");
        const opt = await ethers.deployContract("Optimized");
        await unopt.waitForDeployment();
        await opt.waitForDeployment();

        const tx1 = await unopt.increment();
        const receipt1 = await tx1.wait();
        if (receipt1 === null) throw new Error("Transaction not confirmed");
        const gas1 = receipt1.gasUsed;

        const tx2 = await opt.increment();
        const receipt2 = await tx2.wait();
        if (receipt2 === null) throw new Error("Transaction not confirmed");
        const gas2 = receipt2.gasUsed;

        const saved = gas1 - gas2;
        const percent = Number(saved * 10000n / gas1) / 100;

        console.log(`counter+1: ${gas1} gas`);
        console.log(`++counter: ${gas2} gas`);
        console.log(`Savings: ${saved} gas (${percent.toFixed(2)}%)`);
    });
});
```

### Summary

After completing these labs, you should know how to:

1. ✓ Set up Remix and Hardhat development environments
2. ✓ Write and compile basic contracts
3. ✓ Write and run unit tests
4. ✓ Deploy contracts locally and on testnets
5. ✓ Interact with contracts and listen for events
6. ✓ Optimize gas usage and analyze performance

**Suggested next steps**:
- Study advanced Solidity features (inheritance, interfaces, and libraries)
- Read and analyze contract code from existing projects
- Participate in a hackathon and build a real-world project
- Audit code and learn security best practices

As you work through the labs, verify your results against local test assertions, transaction receipts, and values read from the contracts.
