## Bloom Filters

Burton Howard Bloom introduced the Bloom filter in his 1970 paper “Space/Time Trade-offs in Hash Coding with Allowable Errors.” A Bloom filter answers a set membership query in constant time for a fixed number of hashes. It can rule out membership with certainty or report a possible match.

Bloom filters are widely used in networking and security. For example, Bigtable and HBase use them to avoid needless disk reads, and Ethereum uses one in each block header to indicate which event logs the block might contain.

### Fast Hash-Based Lookups

A hash table uses a hash function to map a key to an array index. Suppose the string “hello world” maps to slot 100. To look it up, the table computes the same index and checks the key stored there.

Different keys can map to the same index. A hash table resolves these collisions by storing and comparing keys, which takes space. What if an application only needs to rule out items that are absent?

### More Efficient Lookups with Bloom Filters

![Bloom filter](_images/bloom_filter.svg)

*In the diagram, three hash functions map one item to three positions in a bit array. Inserting the item sets those bits to 1.*

The array starts with all bits set to 0. To test membership, the filter computes the same hashes and checks the corresponding bits.

* If any bit is 0, the item is absent. Insertion never clears a bit, so a standard Bloom filter has no false negatives.
* If every bit is 1, the item may be present. Other items could have set all those bits, producing a false positive.

The filter stores only bits, so it can represent a large set in little space. With one million items, a 2 MiB bit array, and seven independent, uniformly distributed hash functions, the false-positive rate is about 0.05%. Using just one hash function with the same bit array raises it to about 6%.
