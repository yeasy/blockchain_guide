## Example 1. Notarizing Records

[examples/example01/main.go](https://github.com/yeasy/blockchain_guide/blob/master/11_app_dev/examples/example01/main.go) uses the Go Contract API to implement a minimal key-value ledger:

* `InitLedger` initializes the value of `hello_world`.
* `Write` creates or updates the value for a specified key.
* `Read` retrieves the value for a specified key.

The entry point calls `contractapi.NewChaincode` to create the chaincode, then `Start` to connect to the peer and wait for requests. If either call fails, `log.Fatalf` writes the error to standard error and exits with status `1`.

```go
func main() {
	chaincode, err := contractapi.NewChaincode(&SmartContract{})
	if err != nil {
		log.Fatalf("create chaincode: %v", err)
	}
	if err := chaincode.Start(); err != nil {
		log.Fatalf("start chaincode: %v", err)
	}
}
```

`Write` overwrites existing values. A real notarization contract should first check whether the key exists and reject repeated writes.

On Fabric 2.4 and later, use the Gateway API to evaluate `Read` for queries and submit `Write` for updates.
