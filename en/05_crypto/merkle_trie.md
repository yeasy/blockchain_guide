## Merkle Trees

A [Merkle tree](https://en.wikipedia.org/wiki/Merkle_tree), also called a hash tree, was proposed by Ralph Merkle in 1979 and is widely used in file systems, peer-to-peer (P2P) systems, and blockchains. It is typically a binary tree with a root node, a set of intermediate nodes, and a set of leaf nodes. The figure shows a Merkle tree built from data blocks D0 through D3 and marks the nodes used to prove that D0 is present.

![A Merkle tree built from D0 through D3. To prove that D0 is present, the prover discloses D0, N1, and N5, and the verifier computes N0, N4, and Root.](_images/Merkle_tree.svg)

Its main characteristics are as follows:

* The leaf nodes at the bottom contain the stored data or its hash.
* Each nonleaf node, including the root and intermediate nodes, contains the hash of the combined contents of its two children.

Merkle trees can also be generalized to trees with more than two children per node. Each nonleaf node then contains the hash of the combined contents of all its children.

Because every level stores hashes, any change to the underlying data propagates up the path, level by level, to the root. The root value thus serves as a digital digest of all the underlying data.

The following are common applications of Merkle trees.

### Proving That an Element Is Present or Absent

In the figure, suppose a prover wants to show that D0 belongs to the set represented by Root. The prover discloses only D0 and the hashes of the sibling nodes along its path, N1 and N5. The verifier recomputes the hashes level by level. If the result matches a Root the verifier already trusts, D0 is in the set. The proof grows only with the height of the tree, however large the set, and the full set stays undisclosed. Bitcoin light clients use this method to confirm from block headers that a block includes a transaction.

This kind of membership proof is not a zero-knowledge proof. It discloses the leaf in question, the path length, and the sibling hashes, and many implementations also reveal the leaf's position. A zero-knowledge proof requires that the verifier learn nothing beyond the fact that the statement is true.

To prove that an element is absent, use a sparse Merkle tree. Each possible key, such as the hash of an element, has a fixed leaf position, and the positions of absent elements hold null values. Proving that a position is null proves that the element is not in the set.

### Comparing Large Data Sets Quickly

Sort each data set and build a Merkle tree for it. If the roots match, the two data sets are identical with extremely high probability. If the roots differ, the data sets must differ. Once the trees exist, comparing the data sets means comparing just two roots.

### Locating Changes Quickly

A change to D1 also changes N1, N4, and Root. After noticing that Root differs from its earlier value, you can compare the tree with the original level by level along the path Root --> N4 --> N1 and locate the modified data block D1 in O(lgN) time.
