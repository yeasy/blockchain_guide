## 智能合约案例：投票

本节介绍一个用 Solidity 编写的投票合约，代码改编自 [Solidity 官方文档](https://docs.soliditylang.org/en/latest/solidity-by-example.html#voting)中的示例。

投票发起人创建投票，并把投票权赋予投票人；投票人可以自己投票，也可以把票委托给其他投票人；任何人都可以查询投票结果。

### 智能合约代码

合约代码如下，语法与 JavaScript 类似。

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

### 代码解析

#### 指定版本

`pragma` 关键字指定与该合约兼容的编译器版本。

```solidity
pragma solidity ^0.8.0;
```

`^0.8.0` 表示兼容的版本范围是 `0.8.0 <= version < 0.9.0`，语法与 npm 的版本描述一致。生产代码通常固定到一个具体版本，如 `pragma solidity 0.8.28;`。

#### 结构体类型

Solidity 中的合约（contract）类似面向对象编程语言中的类。每个合约可以包含状态变量、函数、事件、结构体类型和枚举类型等。一个合约也可以继承另一个合约。

本例的 `Ballot` 合约声明了 2 个结构体类型：`Voter` 和 `Proposal`。

* `struct Voter`：投票人，其属性包括 `uint weight`（该投票人的权重）、`bool voted`（是否已投票）、`address delegate`（如果该投票人将投票委托给他人，则记录受委托人的账户地址）和 `uint vote`（投票做出的选择，即相应提案的索引号）。
* `struct Proposal`：提案，其属性包括 `bytes32 name`（名称）和 `uint voteCount`（已获得的票数）。

`address` 类型保存 20 字节的以太坊账户地址，可通过 `<address>.balance` 查询以 wei 计的余额。只有 `address payable` 才有转账成员 `transfer` 和 `send`。官方文档已将这两个成员标记为废弃并计划移除，推荐改用 `call{value: ...}("")`，写法见[智能合约最佳实践](../05_crypto/smart_contract_best_practices.md)。

#### 状态变量

合约的状态变量长期保存在区块链中，可通过调用合约函数读取和改写。

本例中定义了 3 个状态变量：`chairperson`、`voters`、`proposals`。

* `address public chairperson`：投票发起人，类型为 `address`。
* `mapping(address => Voter) public voters`：所有投票人，类型为 `address` 到 `Voter` 的映射。
* `Proposal[] public proposals`：所有提案，类型为动态大小的 `Proposal` 数组。

3 个状态变量都使用了 `public` 关键字，编译器会自动为它们创建同名的 getter 函数，供外部直接读取。

状态变量还可设置为 `internal` 或 `private`。`internal` 的状态变量只能被该合约和继承该合约的子合约访问，`private` 的状态变量只能被该合约访问。状态变量默认为 `internal`。

这些关键字只限制其他合约的访问。链上数据对所有人公开，`private` 变量的内容同样可以从节点读出，不能用来保存机密。

#### 函数

合约中的函数用于处理业务逻辑。自 Solidity 0.5.0 起，函数**必须显式声明可见性**，省略会编译报错。可选值为 `public`（内外均可调用）、`external`（供外部调用）、`internal`（仅限本合约及子合约）和 `private`（仅限本合约）。

本例实现了 1 个构造函数和 5 个 `public` 函数，后者构成合约的对外接口。

##### 创建投票

函数 `constructor(bytes32[] memory proposalNames)` 用于创建一个新的投票。

所有提案的名称通过参数 `bytes32[] proposalNames` 传入，逐个记录到状态变量 `proposals` 中。同时用 `msg.sender` 获取当前调用消息的发送者的地址，记录为投票发起人 `chairperson`，该发起人投票权重设为 1。

##### 赋予投票权

函数 `function giveRightToVote(address voter)` 实现给投票人赋予投票权。

该函数给 `address voter` 赋予投票权，即将 `voter` 的投票权重设为 1，存入 `voters` 状态变量。

这个函数只有投票发起人 `chairperson` 可以调用。限制由 `require((msg.sender == chairperson) && !voters[voter].voted)` 实现：如果表达式结果为 `false`，调用会中止，状态和以太币余额恢复到调用前，已消耗的 Gas 不会返还。

##### 委托投票权

函数 `function delegate(address to)` 把投票委托给其他投票人。

其中，用 `voters[msg.sender]` 获取委托人，即此次调用的发起人。用 `require` 确保发起人有投票权、没有投过票，且不是委托给自己。被委托人也可能已将投票委托出去，因此用 `while` 循环查找最终的投票代表，并检查该代表是否有投票权。缺少这项检查时，票可能委托给无权投票的地址，使其获得投票权。检查通过后，如果投票代表已投票，则将委托人的权重加到所投的提案上；如果投票代表还未投票，则将委托人的权重加到代表的权重上。

使用 `while` 循环时应格外谨慎：委托链过长会使 Gas 消耗超过区块上限，调用便无法成功。

##### 进行投票

函数 `function vote(uint proposal)` 实现投票过程。

其中，用 `voters[msg.sender]` 获取投票人，即此次调用的发起人。接下来检查其是否有投票权、是否已投过票，通过后更新相关状态变量。

##### 查询获胜提案

函数 `function winningProposal() public view returns (uint winningProposal_)` 将返回获胜提案的索引号。返回值名加下划线是为了避免与函数同名（同名会触发 shadowing 警告），这也是官方示例的写法。

这里，`returns (uint winningProposal_)` 指定了函数的返回值类型，`view` 表示该函数不会改变合约状态变量的值。

函数遍历所有提案，返回得票最多的一个；票数相同时返回排在最前的提案。

##### 查询获胜者名称

函数 `function winnerName() public view returns (bytes32 winnerName_)` 实现返回获胜者的名称。

它通过内部调用 `winningProposal()` 得到获胜提案。外部调用则写作 `this.winningProposal()`，会产生额外的 Gas 开销。
