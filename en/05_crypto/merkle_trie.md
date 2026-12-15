## Merkle Tree Structure

A [Merkle tree](https://en.wikipedia.org/wiki/Merkle_tree), also called a hash tree, is typically a binary tree with a root node, a set of intermediate nodes, and a set of leaf nodes. Ralph Merkle first proposed the structure in 1980. It has seen widespread use in file systems and peer-to-peer (P2P) systems.

Its main characteristics are as follows:

* The leaf nodes at the bottom contain the stored data or its hash.
* Each nonleaf node, including the root and intermediate nodes, contains the hash of the combined contents of its two children.

Merkle trees can also be generalized to trees with more than two children per node. Each nonleaf node then contains the hash of the combined contents of all its children.

Storing hashes at every level gives Merkle trees several distinctive properties. For example, any change to the underlying data propagates to the parent node and continues up the path, level by level, to the root. The root value thus serves as a digital digest of all the underlying data.

The following are common applications of Merkle trees.

### Proving That an Element Is Present in or Absent from a Set

You can prove that an element belongs to a set without revealing the entire set. Build a Merkle tree for the set and provide the hashes of the sibling nodes at each level along the element's path.

For a set whose elements can be ordered, you can also build a sparse Merkle tree by placing null values at the positions of absent elements. This structure can prove that a specified element is absent from the set.

### Comparing Large Data Sets Quickly

Sort each data set and build a Merkle tree for it. If the roots of two Merkle trees match, the two data sets are identical with extremely high probability. If the roots differ, the data sets must differ.

Hashing can be very fast, so preprocessing takes little time. Merkle trees can substantially speed up comparisons.

### Locating Changes Quickly

The figure below shows a Merkle tree built from data blocks D0 through D3. A change to D1 affects N1, N4, and Root.

![Merkle tree example](_images/Merkle_tree.png)

Once you detect a change in the value of a node such as Root, you can follow the path Root --> N4 --> N1 to locate the modified data block D1 in at most O(lgN) time.

### Membership Proofs (Not Zero-Knowledge Proofs)

In the same example, suppose a prover wants to show someone that the Merkle root commits to data block D0. The prover can disclose D0, the hashes of the sibling nodes along its path (N1 and N5), and Root. The verifier recomputes Root along the path. If the result matches, the verifier can confirm that D0 belongs to the data set represented by that Merkle root.

A Merkle inclusion proof avoids revealing the entire set, but it discloses the leaf in question, the path length, and the sibling hashes. Many implementations also reveal the leaf's position. The proof establishes that a given leaf belongs to the set committed to by a given root. It is not a zero-knowledge proof. A zero-knowledge proof requires that the verifier learn nothing beyond whether the statement is true. Merkle membership proofs generally do not satisfy this property.
