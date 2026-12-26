package main

import (
	"errors"
	"math"
	"testing"

	"github.com/yeasy/blockchain_guide/11_app_dev/internal/testledger"
)

func TestTransferConservesBalancesAndRejectsInvalidOperations(t *testing.T) {
	ctx, _ := testledger.New("transfer-1", 100)
	contract := new(SmartContract)
	if err := contract.InitAccounts(ctx, "alice", "100", "bob", "50"); err != nil {
		t.Fatal(err)
	}
	if _, err := contract.Transfer(ctx, "alice", "bob", "30"); err != nil {
		t.Fatal(err)
	}
	alice, _ := contract.ReadAccount(ctx, "alice")
	bob, _ := contract.ReadAccount(ctx, "bob")
	if alice.Balance != 70 || bob.Balance != 80 || alice.Balance+bob.Balance != 150 {
		t.Fatalf("unexpected balances: alice=%d bob=%d", alice.Balance, bob.Balance)
	}
	if _, err := contract.Transfer(ctx, "alice", "bob", "100"); err == nil {
		t.Fatal("insufficient funds must be rejected")
	}
	if _, err := contract.Transfer(ctx, "alice", "alice", "10"); err == nil {
		t.Fatal("self-transfer must be rejected instead of minting value")
	}
	alice, _ = contract.ReadAccount(ctx, "alice")
	bob, _ = contract.ReadAccount(ctx, "bob")
	if alice.Balance != 70 || bob.Balance != 80 {
		t.Fatalf("rejected operations changed state: alice=%d bob=%d", alice.Balance, bob.Balance)
	}
}

func TestInitAccountsRejectsInvalidOpeningState(t *testing.T) {
	ctx, _ := testledger.New("init-1", 100)
	contract := new(SmartContract)
	if err := contract.InitAccounts(ctx, "alice", "-1", "bob", "50"); err == nil {
		t.Fatal("negative opening balance must be rejected")
	}
	if err := contract.InitAccounts(ctx, "alice", "100", "alice", "50"); err == nil {
		t.Fatal("duplicate account names must be rejected")
	}
	if err := contract.InitAccounts(ctx, "alice", "100", "", "50"); err == nil {
		t.Fatal("empty second account name must be rejected")
	}
	if _, err := contract.ReadAccount(ctx, "alice"); err == nil {
		t.Fatal("rejected initialization must not write state")
	}
}

func TestTransferChecksReceivingBalance(t *testing.T) {
	ctx, _ := testledger.New("transfer-limit", 100)
	contract := new(SmartContract)
	if err := contract.InitAccounts(ctx, "alice", "2", "bob", "9223372036854775806"); err != nil {
		t.Fatal(err)
	}
	if _, err := contract.Transfer(ctx, "alice", "bob", "1"); err != nil {
		t.Fatal(err)
	}
	if _, err := contract.Transfer(ctx, "alice", "bob", "1"); err == nil {
		t.Fatal("transfer above the receiving balance limit succeeded")
	}
	alice, _ := contract.ReadAccount(ctx, "alice")
	bob, _ := contract.ReadAccount(ctx, "bob")
	if alice.Balance != 1 || bob.Balance != math.MaxInt64 {
		t.Fatalf("unexpected balances: alice=%d bob=%d", alice.Balance, bob.Balance)
	}
	if err := contract.InitAccounts(ctx, "alice", "2", "bob", "9223372036854775808"); err == nil {
		t.Fatal("out-of-range opening balance accepted")
	}
}

// Fail after the first account has been written, even with valid inputs.
type failSecondWrite struct {
	*testledger.Stub
}

func (s failSecondWrite) PutState(key string, value []byte) error {
	if key == "bob" {
		return errors.New("second write failed")
	}
	return s.Stub.PutState(key, value)
}

func TestInitAccountsRollsBackOnSecondWriteFailure(t *testing.T) {
	ctx, stub := testledger.New("init-failure", 100)
	contract := new(SmartContract)
	ctx.SetStub(failSecondWrite{stub})
	err := stub.Transaction(func() error {
		return contract.InitAccounts(ctx, "alice", "100", "bob", "50")
	})
	if err == nil {
		t.Fatal("expected the second write to fail")
	}
	if _, err := contract.ReadAccount(ctx, "alice"); err == nil {
		t.Fatal("a failed transaction left a partial balance")
	}
	ctx.SetStub(stub)
	if err := stub.Transaction(func() error {
		return contract.InitAccounts(ctx, "alice", "30", "bob", "50")
	}); err != nil {
		t.Fatal(err)
	}
	alice, err := contract.ReadAccount(ctx, "alice")
	if err != nil || alice.Balance != 30 {
		t.Fatalf("retry did not commit: %+v, %v", alice, err)
	}
}
