## A Logistics and Supply Chain Example

[examples/example06/main.go](https://github.com/yeasy/blockchain_guide/blob/master/11_app_dev/examples/example06/main.go) demonstrates a basic shipping workflow involving logistics companies, service locations, senders, recipients, and shipping orders.

### Data Structures

* `User` stores a user’s name, location, address, contact information, balance, and simulated keys.
* `Express` stores a logistics company’s name, address, contact information, balance, and list of service locations.
* `ExpressPoint` stores a service location’s name, address, contact information, and parent logistics company.
* `ExpressOrder` stores the shipping order, sender and recipient, shipping fee, service locations along the route, and delivery confirmation status.

### Main Transaction Functions

* `CreateUser` creates a sender or recipient.
* `CreateExpress` registers the sole logistics company. A second call fails, preserving the company’s balance and service locations.
* `CreateExpressPoint` creates a service location.
* `AddExpressPoint` adds a service location to a logistics company.
* `CreateExpressOrder` creates a shipping order.
* `UpdateExpressOrder` appends a service location to the order’s route.
* `FinishExpressOrder` lets the recipient confirm delivery and complete payment.
* `GetExpressOrderByID`, `GetExpress`, `GetUserByAddress`, and `GetExpressPointByAddress` read state.

If the sender prepays, the payment must cover at least the shipping fee. The logistics company receives the full prepayment upon delivery confirmation. If the recipient pays on delivery, the sender’s prepayment must be zero. If the credit would put the company’s balance above `math.MaxInt64`, confirmation fails. Any prepayment stays with the order, and the recipient is not charged.

A service location can appear only once in a company’s list or an order’s route. Once the recipient confirms delivery, the contract rejects further confirmations and route changes. As in the previous two examples, the simulated private keys are stored on the ledger for demonstration only. In production, the client keeps the private key, and the contract integrates with established identity verification, payment, and risk management systems.
