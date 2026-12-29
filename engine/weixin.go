package engine

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"net"
	"net/http"
	"strconv"
	"strings"

	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/qr"
	"github.com/go-pay/gopay"
	"github.com/go-pay/gopay/wechat"
)

type wxGateway struct {
	client                    *wechat.Client
	id, merchant, key, notify string
}

func newWXGateway(c config) *wxGateway {
	w := c.WX
	if w.AppID == "" || w.Merchant == "" || len(w.Key) != 32 {
		return nil
	}
	client := wechat.NewClient(w.AppID, w.Merchant, w.Key, true)
	if w.Cert != "" && client.AddCertPkcs12FilePath(w.Cert) != nil {
		return nil
	}
	return &wxGateway{client, w.AppID, w.Merchant, w.Key, c.Server + "/weixin/call_back"}
}

func (p *payments) weixinRoutes(m *http.ServeMux) {
	m.HandleFunc("POST /weixin/call_back", p.notify("wx", replyWeixin))
}

func replyWeixin(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "text/xml; charset=utf-8")
	if err != nil {
		fmt.Fprint(w, "<xml><return_code>FAIL</return_code></xml>")
		return
	}
	fmt.Fprint(w, "<xml><return_code>SUCCESS</return_code><return_msg>OK</return_msg></xml>")
	return

}

func wxOrderError(fields gopay.BodyMap) error {
	switch fields.GetString("err_code") {
	case "APPID_MCHID_NOT_MATCH", "APPID_NOT_EXIST", "MCHID_NOT_EXIST":
		return checkoutError("微信应用与商户号配置异常，请联系客服")
	case "NOAUTH", "NOTENOUGH", "MCH_NOT_EXISTS":
		return checkoutError("商户暂时无法使用微信扫码支付，请联系客服")
	case "SIGNERROR":
		return checkoutError("微信下单签名错误，请联系客服")
	case "PARAM_ERROR", "INVALID_REQUEST", "XML_FORMAT_ERROR":
		return checkoutError("微信下单参数错误，请联系客服")
	case "ORDERPAID":
		return checkoutError("该订单已付款，请到「我的订单」查看，避免重复支付")
	}
	if strings.Contains(fields.GetString("return_msg"), "签名错误") {
		return checkoutError("微信下单签名错误，请联系客服")
	}
	return checkoutError("微信未接受该订单，请稍后重试或联系客服")
}

func (w *wxGateway) start(ctx context.Context, o order, addr string, _ bool) (paymentLink, error) {
	ip, _, err := net.SplitHostPort(addr)
	if err != nil {
		return paymentLink{}, err
	}
	bm := gopay.BodyMap{
		"nonce_str": randomKey(), "body": o.Name, "out_trade_no": o.ID,
		"total_fee": strconv.FormatInt(o.Price, 10), "spbill_create_ip": ip,
		"notify_url": w.notify, "trade_type": "NATIVE", "product_id": o.ID,
		"sign_type": wechat.SignType_HMAC_SHA256,
	}
	// Sign the original set of fields, including any extension fields returned
	// by the gateway. Decoding into a reduced response struct loses those fields.
	raw, err := w.client.PostWeChatAPISelf(ctx, bm, "/pay/unifiedorder", nil)
	if err != nil {
		return paymentLink{}, checkoutError("连接微信支付失败，请稍后重试或联系客服")
	}
	fields := make(gopay.BodyMap)
	if xml.Unmarshal(raw, &fields) != nil {
		return paymentLink{}, checkoutError("微信支付返回格式异常，请联系客服")
	}
	if fields.GetString("return_code") != "SUCCESS" || fields.GetString("result_code") != "SUCCESS" {
		return paymentLink{}, wxOrderError(fields)
	}
	if fields.GetString("appid") != w.id || fields.GetString("mch_id") != w.merchant {
		return paymentLink{}, checkoutError("微信支付商户信息不匹配，请联系客服")
	}
	ok, err := wechat.VerifySign(w.key, wechat.SignType_HMAC_SHA256, fields)
	if err != nil || !ok {
		return paymentLink{}, checkoutError("微信下单响应验签失败，请联系客服")
	}
	codeURL := fields.GetString("code_url")
	if !strings.HasPrefix(codeURL, "weixin://") {
		return paymentLink{}, checkoutError("微信未返回扫码链接，请联系客服")
	}
	code, err := qr.Encode(codeURL, qr.M, qr.Auto)
	if err != nil {
		return paymentLink{}, err
	}
	size := code.Bounds().Dx()
	scale := 400 / (size + 8)
	scaled, err := barcode.Scale(code, size*scale, size*scale)
	if err != nil {
		return paymentLink{}, err
	}
	canvas := image.NewGray(image.Rect(0, 0, (size+8)*scale, (size+8)*scale))
	draw.Draw(canvas, canvas.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.Draw(canvas, scaled.Bounds().Add(image.Pt(4*scale, 4*scale)), scaled, image.Point{}, draw.Src)
	var b bytes.Buffer
	if err = png.Encode(&b, canvas); err != nil {
		return paymentLink{}, err
	}
	return paymentLink{QR: "data:image/png;base64," + base64.StdEncoding.EncodeToString(b.Bytes())}, nil
}

func (w *wxGateway) verify(r *http.Request) (notice, error) {
	fields := make(gopay.BodyMap)
	if xml.NewDecoder(r.Body).Decode(&fields) != nil {
		return notice{}, invalidNotice
	}
	if fields.GetString("return_code") != "SUCCESS" || fields.GetString("result_code") != "SUCCESS" ||
		fields.GetString("appid") != w.id || fields.GetString("mch_id") != w.merchant ||
		fields.GetString("trade_type") != "NATIVE" || (fields.GetString("fee_type") != "" && fields.GetString("fee_type") != "CNY") {
		return notice{}, invalidNotice
	}
	ok, err := wechat.VerifySign(w.key, wechat.SignType_HMAC_SHA256, fields)
	if err != nil || !ok {
		return notice{}, invalidNotice
	}
	amount, err := strconv.ParseInt(fields.GetString("total_fee"), 10, 64)
	if err != nil || amount <= 0 {
		return notice{}, invalidNotice
	}
	return notice{fields.GetString("out_trade_no"), fields.GetString("transaction_id"), amount}, nil
}
