## Issuing and Managing Digital Currency

[examples/example03/main.go](https://github.com/yeasy/blockchain_guide/blob/master/11_app_dev/examples/example03/main.go) demonstrates a simplified digital currency system. A central bank issues currency, commercial banks receive allocations, and companies receive and transfer funds.

### Data Structures

* `CenterBank` stores the central bank’s name, total currency issued, and available balance.
* `Bank` stores a commercial bank’s ID, name, total amount received, and available balance.
* `Company` stores a company’s ID, name, and balance.
* `Transaction` stores the sender, recipient, amount, and transaction time.

### Main Transaction Functions

* `InitLedger` initializes the central bank and the initial amount of currency issued. It can run only once.
* `CreateBank` registers a commercial bank.
* `CreateCompany` registers a company.
* `IssueCoin` lets the central bank issue additional currency.
* `IssueCoinToBank` transfers funds from the central bank to a commercial bank.
* `IssueCoinToCompany` transfers funds from a commercial bank to a company.
* `Transfer` transfers funds between companies.
* `GetCenterBank`, `GetBankByID`, `GetCompanyByID`, `GetTransactionByID`, `GetBanks`, `GetCompanies`, and `GetTransactions` read state.

The contract uses Fabric transaction timestamps so that differences in peers’ local clocks do not affect the result. All amounts use `int64`. Before issuing more currency, the central bank checks the total supply as well as its available balance. Once the total reaches `math.MaxInt64`, allocating one unit to a bank reduces the central bank’s balance but leaves the total unchanged. Issuing another unit must still fail.

Each allocation or transfer checks that the sender has enough funds and the recipient has room for the credit. A company cannot transfer funds to itself. After each successful operation, the available balances of the central bank, commercial banks, and companies add up to the total supply.

Two issues must be resolved before production use:

* The example does not check the caller’s identity. A production contract should let only the central bank initialize the ledger, issue currency, and allocate it to commercial banks. Commercial banks and companies should be able to spend only their own balances.
* Sequential IDs are stored under a single state key. When concurrent transactions read and write that key, only one passes MVCC validation. For higher volumes, use the transaction ID as the key instead.
