## Cross-Chain Protocols and Interoperability

Ethereum, Solana, Polkadot, and Cosmos each have their own ledgers, consensus, and execution environments. A contract on one chain cannot directly read the state of another. Cross-chain protocols prove to one chain that an event took place on another, so that assets can be transferred or contracts called.

### 1. Core Challenges of Cross-Chain Interoperability

#### 1.1 Three Key Dimensions

**(1) Asset Transfer**

Assets usually reach the destination chain in one of three ways:

- **Lock and mint**: The original asset is locked on the source chain, and an equal amount of a wrapped asset is minted on the destination chain. The wrapped asset is only as good as the locked collateral and may lose its backing if the bridge is compromised.
- **Burn and mint**: The issuer issues the same asset natively on several chains. A transfer burns it on the source chain and mints it on the destination chain, as in [CCTP](https://developers.circle.com/cctp) for USDC. No wrapped asset is created, but users must trust the issuer.
- **Liquidity pools**: The protocol keeps assets on each chain in advance. Users deposit on the source chain and withdraw from a pool on the destination chain. Transfers are fast but limited by the balance of the destination pool.

Lock and mint works as follows:

```text
Step 1: The user sends 1 WETH to the bridge contract on Ethereum, which locks it
Step 2: The protocol confirms that the lock transaction has reached the required finality
Step 3: The destination contract verifies the message and mints 1 wrapped WETH
Step 4: To redeem, the user burns the wrapped WETH first, then unlocks WETH on Ethereum
```

**(2) Message Passing**

Cross-chain applications also need to send arbitrary messages, such as voting on one chain and executing the result on another. The two chains share no transaction, so execution on the destination chain may be delayed or fail even after the source transaction succeeds. The application must handle timeouts, retries, refunds, and duplicate delivery itself.

**(3) State Verification**

The security of a protocol depends on how the destination chain knows that an event really happened on the source chain. There are three common approaches:

| Method | How it works | Main trust assumption |
|--------|--------------|------------------------|
| External validators | A group of off-chain nodes observes the source chain and signs | A threshold of nodes will not collude or be compromised together |
| Light client | The destination chain verifies the source chain’s block headers, consensus signatures, and state proofs | The source chain’s consensus is secure and the light client is implemented correctly |
| Local verification | Each party checks the state of the other chain, as with hashed timelocks | Both parties are online within the time limit and both chains confirm transactions in time |

A light client does not re-execute source chain transactions, so it cannot detect an invalid state approved by the source chain’s own validators.

### 2. Types of Cross-Chain Solutions

#### 2.1 Bridges

A bridge deploys contracts on two chains. Relayers carry messages between them, and validators or a proof system decide whether a message is genuine. With external validators, the process is:

```text
1. The user deposits an asset on the source chain, and the bridge contract records an event
2. Each validator observes the source chain and signs after finality
3. A relayer collects the signatures and submits them to the destination chain
4. The destination contract checks the signers, threshold, target address, and whether the message was already executed
5. If the checks pass, the contract mints or releases the asset
```

**Typical projects**:

- **Wormhole**: [19 Guardian nodes](https://wormhole.com/docs/protocol/infrastructure/guardians/) observe the connected chains, and each message needs 13 of their signatures.
- **LayerZero V2**: Each chain has an Endpoint contract. Applications [choose their own decentralized verifier networks (DVNs) and thresholds](https://docs.layerzero.network/v2/concepts/modular-security/security-stack-dvns), and an Executor delivers messages on the destination chain. Security depends on the application’s configuration.
- **Stargate**: A [liquidity protocol](https://docs.layerzero.network/v2/concepts/applications/stargate-finance) built on LayerZero V2. It shares liquidity pools across chains to transfer assets such as USDC, USDT, and ETH.
- **Chainlink CCIP**: Oracle networks verify and execute cross-chain messages, and token issuers can set [rate limits](https://docs.chain.link/ccip/evm/concepts/cross-chain-token/rate-limits/overview) for each lane.

The official bridges between rollups and Ethereum are a separate category. A contract on Ethereum confirms withdrawals using fraud or validity proofs, without independent bridge validators.

#### 2.2 Relay Chains

Validators of the Polkadot Relay Chain check the blocks of each parachain. Parachains therefore share one security system and do not need to recruit their own validators.

![Relay Chain validators check the blocks of each parachain, so parachains share security and exchange XCM messages. Connecting to outside networks still requires a bridge.](_images/polkadot_relay_chain.svg)

XCM is a message format with instructions such as “transfer assets,” “pay fees,” and “execute a call.” [The messages travel in three ways](https://developers.polkadot.com/wiki/learn/learn-xcm-transport/):

- **VMP** carries messages between the Relay Chain and a parachain.
- **XCMP** carries messages directly between parachains, with only metadata such as message hashes stored on the Relay Chain. It is still under development.
- **HRMP** stands in until XCMP is complete. It has the same interface but stores full messages on the Relay Chain, which uses more resources.

XCM messages are asynchronous. The sending chain does not wait for execution on the destination chain, and there is no cross-chain rollback. Applications handle failures through notifications, trapped assets, or compensating actions. Shared security covers only parachains under the same Relay Chain; connecting to outside networks such as Ethereum still requires a bridge.

#### 2.3 State Channels and Sidechains

**State channels** let a fixed group of participants exchange signed states off-chain and use the chain only to open or close the channel or to settle a dispute. They increase transaction capacity on one chain and do not by themselves connect different chains.

```text
Step 1: Alice and Bob each deposit 100 ETH; the state is 100/100
Step 2: Alice pays Bob 10 ETH off-chain; both sign the new state, 90/110
Step 3: Bob pays Alice 5 ETH off-chain; both sign the new state, 95/105
Step 4: Either party submits the latest state; during the dispute period, the other can respond with a newer one
Step 5: The contract distributes the funds according to the final state
```

Bitcoin’s Lightning Network links payment channels with hashed timelocks, so two parties can pay each other without a direct channel. Funds must be locked in advance, and participants must monitor the chain or pay someone else to do so.

**Sidechains** have their own validators and connect to a main chain through a two-way bridge. The main chain does not guarantee their security. Polygon PoS blocks are confirmed by its [proof-of-stake validators](https://docs.polygon.technology/pos/overview), which periodically submit checkpoints to Ethereum. [Gnosis Chain](https://docs.gnosis.io/about/) is an EVM network with its own staking token.

#### 2.4 Hashed Timelock Contracts (HTLCs)

An HTLC locks assets on two chains with the same hash. If Alice wants to trade BTC for Bob’s ETH:

```text
Step 1: Alice generates a 32-byte random number r and computes h = SHA256(r)
Step 2: Alice locks BTC on Bitcoin: Bob can claim it with r; Alice can recover it after 24 hours
Step 3: After confirming this, Bob locks ETH on Ethereum: Alice can claim it with r; Bob can recover it after 12 hours
Step 4: Alice claims the ETH with r, which makes r public
Step 5: Bob uses r to claim the BTC
```

Alice knows r and claims first, so Bob’s side must have the shorter time limit, leaving him time to claim the BTC. If both act in time and both chains confirm transactions normally, neither party ends up with both assets. If Bob does not claim in time after r becomes public, Alice can still recover her BTC, and Bob takes the loss. Alice may also choose not to complete the swap, leaving Bob’s funds locked until the timeout. Real systems therefore often require a deposit or use shorter time limits.

The following contract shows the lock on the Ethereum side, for teaching only:

```solidity
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

contract AtomicSwap {
    bytes32 public immutable hashlock;
    uint256 public immutable timelock;
    address payable public immutable sender;
    address payable public immutable recipient;
    bool public settled;

    event Redeemed(bytes32 preimage);

    constructor(bytes32 _hashlock, uint256 _timelock, address payable _recipient) payable {
        require(msg.value > 0, "No value locked");
        require(_timelock > block.timestamp, "Timelock must be future");
        hashlock = _hashlock;
        timelock = _timelock;
        sender = payable(msg.sender);
        recipient = _recipient;
    }

    // The recipient claims with the preimage before expiry. bytes32 fixes the
    // preimage length; the Bitcoin script must also check for 32 bytes
    function redeem(bytes32 preimage) external {
        require(!settled, "Already settled");
        require(block.timestamp < timelock, "Swap expired");
        require(sha256(abi.encodePacked(preimage)) == hashlock, "Wrong preimage");
        settled = true;
        emit Redeemed(preimage);
        (bool ok, ) = recipient.call{value: address(this).balance}("");
        require(ok, "Transfer failed");
    }

    // After expiry, funds return to the party that locked them
    function refund() external {
        require(!settled, "Already settled");
        require(block.timestamp >= timelock, "Too early");
        settled = true;
        (bool ok, ) = sender.call{value: address(this).balance}("");
        require(ok, "Transfer failed");
    }
}
```

### 3. Comparison of Major Cross-Chain Projects

| Project | Type | Message verification | Typical use | Main risks |
|---------|------|----------------------|-------------|------------|
| **Polkadot XCM** | Relay chain | Shared security from Relay Chain validators | Messages and asset transfers between parachains | Limited to one Relay Chain; applications must handle asynchronous failures |
| **Cosmos IBC** | Light client protocol | Light client on the destination chain | Cosmos networks; [IBC v2](https://ibcprotocol.dev/) also reaches Ethereum | Expired or faulty light clients, compromised source chain consensus |
| **Wormhole** | Message bridge | Signatures from 13 of 19 Guardians | Different types of chains, such as Ethereum and Solana | Guardian keys and contract vulnerabilities |
| **LayerZero V2** | Messaging protocol | DVNs chosen by the application | Omnichain tokens and cross-chain applications | Poorly configured or related DVNs |
| **Chainlink CCIP** | Messaging and token protocol | Oracle networks | Token transfers and institutional applications | Reliance on oracle networks and token pool permissions |
| **Stargate** | Liquidity protocol | LayerZero V2 | Transfers of native stablecoins and ETH | Low pool balances; inherits the risks of the underlying messages |

### 4. Cross-Chain Security Incidents and Lessons

Bridge contracts hold large amounts of assets or have the right to mint them, so one failure in verification can lose everything. These incidents each failed at a different point:

| Incident | Amount | Direct cause |
|----------|--------|--------------|
| Poly Network (2021) | About $610 million, most later returned | A cross-chain call could reach the management contract, and the attacker [used it to replace the validators’ public key](https://kudelskisecurity.com/research/the-poly-network-hack-explained) |
| Wormhole (2022) | About $320 million | The Solana contract [did not check the address of the instructions sysvar account](https://kudelskisecurity.com/research/quick-analysis-of-the-wormhole-attack), so the attacker used a fake account to bypass signature checks |
| Ronin (2022) | About $620 million | The attacker could sign for five of nine validators |
| KelpDAO (2026) | About $292 million | Only one DVN was configured, and its data sources were tampered with |

#### 4.1 The Ronin Bridge

The attackers used a [fake job offer](https://www.theblock.co/news/regulation/2022-07-06-how-a-fake-job-offer-took-down-the-worlds-most-popular-crypto-game-156038) to get a Sky Mavis engineer to open a file containing spyware. They entered the company’s internal systems and took control of its four validators. In November 2021, Axie DAO had authorized Sky Mavis to sign on its behalf. The arrangement ended in December, but the authorization was not revoked. This gave the attackers a fifth signature, enough for the 5-of-9 threshold, and they took 173,600 ETH and 25.5 million USDC. The project did not monitor large outflows and discovered the theft days later.

The main failures were in key and permission management. There were nominally nine validators, but one company could obtain enough signatures. Ronin later added validators and [completed its migration to Chainlink CCIP](https://blog.roninchain.com/p/the-ronin-bridge-chainlink-ccip-migration) in April 2025.

#### 4.2 KelpDAO

On April 18, 2026, attackers took 116,500 rsETH from KelpDAO’s cross-chain bridge, which used LayerZero. According to [LayerZero’s incident report](https://layerzero.network/blog/layerzero-labs-kelpdao-incident-report), the attackers used social engineering to obtain a LayerZero Labs developer’s session keys, entered its RPC cloud environment, and tampered with two internal RPC nodes. They then launched a denial-of-service attack on an external RPC provider, so the DVN relied only on the compromised nodes and signed a message for which there was no source transaction. KelpDAO required confirmation only from this DVN, so no second verifier could catch the error.

LayerZero at first blamed KelpDAO’s single-DVN configuration. [KelpDAO blamed](https://cointelegraph.com/news/kelp-dao-to-migrate-rseth-to-chainlink-as-it-continues-to-blame-layerzero-infrastructure-failure) LayerZero’s infrastructure and announced a move to Chainlink CCIP. In May 2026, LayerZero [acknowledged](https://www.theblock.co/news/ecosystems/2026-05-09-layerzero-issues-public-apology-for-kelp-dao-exploit-response-admits-fault-in-single-verifier-setup-400629) that it should not have let its DVN act as the only verifier for high-value transactions, and it no longer signs for channels with a single verifier. Developers should check how many verifiers are actually in effect and where they get their data, rather than rely on a protocol’s name. The stolen rsETH was then used as collateral in a lending protocol, showing how the risk of a bridged asset spreads to other protocols.

#### 4.3 Design Points and Example

- **Verification**: Require more than two thirds of all validators, and make sure they use different operators, cloud services, and RPC sources.
- **Message binding**: Sign the source chain, destination chain, destination contract, and a unique sequence number, so a message cannot be replayed or used on another chain.
- **Finality**: Sign only after the source transaction is sufficiently final, in case a reorganization invalidates it.
- **Limits and pauses**: Set rate limits per asset, delay large transfers, and check that locked and minted amounts match.
- **Permissions**: Separate the rights to upgrade, change validators, and mint. Revoke unused authorizations at once.
- **Application design**: Do not make time-sensitive operations such as liquidations or oracle updates depend on timely cross-chain messages. Provide retry and refund procedures for failed messages.

The following contract shows the basic checks for message verification. It uses OpenZeppelin 5.x and omits validator rotation, limits, and pausing, so it is not ready for production:

```solidity
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import {ECDSA} from "@openzeppelin/contracts/utils/cryptography/ECDSA.sol";
import {EIP712} from "@openzeppelin/contracts/utils/cryptography/EIP712.sol";

interface IMessageHandler {
    function handleMessage(uint256 srcChainId, bytes32 srcSender, bytes calldata payload) external;
}

contract MessageReceiver is EIP712 {
    struct Message {
        uint256 srcChainId;
        bytes32 srcSender;
        uint256 nonce;
        bytes payload;
    }

    bytes32 private constant MESSAGE_TYPEHASH =
        keccak256("Message(uint256 srcChainId,bytes32 srcSender,uint256 nonce,bytes payload)");

    IMessageHandler public immutable handler;
    uint256 public immutable threshold;
    mapping(address => bool) public isValidator;
    mapping(bytes32 => bool) public processed;

    constructor(IMessageHandler _handler, address[] memory validators, uint256 _threshold)
        EIP712("MessageReceiver", "1")
    {
        require(_threshold * 3 > validators.length * 2, "Threshold too low");
        require(_threshold <= validators.length, "Threshold too high");
        for (uint256 i = 0; i < validators.length; i++) {
            require(validators[i] != address(0) && !isValidator[validators[i]], "Bad validator");
            isValidator[validators[i]] = true;
        }
        handler = _handler;
        threshold = _threshold;
    }

    // Signatures are sorted by signer address so duplicates are easy to reject
    function deliver(Message calldata m, bytes[] calldata signatures) external {
        // The EIP-712 domain includes this chain's chainId and this contract's address,
        // so signatures cannot be reused on another chain or contract
        bytes32 digest = _hashTypedDataV4(
            keccak256(
                abi.encode(MESSAGE_TYPEHASH, m.srcChainId, m.srcSender, m.nonce, keccak256(m.payload))
            )
        );
        require(!processed[digest], "Already processed");
        require(signatures.length >= threshold, "Not enough signatures");

        address last = address(0);
        for (uint256 i = 0; i < signatures.length; i++) {
            address signer = ECDSA.recover(digest, signatures[i]);
            require(signer > last && isValidator[signer], "Bad signer");
            last = signer;
        }

        processed[digest] = true; // Record first, then call the external contract
        handler.handleMessage(m.srcChainId, m.srcSender, m.payload);
    }
}
```

The handler contract must also check that the caller is `MessageReceiver` and that `srcChainId` and `srcSender` belong to a trusted source contract. The destination contract is fixed at deployment and not chosen by the message. This prevents an attacker from using the bridge’s identity to call arbitrary contracts, as happened with Poly Network.

### 5. Future Directions for Cross-Chain Technology

**Zero-knowledge light clients**: Verifying another chain’s many consensus signatures directly on Ethereum is expensive. A zero-knowledge proof can compress the verification into one small proof, and [IBC v2 uses this approach](https://cosmos.network/blog/ibc-eureka-technical-walkthrough) to connect to Ethereum. It reduces reliance on external signers, but the circuits, light clients, and contract upgrade permissions still need to be audited. The security of the underlying curve also has to be assessed; see [Zero-Knowledge Proofs](../05_crypto/zkp.md).

**Intents and solvers**: The user signs a statement of what they want on the destination chain. A solver pays first and later recovers the funds from the source chain. The user is paid sooner, and the solver bears the risk of waiting for finality. [ERC-7683](https://eips.ethereum.org/EIPS/eip-7683), still a draft, defines a common interface for such protocols.

**Cross-chain MEV**: Operators involved in ordering transactions on several chains can profit from price differences and message delays. Applications can set minimum outputs, price limits, and expiry times, and avoid exposing large orders.

### Summary

When choosing a cross-chain solution, first establish who proves events on the source chain, then who bears the loss when something fails. The main points to compare are:

- **Security**: the verification method, threshold, validator independence, and upgrade permissions;
- **Asset form**: native assets, wrapped assets, or assets from a liquidity pool;
- **Delay and cost**: source chain finality, proof costs, and execution fees on the destination chain;
- **Failure handling**: whether timeouts, retries, refunds, and limits are clearly defined.
