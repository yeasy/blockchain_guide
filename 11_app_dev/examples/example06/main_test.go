package main

import (
	"math"
	"testing"

	"github.com/yeasy/blockchain_guide/11_app_dev/internal/testledger"
)

func TestOrderLifecycleConservationIncrementalIDsAndDuplicates(t *testing.T) {
	ctx, stub := testledger.New("user-1", 100)
	contract := new(SmartContract)
	sender, _ := contract.CreateUser(ctx, "sender", "a", "1", "100")
	stub.SetTransaction("user-2", 101)
	receiver, _ := contract.CreateUser(ctx, "receiver", "b", "2", "50")
	stub.SetTransaction("express-1", 102)
	express, _ := contract.CreateExpress(ctx, "carrier", "hub", "3", "0")
	stub.SetTransaction("point-1", 103)
	point, _ := contract.CreateExpressPoint(ctx, "point", "hub", "4")
	if _, err := contract.AddExpressPoint(ctx, point.Address); err != nil {
		t.Fatal(err)
	}
	if _, err := contract.AddExpressPoint(ctx, point.Address); err == nil {
		t.Fatal("duplicate carrier point must be rejected")
	}
	stub.SetTransaction("order-1", 104)
	order0, err := contract.CreateExpressOrder(ctx, "a", "b", sender.Address, receiver.Address, "1", "2", senderPaysCode, "10", "10")
	if err != nil || order0.ID != 0 {
		t.Fatalf("order0 = %+v, %v", order0, err)
	}
	if _, err := contract.UpdateExpressOrder(ctx, "0", point.Address); err != nil {
		t.Fatal(err)
	}
	if _, err := contract.UpdateExpressOrder(ctx, "0", point.Address); err == nil {
		t.Fatal("duplicate route point must be rejected")
	}
	finished, err := contract.FinishExpressOrder(ctx, receiver.Address, "0", receiver.Address+"1")
	if err != nil || finished.ExpressOrderSign != signedOrderState {
		t.Fatalf("finish = %+v, %v", finished, err)
	}
	if _, err := contract.FinishExpressOrder(ctx, receiver.Address, "0", receiver.Address+"1"); err == nil {
		t.Fatal("duplicate finish must be rejected")
	}
	if _, err := contract.UpdateExpressOrder(ctx, "0", point.Address); err == nil {
		t.Fatal("signed order must reject route changes")
	}
	sender, _ = contract.GetUserByAddress(ctx, sender.Address)
	receiver, _ = contract.GetUserByAddress(ctx, receiver.Address)
	express, _ = contract.GetExpress(ctx)
	if sender.Money+receiver.Money+express.Money != 150 {
		t.Fatalf("money not conserved: sender=%d receiver=%d express=%d", sender.Money, receiver.Money, express.Money)
	}
	stub.SetTransaction("order-2", 105)
	order1, err := contract.CreateExpressOrder(ctx, "a", "b", sender.Address, receiver.Address, "1", "2", receiverPaysCode, "0", "10")
	if err != nil || order1.ID != 1 {
		t.Fatalf("order1 = %+v, %v", order1, err)
	}
	receiver.Money = 5
	stub.PutState(userKey(receiver.Address), testledger.JSON(receiver))
	if _, err := contract.FinishExpressOrder(ctx, receiver.Address, "1", receiver.Address+"1"); err == nil {
		t.Fatal("receiver with insufficient money must be rejected")
	}
}

