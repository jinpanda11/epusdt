package route

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/GMWalletApp/epusdt/model/dao"
	"github.com/GMWalletApp/epusdt/model/mdb"
	"github.com/labstack/echo/v4"
)

func easyPayQuery(t *testing.T, e *echo.Echo, params url.Values) (map[string]interface{}, *httptest.ResponseRecorder) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api.php?"+params.Encode(), nil)
	req.RemoteAddr = "203.0.113.50:43120"
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	var result map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatalf("invalid JSON: %s", rec.Body.String())
	}
	return result, rec
}

func TestEasyPayOrderQuerySuccess(t *testing.T) {
	e := setupTestEnv(t)
	var merchant mdb.ApiKey
	if err := dao.Mdb.Where("pid = ?", "1").First(&merchant).Error; err != nil {
		t.Fatal(err)
	}
	paid := mdb.Orders{TradeId: "epay-trade-paid", OrderId: "epay-order-paid", ApiKeyID: merchant.ID,
		Amount: 10.5, Currency: "CNY", Name: "VIP月卡", PaymentType: mdb.PaymentTypeEpay,
		EpayType: "usdt.tron", Status: mdb.StatusPaySuccess}
	unpaid := mdb.Orders{TradeId: "epay-trade-unpaid", OrderId: "epay-order-unpaid", ApiKeyID: merchant.ID,
		Amount: 3, Currency: "CNY", Name: "点数", PaymentType: mdb.PaymentTypeEpay,
		Token: "USDT", Status: mdb.StatusWaitPay}
	foreign := mdb.Orders{TradeId: "foreign-trade", OrderId: "foreign-order", ApiKeyID: merchant.ID + 100,
		Amount: 5, PaymentType: mdb.PaymentTypeEpay, Status: mdb.StatusPaySuccess}
	gmpay := mdb.Orders{TradeId: "gmpay-trade", OrderId: "gmpay-order", ApiKeyID: merchant.ID,
		Amount: 5, PaymentType: mdb.PaymentTypeGmpay, Status: mdb.StatusPaySuccess}
	if err := dao.Mdb.Create(&[]mdb.Orders{paid, unpaid, foreign, gmpay}).Error; err != nil {
		t.Fatal(err)
	}

	params := url.Values{"act": {"order"}, "pid": {"1"}, "key": {testAPIToken}, "out_trade_no": {paid.OrderId}}
	result, rec := easyPayQuery(t, e, params)
	if rec.Code != http.StatusOK || result["code"] != float64(1) {
		t.Fatalf("query failed: HTTP %d %s", rec.Code, rec.Body.String())
	}
	if result["msg"] != "查询订单号成功" || result["trade_no"] != paid.TradeId || result["out_trade_no"] != paid.OrderId ||
		result["type"] != "usdt.tron" || result["pid"] != "1" || result["name"] != "VIP月卡" ||
		result["money"] != "10.50" || result["status"] != float64(1) {
		t.Fatalf("unexpected paid response: %v", result)
	}
	if result["addtime"] == "" || result["endtime"] == "" {
		t.Fatalf("missing timestamps: %v", result)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("authenticated query must not be cached")
	}

	params.Set("out_trade_no", unpaid.OrderId)
	result, _ = easyPayQuery(t, e, params)
	if result["code"] != float64(1) || result["status"] != float64(0) || result["endtime"] != "" {
		t.Fatalf("unexpected unpaid response: %v", result)
	}
	if result["type"] != "usdt" {
		t.Fatalf("type = %v, want usdt fallback", result["type"])
	}

	for _, orderID := range []string{"missing", foreign.OrderId, gmpay.OrderId} {
		params.Set("out_trade_no", orderID)
		result, _ = easyPayQuery(t, e, params)
		if result["code"] != float64(-1) || result["msg"] != "订单不存在" {
			t.Fatalf("%s: unexpected response: %v", orderID, result)
		}
	}
}

func TestEasyPayOrderQueryValidation(t *testing.T) {
	e := setupTestEnv(t)
	var merchant mdb.ApiKey
	if err := dao.Mdb.Where("pid = ?", "1").First(&merchant).Error; err != nil {
		t.Fatal(err)
	}
	order := mdb.Orders{TradeId: "epay-trade", OrderId: "epay-order", ApiKeyID: merchant.ID,
		Amount: 1, PaymentType: mdb.PaymentTypeEpay, Status: mdb.StatusPaySuccess}
	if err := dao.Mdb.Create(&order).Error; err != nil {
		t.Fatal(err)
	}
	valid := func() url.Values {
		return url.Values{"act": {"order"}, "pid": {"1"}, "key": {testAPIToken}, "out_trade_no": {order.OrderId}}
	}

	for _, tt := range []struct {
		name, field, value, msg string
	}{
		{"unsupported action", "act", "refund", "不支持的操作类型"},
		{"missing action", "act", "", "不支持的操作类型"},
		{"wrong key", "key", "wrong", "商户ID或密钥错误"},
		{"missing key", "key", "", "商户ID或密钥错误"},
		{"unknown pid", "pid", "999", "商户ID或密钥错误"},
		{"missing pid", "pid", "", "商户ID或密钥错误"},
		{"empty order id", "out_trade_no", "", "订单号不能为空"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			params := valid()
			params.Set(tt.field, tt.value)
			result, rec := easyPayQuery(t, e, params)
			if rec.Code != http.StatusOK || result["code"] != float64(-1) || result["msg"] != tt.msg {
				t.Fatalf("unexpected response: HTTP %d %v", rec.Code, result)
			}
			if result["trade_no"] != nil {
				t.Fatalf("rejected query leaked order: %v", result)
			}
		})
	}
}
