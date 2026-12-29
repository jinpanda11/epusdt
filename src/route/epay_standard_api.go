package route

import (
	"crypto/subtle"
	"fmt"
	"net/http"
	"strings"

	"github.com/GMWalletApp/epusdt/middleware"
	"github.com/GMWalletApp/epusdt/model/data"
	"github.com/GMWalletApp/epusdt/model/mdb"
	"github.com/labstack/echo/v4"
)

type easyPayOrderQueryResponse struct {
	Code       int    `json:"code"`
	Msg        string `json:"msg"`
	TradeNo    string `json:"trade_no"`
	OutTradeNo string `json:"out_trade_no"`
	Type       string `json:"type"`
	Pid        string `json:"pid"`
	Addtime    string `json:"addtime"`
	Endtime    string `json:"endtime"`
	Name       string `json:"name"`
	Money      string `json:"money"`
	Status     int    `json:"status"`
}

type easyPayErrorResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

func easyPayQueryError(ctx echo.Context, msg string) error {
	return ctx.JSON(http.StatusOK, easyPayErrorResponse{Code: -1, Msg: msg})
}

// easyPayOrderQuery implements the standard EasyPay single order query API:
// GET /api.php?act=order&pid=<pid>&key=<key>&out_trade_no=<merchant order>.
func easyPayOrderQuery(ctx echo.Context) error {
	ctx.Response().Header().Set("Cache-Control", "no-store")

	act := strings.TrimSpace(ctx.QueryParam("act"))
	if act != "order" {
		return easyPayQueryError(ctx, "不支持的操作类型")
	}
	pid := strings.TrimSpace(ctx.QueryParam("pid"))
	secret := strings.TrimSpace(ctx.QueryParam("key"))
	if pid == "" || secret == "" {
		return easyPayQueryError(ctx, "商户ID或密钥错误")
	}
	apiKey, err := data.GetEnabledApiKey(pid)
	if err != nil || apiKey == nil || apiKey.ID == 0 ||
		subtle.ConstantTimeCompare([]byte(secret), []byte(apiKey.SecretKey)) != 1 ||
		!middleware.IsIPWhitelisted(apiKey.IpWhitelist, ctx.RealIP()) {
		return easyPayQueryError(ctx, "商户ID或密钥错误")
	}

	outTradeNo := strings.TrimSpace(ctx.QueryParam("out_trade_no"))
	if outTradeNo == "" {
		return easyPayQueryError(ctx, "订单号不能为空")
	}
	_ = data.TouchApiKeyUsage(apiKey.ID)

	var order mdb.Orders
	result := epayOrderLookup(apiKey.ID, "order_id", outTradeNo).Limit(1).Find(&order)
	if result.Error != nil || order.ID == 0 {
		return easyPayQueryError(ctx, "订单不存在")
	}

	status := 0
	endtime := ""
	if order.Status == mdb.StatusPaySuccess {
		status = 1
		endtime = order.UpdatedAt.StdTime().Format("2006-01-02 15:04:05")
	}
	epayType := strings.TrimSpace(order.EpayType)
	if epayType == "" {
		epayType = strings.ToLower(strings.TrimSpace(order.Token))
	}
	if epayType == "" {
		epayType = "usdt"
	}
	return ctx.JSON(http.StatusOK, easyPayOrderQueryResponse{
		Code:       1,
		Msg:        "查询订单号成功",
		TradeNo:    order.TradeId,
		OutTradeNo: order.OrderId,
		Type:       epayType,
		Pid:        apiKey.Pid,
		Addtime:    order.CreatedAt.StdTime().Format("2006-01-02 15:04:05"),
		Endtime:    endtime,
		Name:       order.Name,
		Money:      fmt.Sprintf("%.2f", order.Amount),
		Status:     status,
	})
}
