## Working with Smart Contracts

This section uses Hardhat’s local simulated network to demonstrate how to write, compile, deploy, and call a contract. The same project can later target a testnet such as Sepolia. Since the Merge, Geth has required a consensus client to run, so older tutorials that mine and deploy contracts from the Geth console no longer apply.

### Initialize the Project

Install Node.js 22.13.0 or later, then create a Hardhat 3 project with the Viem template used in this example.

```bash
mkdir hardhat-example
cd hardhat-example
npx hardhat@3 --init --template node-test-runner-viem
npx hardhat test
```

The generated project includes `contracts/`, `test/`, `ignition/modules/`, and `hardhat.config.ts`, among other files and directories.

### Create the Contract

Create `contracts/TestContract.sol`.

```solidity
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

contract TestContract {
    function multiply(uint256 a) public pure returns (uint256) {
        return a * 7;
    }
}
```

Compile the contract.

```bash
npx hardhat compile
```

Hardhat downloads and runs the Solidity compiler version specified in the project configuration and generates the bytecode and ABI.

### Deploy Locally

Use Hardhat Ignition to define the deployment process. Create `ignition/modules/TestContract.ts`.

```typescript
import { buildModule } from "@nomicfoundation/hardhat-ignition/modules";

export default buildModule("TestContractModule", (m) => {
  const testContract = m.contract("TestContract");

  return { testContract };
});
```

To verify the deployment on a temporary simulated network, run:

```bash
npx hardhat ignition deploy ignition/modules/TestContract.ts
```

If you need a local JSON-RPC node that stays running, start it in one terminal:

```bash
npx hardhat node
```

In a second terminal, deploy to the local node:

```bash
npx hardhat ignition deploy ignition/modules/TestContract.ts --network localhost
```

The output includes the contract address. When switching to a testnet such as Sepolia, configure the RPC URL and deployment account in `hardhat.config.ts`. Store the private key in an environment variable or a Hardhat configuration variable. Keep it out of the code repository.

### Call the Contract

During debugging, you can use the Hardhat console to deploy and call the contract on a local simulated network.

```bash
npx hardhat console
```

```javascript
> const { viem } = await network.create()
> const c = await viem.deployContract("TestContract")
> await c.read.multiply([10n])
70n
```

Once the contract is deployed to a local node or testnet, a frontend, script, or command-line tool can call it through its address and ABI. For example, with Foundry’s `cast`:

```bash
cast call <CONTRACT_ADDRESS> "multiply(uint256)(uint256)" 10 --rpc-url http://127.0.0.1:8545
```

### When to Use a Private Geth Network

To test how the execution and consensus layers behave across multiple nodes, [set up a private network with Kurtosis](https://geth.ethereum.org/docs/fundamentals/kurtosis) as described in the Geth documentation. A private Geth network requires both execution and consensus clients. Older tutorials that rely on mining or a single PoA client no longer apply.
