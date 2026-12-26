## Sharing Energy in a Community

[examples/example05/main.go](https://github.com/yeasy/blockchain_guide/blob/master/11_app_dev/examples/example05/main.go) demonstrates household accounts and electricity trading in a community microgrid.

### Data Structures

* `Home` stores a household’s address, electricity available for sale, account balance, trading status, and simulated keys.
* `EnergyTransaction` stores the buyer, seller, quantity of electricity traded, payment amount, and transaction time.

### Main Transaction Functions

* `CreateUser` creates a household account.
* `BuyByAddress` lets a buyer purchase a specified quantity of electricity from a seller.
* `ChangeStatus` lets the account owner enable or disable trading.
* `GetHomeByAddress`, `GetHomes`, `GetTransactionByID`, and `GetTransactions` read state.

The contract checks the buyer’s signature and balance, the seller’s trading status, and the available electricity. It rejects a trade if the addresses match or if the seller’s balance or the buyer’s energy would exceed `math.MaxInt64`. A household can switch only between disabled (`0`) and enabled (`1`) status. Fabric supplies the transaction timestamp.

> As in the [academic credential example](chaincode_example04.md), this example uses derived strings to simulate signatures and stores the simulated private keys on the ledger. It illustrates only the business workflow. In a real system, the client keeps the private key, and the contract checks the caller’s certificate identity.
