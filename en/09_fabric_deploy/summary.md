## Summary

**To deploy Fabric, choose a release series, prepare the identity materials and the application channel’s genesis block, then join the orderers and peers to the channel.**

* Version selection: For new production deployments, prefer the latest 2.5.x patch release. Evaluate 3.x if you need features such as BFT ordering. Chaguar (formerly Fabric-X) is a separate project, and classic Fabric networks cannot be upgraded to it in place.
* Installation: The official script downloads the binaries, images, and samples for the versions you specify. Pin the patch release in production.
* Container deployment: The [container exercise](start_docker.md) starts three Raft orderers and four peers and joins them to the same application channel.
* Manual deployment: [Starting a Local Fabric Network](start_local.md) explains how to generate the identity materials and genesis block, join the orderers with `osnadmin`, and then join the peers.

The following chapters build on this network to cover chaincode deployment and network administration.

---
> To report an error or suggest an improvement, [open an issue](https://github.com/yeasy/blockchain_guide/issues) or [submit a pull request](https://github.com/yeasy/blockchain_guide/pulls).
