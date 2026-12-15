## Issuing and Managing Digital Currency

[examples/example03/main.go](https://github.com/yeasy/blockchain_guide/blob/master/11_app_dev/examples/example03/main.go) demonstrates a simplified digital currency system. A central bank issues currency, commercial banks receive allocations, and companies receive and transfer funds.

### Data Structures

* `CenterBank` stores the central bank's name, total currency issued, and available balance.
* `Bank` stores a commercial bank's ID, name, total amount received, and available balance.
* `Company` stores a company's ID, name, and balance.
* `Transaction` stores the sender, recipient, amount, and transaction time.

### Main Transaction Functions

* `InitLedger` initializes the central bank and the initial amount of currency issued.
* `CreateBank` registers a commercial bank.
* `CreateCompany` registers a company.
* `IssueCoin` lets the central bank issue additional currency.
* `IssueCoinToBank` transfers funds from the central bank to a commercial bank.
* `IssueCoinToCompany` transfers funds from a commercial bank to a company.
* `Transfer` transfers funds between companies.
* `GetCenterBank`, `GetBankByID`, `GetCompanyByID`, `GetTransactionByID`, `GetBanks`, `GetCompanies`, and `GetTransactions` read state.

The contract stores sequential IDs in ledger state and uses Fabric transaction timestamps to avoid dependence on a peer’s local clock. It checks balances and rejects self-transfers between company accounts. The sum of all available balances at the central bank, commercial banks, and companies remains equal to the total currency issued.
