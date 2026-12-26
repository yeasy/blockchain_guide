## Example 2. Trading Assets

[examples/example02/main.go](https://github.com/yeasy/blockchain_guide/blob/master/11_app_dev/examples/example02/main.go) uses the Go Contract API to transfer whole units between two accounts. The `exp02` contract in the [Fabric 3.1.4 network exercise](../10_fabric_op/chaincode_v2.md) uses the low-level shim and has different transaction functions and arguments. For local tests, use the code in this book’s repository.

### Main Transaction Functions

* `InitAccounts` checks that both names are nonempty and distinct and both balances are nonnegative before writing either account. Calling it again overwrites the balances.
* `Transfer` transfers funds from one account to another.
* `ReadAccount` reads an account balance.
* `Delete` deletes an account.

The example uses the Go Contract API:

```go
import "github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
```

Balances are nonnegative `int64` values. `Transfer` requires two distinct accounts, a positive amount, and sufficient funds. Before adding the amount, the contract checks `toBalance > math.MaxInt64 - value`. For example, an account with a balance of `9223372036854775806` can receive one more unit. A second transfer of one unit fails and leaves both balances unchanged.

Through Gateway, submit `Transfer` to move funds and evaluate `ReadAccount` to check a balance.

The example does not check the caller’s identity, so any client that can submit transactions can move another user’s funds. A production contract should use `ctx.GetClientIdentity()` to confirm that the caller is authorized to operate the sender’s account.
