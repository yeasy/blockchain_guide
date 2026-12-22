## Smart Contract Example: Voting

This section introduces a voting contract written in Solidity. The code is adapted from an example in the [official Solidity documentation](https://docs.soliditylang.org/en/latest/solidity-by-example.html#voting).

The chairperson creates a ballot and grants voting rights. Voters can vote directly or delegate their votes to other voters. Anyone can look up the results.

### Smart Contract Code

The following contract implements the ballot. Its syntax resembles JavaScript.

```solidity
// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.0;

contract Ballot {
    struct Voter {
        uint weight;
        bool voted;
        address delegate;
        uint vote;
    }

    struct Proposal {
        bytes32 name;
        uint voteCount;
    }

    address public chairperson;
    mapping(address => Voter) public voters;
    Proposal[] public proposals;

    // Create a new ballot to choose one of `proposalNames`
    constructor(bytes32[] memory proposalNames) {
        chairperson = msg.sender;
        voters[chairperson].weight = 1;

        for (uint i = 0; i < proposalNames.length; i++) {
            proposals.push(Proposal({
                name: proposalNames[i],
                voteCount: 0
            }));
        }
    }

    // Give `voter` the right to vote on this ballot.
    // May only be called by `chairperson`.
    function giveRightToVote(address voter) public {
        require((msg.sender == chairperson) && !voters[voter].voted);
        require(voters[voter].weight == 0);
        voters[voter].weight = 1;
    }

    // Delegate your vote to the voter `to`.
    function delegate(address to) public {
        Voter storage sender = voters[msg.sender];
        require(sender.weight != 0, "You have no right to vote");
        require(!sender.voted);
        require(to != msg.sender);

        while (voters[to].delegate != address(0)) {
            to = voters[to].delegate;

            // We found a loop in the delegation, not allowed.
            require(to != msg.sender);
        }

        // Voters cannot delegate to accounts that cannot vote.
        Voter storage delegate_ = voters[to];
        require(delegate_.weight >= 1);

        sender.voted = true;
        sender.delegate = to;
        if (delegate_.voted) {
            proposals[delegate_.vote].voteCount += sender.weight;
        } else {
            delegate_.weight += sender.weight;
        }
    }

    // Give your vote (including votes delegated to you)
    // to proposal `proposals[proposal].name`.
    function vote(uint proposal) public {
        Voter storage sender = voters[msg.sender];
        require(sender.weight != 0, "Has no right to vote");
        require(!sender.voted, "Already voted.");
        sender.voted = true;
        sender.vote = proposal;

        proposals[proposal].voteCount += sender.weight;
    }

    // @dev Computes the winning proposal taking all
    // previous votes into account.
    function winningProposal() public view
            returns (uint winningProposal_)
    {
        uint winningVoteCount = 0;
        for (uint p = 0; p < proposals.length; p++) {
            if (proposals[p].voteCount > winningVoteCount) {
                winningVoteCount = proposals[p].voteCount;
                winningProposal_ = p;
            }
        }
    }

    // Calls winningProposal() function to get the index
    // of the winner contained in the proposals array and then
    // returns the name of the winner
    function winnerName() public view
            returns (bytes32 winnerName_)
    {
        winnerName_ = proposals[winningProposal()].name;
    }
}
```

### Code Walkthrough

#### Specifying the Compiler Version

The `pragma` keyword specifies which compiler versions are compatible with the contract.

```solidity
pragma solidity ^0.8.0;
```

The compatible version range for `^0.8.0` is `0.8.0 <= version < 0.9.0`. The syntax follows npm’s version ranges. Production code usually pins one specific version, such as `pragma solidity 0.8.28;`.

#### Struct Types

A Solidity contract resembles a class in an object-oriented programming language. A contract can contain state variables, functions, events, struct types, enum types, and other elements. It can also inherit from another contract.

The `Ballot` contract in this example declares two struct types, `Voter` and `Proposal`.

* `struct Voter` represents a voter. Its fields are `uint weight` (the voter’s voting weight), `bool voted` (whether the voter has voted), `address delegate` (the delegate’s account address if the voter has delegated the vote), and `uint vote` (the index of the proposal the voter chose).
* `struct Proposal` represents a proposal. Its fields are `bytes32 name` (the proposal’s name) and `uint voteCount` (the number of votes it has received).

The `address` type holds a 20-byte Ethereum address. Use `<address>.balance` to read its balance in wei. Only `address payable` has the `transfer` and `send` members for transferring ether. A plain `address` has neither. The official documentation marks both as deprecated and slated for removal. It recommends using `call{value: ...}("")` instead, as shown in [Smart Contract Best Practices](../05_crypto/smart_contract_best_practices.md).

#### State Variables

A contract’s state variables persist on the blockchain. Calls to contract functions can read and modify them.

This example defines three state variables, `chairperson`, `voters`, and `proposals`.

* `address public chairperson` stores the address of the person who created the ballot. Its type is `address`.
* `mapping(address => Voter) public voters` stores all voters as a mapping from `address` to `Voter`.
* `Proposal[] public proposals` stores all proposals in a dynamically sized array of `Proposal` structs.

All three state variables use the `public` keyword, which makes them accessible externally through message calls. The compiler automatically generates a getter function with the same name as each `public` variable so external callers can read it directly.

State variables can also be `internal` or `private`. Only the contract and its derived contracts can access an `internal` state variable. Only the declaring contract can access a `private` state variable. State variables default to `internal`.

These keywords restrict access only by other contracts. All data on the blockchain is public, and anyone can read a `private` variable from a node. Never use one to store secrets.

#### Functions

Contract functions implement business logic. Since Solidity 0.5.0, functions **must explicitly declare their visibility**. Omitting it causes a compilation error. The specifiers are `public` (callable both internally and externally), `external` (called from outside the contract), `internal` (this contract and its derived contracts only), and `private` (this contract only).

This example implements one constructor and five `public` functions. The latter form the contract’s public interface.

##### Creating a Ballot

The `constructor(bytes32[] memory proposalNames)` function creates a ballot.

The `bytes32[] proposalNames` parameter supplies the names of all proposals. The constructor adds them one at a time to the `proposals` state variable. It also uses `msg.sender` to get the address of the sender of the current message, records that address as the `chairperson`, and sets the chairperson’s voting weight to 1.

##### Granting Voting Rights

The `function giveRightToVote(address voter)` function grants a voter the right to vote.

It grants voting rights to `address voter` by setting the voting weight of `voter` to 1 in the `voters` state variable.

Only the `chairperson` can call this function. The contract enforces this restriction with `require((msg.sender == chairperson) && !voters[voter].voted)`. If the expression passed to `require` evaluates to `false`, the call aborts and reverts all changes to state and ether balances, restoring their values before the call. Gas already consumed is not refunded.

##### Delegating a Vote

The `function delegate(address to)` function delegates a vote to another voter.

The function uses `voters[msg.sender]` to look up the voter delegating the vote, who is the caller. It uses `require` to ensure that the caller has the right to vote, has not already voted, and is not delegating to themselves. The delegate may have delegated their vote in turn, so the function follows the chain of delegation in a `while` loop to find the final delegate. It then checks that this delegate has the right to vote. Without this check, a vote could be delegated to an address with no voting rights, giving that address the power to vote. If the delegate has already voted, the function adds the caller’s voting weight to the vote count for the proposal the delegate chose. Otherwise, it adds the caller’s voting weight to the delegate’s weight.

Take particular care with `while` loops. If the delegation chain grows too long, the gas required can exceed the block limit, and the call can no longer succeed.

##### Casting a Vote

The `function vote(uint proposal)` function casts a vote.

It uses `voters[msg.sender]` to look up the voter, who is the caller. It checks that the voter has the right to vote and has not already voted, then records the vote and updates the relevant state variables.

##### Finding the Winning Proposal

The `function winningProposal() public view returns (uint winningProposal_)` function returns the index of the winning proposal. The trailing underscore distinguishes the return variable from the function. Giving both the same name would trigger a shadowing warning. The official example follows the same convention.

Here, `returns (uint winningProposal_)` specifies the return type, and `view` indicates that the function does not change the values of the contract’s state variables.

The function iterates over all proposals and returns the one with the most votes. In a tie, it returns the proposal that appears first.

##### Looking Up the Winner’s Name

The `function winnerName() public view returns (bytes32 winnerName_)` function returns the name of the winning proposal.

It calls `winningProposal()` internally to identify the winning proposal. An external call would be written `this.winningProposal()` and would cost additional gas.
