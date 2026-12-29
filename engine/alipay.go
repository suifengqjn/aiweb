package engine

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"log"
	"net/http"
	_ "time/tzdata"

	"github.com/go-pay/gopay"
	"github.com/go-pay/gopay/alipay"
)

type aliGateway struct {
	client     *alipay.Client
	id, public string
}

func newAliGateway(c config) *aliGateway {
	a := c.Ali
	public, err := base64.StdEncoding.DecodeString(a.Public)
	if err != nil || a.AppID == "" {
		return nil
	}
	pub, err := x509.ParsePKIXPublicKey(public)
	if err != nil {
		return nil
	}
	if _, ok := pub.(*rsa.PublicKey); !ok {
		return nil
	}
	client, err := alipay.NewClient(a.AppID, a.Private, true)
	if err != nil {
		return nil
	}
	// The application key pair signs outgoing requests. Notifications must be
	// checked with Alipay's separate platform key before taking a buyer's money.
	keyBytes, err := base64.StdEncoding.DecodeString(a.Private)
	if err != nil {
		return nil
	}
	var signer *rsa.PrivateKey
	if private, err := x509.ParsePKCS1PrivateKey(keyBytes); err == nil {
		signer = private
	} else if private, err := x509.ParsePKCS8PrivateKey(keyBytes); err == nil {
		signer, _ = private.(*rsa.PrivateKey)
	}
	if signer == nil {
		return nil
	}
	if signer.PublicKey.Equal(pub) {
		log.Print("ali.public_key 误用了应用公钥，请改为支付宝平台公钥")
		return nil
	}
	client.SetLocation("Asia/Shanghai")
	client.SetSignType(alipay.RSA2).SetNotifyUrl(c.Server + "/zhifubao/call_back").SetReturnUrl(c.Server + "/zhifubao/return_url")
	return &aliGateway{client, a.AppID, a.Public}
}

func (p *payments) alipayRoutes(m *http.ServeMux) {
	m.HandleFunc("POST /zhifubao/call_back", p.notify("zfb", replyAlipay))
	m.HandleFunc("GET /zhifubao/return_url", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Referrer-Policy", "no-referrer")
		http.Redirect(w, r, "/#order", http.StatusSeeOther)
	})
}

func replyAlipay(w http.ResponseWriter, err error) {
	if err != nil {
		fmt.Fprint(w, "failure")
		return
	}
	fmt.Fprint(w, "success")
}

func (a *aliGateway) start(ctx context.Context, o order, _ string, mobile bool) (paymentLink, error) {
	data := gopay.BodyMap{"subject": o.Name, "out_trade_no": o.ID, "total_amount": o.amount(), "goods_type": "0", "timeout_express": "30m"}
	method := a.client.TradePagePay
	if mobile {
		method = a.client.TradeWapPay
	}
	link, err := method(ctx, data)
	if err != nil || link == "" {
		return paymentLink{}, checkoutError("支付宝支付链接生成失败，请联系客服")
	}
	return paymentLink{URL: link}, nil
}

func (a *aliGateway) verify(r *http.Request) (notice, error) {
	if r.ParseForm() != nil {
		return notice{}, invalidNotice
	}
	fields := make(gopay.BodyMap)
	for k, v := range r.PostForm {
		if len(v) != 1 {
			return notice{}, invalidNotice
		}
		fields.Set(k, v[0])
	}
	if fields.GetString("app_id") != a.id || fields.GetString("sign_type") != "RSA2" {
		return notice{}, invalidNotice
	}
	ok, err := alipay.VerifySign(a.public, fields)
	if err != nil || !ok {
		return notice{}, invalidNotice
	}
	switch fields.GetString("trade_status") {
	case "TRADE_SUCCESS", "TRADE_FINISHED":
		return notice{fields.GetString("out_trade_no"), fields.GetString("trade_no"), cents(fields.GetString("total_amount"))}, nil
	default:
		return notice{}, invalidNotice
	}
}
