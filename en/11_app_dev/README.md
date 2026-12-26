# Developing Smart Contracts

**Code is law.**

Smart contracts extend the use of distributed ledgers to a wide range of business applications.

Developing a blockchain application involves translating business rules into smart contracts and building the client software that invokes them. Hyperledger Fabric provides a chaincode development framework for Go, Java, and Node.js.

This chapter covers the structure of Fabric chaincode, the recommended Contract API, and the lower-level shim API. Six self-contained examples illustrate how to design and implement contracts for common applications.

The examples are in `11_app_dev/examples/example01` through `11_app_dev/examples/example06` in the source repository. Each directory contains a `main` package that you can build and test independently. To test all six without starting Fabric, change to `11_app_dev` at the repository root and run `go test ./... -count=1` with the Go version specified in `go.mod`. For deployment on multiple peers, follow the [lifecycle exercise in Chapter 10](../10_fabric_op/chaincode_v2.md).

The tests use the in-memory ledger in `internal/testledger`. To test a transaction, wrap a single contract call in `stub.Transaction`. Reads see the previously committed state. The ledger applies the writes and deletions only if the call succeeds. Writes outside this wrapper take effect immediately and can set up test data.
