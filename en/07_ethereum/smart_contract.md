## Working with Smart Contracts

Ethereum smart contract developers generally no longer use the Geth console directly, rely on legacy built-in JavaScript objects, or mine on private PoW chains. Since the Merge, Geth has served as an execution client, and a full node also requires a consensus client. The local mining and JavaScript console deployment workflows in older tutorials are no longer suitable for current development.

This section uses Hardhat’s local development network to demonstrate how to write, compile, deploy, and call a contract. This approach closely follows current DApp development practices and makes it easy to switch to a testnet such as Sepolia.

### Initialize the Project

Use Node.js 22.13.0 or a later supported release. Create a Hardhat project with the Viem template used in this example.

```bash
mkdir hardhat-example
cd hardhat-example
npx hardhat --init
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

Hardhat manages the Solidity compiler based on the project configuration. You do not need to copy the output of `solc --bin` and `solc --abi` into the console manually.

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

If you have already deployed the contract to a local node or testnet, you can use its address and ABI to call it from a frontend, a script, or a command-line tool. Foundry’s `cast` is also a common choice for quickly reading from and writing to contracts.

```bash
cast call <CONTRACT_ADDRESS> "multiply(uint256)(uint256)" 10 --rpc-url http://127.0.0.1:8545
```

### When to Use a Private Geth Network

To test how the execution and consensus layers behave across multiple nodes, rather than for routine contract development, consult Geth’s official documentation on private networks with Kurtosis. Private Geth networks now require both execution and consensus clients. Older tutorials that rely on mining or a single PoA client no longer apply.
