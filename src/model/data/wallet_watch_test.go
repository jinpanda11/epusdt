package data

import (
	"testing"

	"github.com/GMWalletApp/epusdt/internal/testutil"
	"github.com/GMWalletApp/epusdt/model/dao"
	"github.com/GMWalletApp/epusdt/model/mdb"
)

func TestPaymentWatchAddressesIncludesEnabledWalletsAndPendingOrders(t *testing.T) {
	cleanup := testutil.SetupTestDatabases(t)
	defer cleanup()

	wallets := []mdb.WalletAddress{
		{Network: mdb.NetworkEthereum, Address: "0x1111111111111111111111111111111111111111", Status: mdb.TokenStatusEnable},
		{Network: mdb.NetworkBase, Address: "0x2222222222222222222222222222222222222222", Status: mdb.TokenStatusEnable},
		{Network: mdb.NetworkEthereum, Address: "0x3333333333333333333333333333333333333333", Status: 2},
	}
	if err := dao.Mdb.Create(&wallets).Error; err != nil {
		t.Fatal(err)
	}
	orders := []mdb.Orders{
		{Network: mdb.NetworkBsc, TradeId: "t1", OrderId: "o1", ReceiveAddress: "0x4444444444444444444444444444444444444444",
			Token: "USDT", ActualAmount: 10, Status: mdb.StatusWaitPay, PaymentType: mdb.PaymentTypeEpay, Amount: 10},
		{Network: mdb.NetworkEthereum, TradeId: "t2", OrderId: "o2", ReceiveAddress: "0x5555555555555555555555555555555555555555",
			Token: "USDT", ActualAmount: 10, Status: mdb.StatusPaySuccess, PaymentType: mdb.PaymentTypeEpay, Amount: 10},
	}
	if err := dao.Mdb.Create(&orders).Error; err != nil {
		t.Fatal(err)
	}
	watches, err := PaymentWatchAddresses()
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, w := range watches {
		got[w.Network+"|"+w.Address] = true
	}
	want := []string{
		"binance|0x4444444444444444444444444444444444444444",
		"ethereum|0x1111111111111111111111111111111111111111",
		"base|0x2222222222222222222222222222222222222222",
	}
	for _, key := range want {
		if !got[key] {
			t.Fatalf("missing watch %s in %v", key, watches)
		}
	}
	for _, excluded := range []string{
		"ethereum|0x3333333333333333333333333333333333333333",
		"ethereum|0x5555555555555555555555555555555555555555",
	} {
		if got[excluded] {
			t.Fatalf("unexpected watch %s in %v", excluded, watches)
		}
	}
}
