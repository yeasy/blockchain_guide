## The Mining Process

### Basic Principles

When users broadcast transactions, who decides which ones to include in the next block? In Bitcoin, miners compete to propose a block, and full nodes independently check that it follows the rules.

Bitcoin targets an average interval of ten minutes between blocks. The coinbase transaction in each block pays the miner the block subsidy plus the included transaction fees. The miner cannot spend those outputs until another 100 blocks have been added. A block with no other transactions can still earn the subsidy.

The subsidy started at 50 BTC and halves every 210,000 blocks, or roughly every four years. It fell to 25 BTC in 2012, 12.5 in 2016, 6.25 in 2020, and 3.125 in April 2024. The subsidy is rounded down to a whole number of satoshis and reaches zero at the 33rd halving, at block 6,930,000 (around 2140). Under these rules, issuance can total at most 20,999,999.9769 BTC, commonly described as the 21 million cap. After that, transaction fees will be miners' only revenue.

The schedule determines how quickly the supply grows. Changes in purchasing power also depend on demand, so the schedule alone does not make bitcoin deflationary.

### Hashing and Difficulty Adjustment

A miner selects transactions and builds a candidate block that references the previous block’s hash. The miner varies the nonce and other inputs until the header hash falls at or below the network target. The lower the target, the harder the puzzle.

Every 2,016 blocks, or roughly two weeks, the network adjusts the target based on how long the preceding period took:

```text
new target = old target × actual time for the preceding period ÷ two weeks
```

An actual time below 3.5 days counts as 3.5 days, and one above 8 weeks counts as 8 weeks. Each adjustment is therefore limited to a factor of four in either direction. Individual block intervals vary widely, from less than ten seconds to more than an hour.

Difficulty is the ratio of the maximum target to the current target. The network's total hash rate cannot be measured directly. It is estimated from the difficulty and the rate at which blocks arrive:

```text
network hash rate ≈ difficulty × 2^32 ÷ 600 seconds
```

For example, the difficulty set on December 12, 2026, was about 1.347×10^14, which corresponds to about 964 EH/s. One EH/s is 10^18 hashes per second. Daily estimates exceeded 1,300 EH/s in October 2025 and mostly ranged from 850 to 1,100 EH/s in 2026.

### Assessing Mining

In Bitcoin’s early years, individuals could mine with ordinary computers. As specialized mining hardware spread, the chances of finding a block with a personal computer or virtual machine became negligible.

Mining hardware moved from CPUs (2009) to GPUs (2010), FPGAs (2011), and application-specific integrated circuits (ASICs, 2013). A single ASIC miner can now perform hundreds of trillions of hashes per second, or hundreds of TH/s. Many miners combine their machines in mining pools such as Foundry USA, AntPool, and F2Pool. Over one month ending in December 2026, these three pools produced about 60% of all blocks. ASIC miners perform only SHA-256 operations, so their hash rate should not be compared directly with the general-purpose floating-point performance of supercomputers.

Can a large miner control the network? Research shows that a pool with more than one-third of the total hash rate can always earn more than its fair share through [selfish mining](https://arxiv.org/abs/1311.0243). A smaller pool may also succeed if it is well connected. A miner with a sustained majority can generally outpace all other miners, influence which valid transactions enter the chain, and even reverse confirmed transactions. It still cannot force full nodes to accept invalid blocks. Beyond keeping computing power from becoming concentrated in a single organization, PoW itself offers few effective defenses.

Mining is also criticized for its energy use, since most of the computation never produces a block. PoS, DPoS, and similar mechanisms replace computing power with stake and use far less energy. The section on consensus mechanisms discusses them. Other proposals include proof of activity, proof of burn, proof of capacity, proof of elapsed time, and proof of stake velocity.