func TestCashOnDeliveryRejectsSenderPrepayment(t *testing.T) {
	ctx, stub := testledger.New("sender", 100)
	contract := new(SmartContract)
	sender, err := contract.CreateUser(ctx, "sender", "a", "1", "20")
	if err != nil {
		t.Fatal(err)
	}
	stub.SetTransaction("receiver", 101)
	receiver, err := contract.CreateUser(ctx, "receiver", "b", "2", "20")
	if err != nil {
		t.Fatal(err)
	}
	stub.SetTransaction("order", 102)
	if _, err := contract.CreateExpressOrder(ctx, "a", "b", sender.Address, receiver.Address, "1", "2", receiverPaysCode, "10", "10"); err == nil {
		t.Fatal("cash on delivery accepted a sender prepayment")
	}
	if count, err := currentID(ctx, orderCounterKey); err != nil || count != 0 {
		t.Fatalf("order counter = %d, %v", count, err)
	}
	for _, user := range []*User{sender, receiver} {
		saved, err := contract.GetUserByAddress(ctx, user.Address)
		if err != nil || saved.Money != 20 {
			t.Fatalf("balance changed: %+v, %v", saved, err)
		}
	}
}

func TestSecondCarrierCannotReplaceBalanceOrPoints(t *testing.T) {
	ctx, stub := testledger.New("carrier-a", 100)
	contract := new(SmartContract)
	first, err := contract.CreateExpress(ctx, "A", "hub", "1", "10")
	if err != nil {
		t.Fatal(err)
	}
	stub.SetTransaction("point", 101)
	point, err := contract.CreateExpressPoint(ctx, "station", "hub", "2")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := contract.AddExpressPoint(ctx, point.Address); err != nil {
		t.Fatal(err)
	}
	stub.SetTransaction("carrier-b", 102)
	if _, err := contract.CreateExpress(ctx, "B", "office", "3", "0"); err == nil {
		t.Fatal("second carrier creation succeeded")
	}
	carrier, _ := contract.GetExpress(ctx)
	station, _ := contract.GetExpressPointByAddress(ctx, point.Address)
	if carrier.Address != first.Address || carrier.Money != 10 || len(carrier.ExpressPointAddresses) != 1 ||
		carrier.ExpressPointAddresses[0] != point.Address || station.ExpressAddress != first.Address {
		t.Fatalf("carrier or station changed: %+v %+v", carrier, station)
	}
}

func TestFinishingAnOrderChecksTheCarrierBalance(t *testing.T) {
	for _, payer := range []string{senderPaysCode, receiverPaysCode} {
		t.Run(payer, func(t *testing.T) {
			ctx, stub := testledger.New("carrier", 100)
			contract := new(SmartContract)
			if _, err := contract.CreateExpress(ctx, "carrier", "hub", "1", "9223372036854775806"); err != nil {
				t.Fatal(err)
			}
			stub.SetTransaction("sender", 101)
			sender, _ := contract.CreateUser(ctx, "sender", "a", "2", "2")
			stub.SetTransaction("receiver", 102)
			receiver, _ := contract.CreateUser(ctx, "receiver", "b", "3", "2")
			prepaid := "0"
			if payer == senderPaysCode {
				prepaid = "1"
			}
			for _, id := range []string{"0", "1"} {
				_, err := contract.CreateExpressOrder(ctx, "a", "b", sender.Address, receiver.Address, "2", "3", payer, prepaid, "1")
				if err != nil {
					t.Fatal(err)
				}
				_, err = contract.FinishExpressOrder(ctx, receiver.Address, id, receiver.Address+"1")
				if (id == "0") != (err == nil) {
					t.Fatalf("unexpected result for order %s: %v", id, err)
				}
			}
			carrier, _ := contract.GetExpress(ctx)
			order, _ := contract.GetExpressOrderByID(ctx, "1")
			receiver, _ = contract.GetUserByAddress(ctx, receiver.Address)
			if carrier.Money != math.MaxInt64 || order.ExpressOrderSign != unsignedOrderState ||
				(payer == receiverPaysCode && receiver.Money != 1) ||
				(payer == senderPaysCode && order.ExpressMoneySenderPay != 1) {
				t.Fatalf("partial settlement: carrier=%+v order=%+v receiver=%+v", carrier, order, receiver)
			}
		})
	}
}
