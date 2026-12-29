package engine

import (
	"context"
	"errors"
	"log"
	"net/http"
)

type paymentLink struct{ URL, QR string }

// Only these messages are safe to show to the buyer. SDK errors may contain
// signed request data or the raw merchant response.
type checkoutError string

func (e checkoutError) Error() string { return string(e) }

type notice struct {
	ID, Trade string
	Cents     int64
}
type gateway interface {
	start(context.Context, order, string, bool) (paymentLink, error)
	verify(*http.Request) (notice, error)
}

func gateways(c config) map[string]gateway {
	providers := make(map[string]gateway)
	if client := newAliGateway(c); client != nil {
		providers["zfb"] = client
	} else {
		log.Print("支付宝未启用，请检查 ali 应用私钥与支付宝公钥")
	}
	if client := newWXGateway(c); client != nil {
		providers["wx"] = client
	} else {
		log.Print("微信支付未启用，请检查 weixin 商户配置与证书")
	}
	return providers
}

var invalidNotice = errors.New("支付通知无效")
