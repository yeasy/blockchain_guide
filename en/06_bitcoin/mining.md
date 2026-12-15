## The Mining Process

### Basic Principles

When users broadcast transactions, who decides which ones to include in the next block? In Bitcoin, miners compete to propose a block, and full nodes independently check that it follows the rules.

Bitcoin targets an average interval of ten minutes between blocks. Since SegWit, a block can contain up to 4,000,000 weight units of data. Nodes follow the valid chain with the most cumulative work.

The first transaction in each block, the coinbase transaction, lets the miner claim the block subsidy plus the included transaction fees. The miner must wait for those outputs to mature before spending them. A block with no other transactions can still earn the subsidy.

*The subsidy halves every 210,000 blocks, or roughly every four years. It fell from 50 BTC in 2009 to 25 in 2012, 12.5 in 2016, 6.25 in 2020, and 3.125 in April 2024.*

New issuance eventually stops as the supply approaches 21 million bitcoins. The schedule determines how quickly the supply grows. Changes in purchasing power also depend on demand.

### The Mining Process

A miner selects transactions and builds a candidate block that references the previous block’s hash. The miner varies the nonce and other inputs until the header hash falls at or below the network target. The lower the target, the harder the puzzle.

Every 2,016 blocks, or roughly two weeks, the network adjusts the target based on how long the preceding period took. Each adjustment is limited to a factor of four in either direction. Individual block intervals vary widely, from less than ten seconds to more than an hour.

Mining a block often requires a considerable investment of time and computing power. Hash rate measures computing power in hashes per second, written as h/s. As of September 2026, the Bitcoin network's peak hash rate over the preceding year exceeded 1,300 EH/s, or about 1.3×10^21 hashes per second, in October 2025. Typical daily rates were on the order of 900–1,000 EH/s.

In a 2016 client report, HSBC analysts Anton Tonev and Davy Jose described the Bitcoin blockchain, through mining, as offering a locally optimal solution, the best to date, to the problem of verifying trust in a decentralized system. In their view, blockchain fundamentally addressed a problem that had traditionally required a third party. The protocol met centralized institutions' need to track transactions while also enabling strangers to trust one another. Blockchain technology and its security procedures made that trust possible without a trusted third party.

### Assessing Mining

In Bitcoin’s early years, individuals could mine with ordinary computers. As specialized mining hardware spread, the chances of finding a block with a personal computer or virtual machine became negligible.

Mining hardware evolved from ordinary CPUs (2009) to GPUs (2010), FPGAs (late 2011), and ASIC miners (early 2013). A single ASIC miner can now perform hundreds of trillions of hashes per second, or hundreds of TH/s. Today, large numbers of miners combine their resources in mining pools. Well-known pools include Foundry USA, AntPool, and F2Pool. In just a few years, Bitcoin mining hardware went through an evolution that had taken the integrated circuit industry decades, introducing several innovations along the way. High returns spurred rapid technological advances. A few mining pools coordinate much of the network’s computing power, and the network's total hash rate exceeds 9×10^20 hashes per second (900+ EH/s as of September 2026). A direct comparison with supercomputers can be misleading because the SHA-256 operations ASIC miners perform are not equivalent to the general-purpose floating-point operations supercomputers perform.

Can a large miner dictate which transactions the network accepts? A miner with a substantial share of the hash rate can disrupt block production. With a sustained majority, it can generally outpace other miners and influence which valid transactions enter the chain. It still cannot force full nodes to accept invalid blocks.

Can the network defend against this? Beyond keeping computing power from becoming concentrated in a single organization, few effective options exist. This limitation is inherent in the current PoW mechanism.

Some argue that most of the computing power used to reach consensus on new blocks goes to waste, particularly the work that fails to produce a block. Proposed alternatives include proof of stake (PoS) and DPoS, which use measures of stake, such as the age of coins held, to determine voting power. These protocols can save substantial amounts of energy compared with PoW. PoS may encourage currency hoarding. Other mechanisms use different metrics, including proof of activity (PoA), proof of burn (PoB), proof of capacity (PoC), proof of elapsed time, and proof of stake velocity (PoSV).

No single mechanism can solve every problem. One possible improvement is to introduce randomly selected delegates. An algorithm would ensure that only a subset of nodes could submit consensus proposals during a given period, while all online nodes that contribute to the network would receive a share of the rewards.
