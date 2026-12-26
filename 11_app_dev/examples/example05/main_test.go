package main

import (
	"testing"

	"github.com/yeasy/blockchain_guide/11_app_dev/internal/testledger"
)

func TestEnergyTradeConservesAssetsAndStatusLifecycle(t *testing.T) {
	ctx, stub := testledger.New("home-1", 100)
	contract := new(SmartContract)
	seller, _ := contract.CreateUser(ctx, "100", "0")
	stub.SetTransaction("home-2", 101)
	buyer, _ := contract.CreateUser(ctx, "0", "100")
	stub.SetTransaction("trade-1", 102)
	tx, err := contract.BuyByAddress(ctx, seller.Address, buyer.Address+"1", buyer.Address, "20")
	if err != nil || tx.ID != 0 {
		t.Fatalf("trade = %+v, %v", tx, err)
	}
	seller, _ = contract.GetHomeByAddress(ctx, seller.Address)
	buyer, _ = contract.GetHomeByAddress(ctx, buyer.Address)
	if seller.Energy+buyer.Energy != 100 || seller.Money+buyer.Money != 100 {
		t.Fatalf("assets not conserved: seller=%+v buyer=%+v", seller, buyer)
	}
	if _, err := contract.BuyByAddress(ctx, seller.Address, buyer.Address+"1", buyer.Address, "100"); err == nil {
		t.Fatal("insufficient energy must be rejected")
	}
	if _, err := contract.BuyByAddress(ctx, buyer.Address, buyer.Address+"1", buyer.Address, "1"); err == nil {
		t.Fatal("self-trade must be rejected")
	}
	if _, err := contract.ChangeStatus(ctx, seller.Address, seller.Address+"1", "0"); err != nil {
		t.Fatal(err)
	}
	if _, err := contract.ChangeStatus(ctx, seller.Address, seller.Address+"1", "0"); err == nil {
		t.Fatal("duplicate status transition must be rejected")
	}
	if _, err := contract.ChangeStatus(ctx, seller.Address, seller.Address+"1", "2"); err == nil {
		t.Fatal("unknown status must be rejected")
	}
}

func TestTradeChecksBothReceivingBalances(t *testing.T) {
	const nearLimit = "9223372036854775806"
	for _, test := range []struct{ name, money, energy string }{
		{"seller money", nearLimit, "0"},
		{"buyer energy", "0", nearLimit},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx, stub := testledger.New("seller", 100)
			contract := new(SmartContract)
			seller, err := contract.CreateUser(ctx, "2", test.money)
			if err != nil {
				t.Fatal(err)
			}
			stub.SetTransaction("buyer", 101)
			buyer, err := contract.CreateUser(ctx, test.energy, "2")
			if err != nil {
				t.Fatal(err)
			}
			buy := func() error {
				_, err := contract.BuyByAddress(ctx, seller.Address, buyer.Address+"1", buyer.Address, "1")
				return err
			}
			if err := buy(); err != nil {
				t.Fatal(err)
			}
			if err := buy(); err == nil {
				t.Fatal("trade above the balance limit succeeded")
			}
			currentSeller, _ := contract.GetHomeByAddress(ctx, seller.Address)
			currentBuyer, _ := contract.GetHomeByAddress(ctx, buyer.Address)
			if currentSeller.Energy != 1 || currentBuyer.Money != 1 ||
				currentSeller.Money != seller.Money+1 || currentBuyer.Energy != buyer.Energy+1 {
				t.Fatalf("unexpected balances: seller=%+v buyer=%+v", currentSeller, currentBuyer)
			}
		})
	}
}
