package testledger

import (
	"errors"
	"testing"
)

func TestTransactionReadsOnlyCommittedState(t *testing.T) {
	_, stub := New("tx", 100)
	if err := stub.PutState("old", []byte("v1")); err != nil {
		t.Fatal(err)
	}
	check := func(key, want string) {
		t.Helper()
		value, err := stub.GetState(key)
		if err != nil || string(value) != want {
			t.Fatalf("GetState(%q) = %q, %v; want %q", key, value, err, want)
		}
	}
	write := func() error {
		if err := stub.DelState("old"); err != nil {
			return err
		}
		if err := stub.PutState("new", []byte("v2")); err != nil {
			return err
		}
		check("old", "v1")
		check("new", "")
		return stub.PutState("new", []byte("v3"))
	}
	rejected := errors.New("reject transaction")
	err := stub.Transaction(func() error {
		if err := write(); err != nil {
			return err
		}
		return rejected
	})
	if !errors.Is(err, rejected) {
		t.Fatalf("unexpected error: %v", err)
	}
	check("old", "v1")
	check("new", "")
	if err := stub.Transaction(write); err != nil {
		t.Fatal(err)
	}
	check("old", "")
	check("new", "v3")
}
