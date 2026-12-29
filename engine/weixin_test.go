package engine

import (
	"context"
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-pay/gopay"
	"github.com/go-pay/gopay/wechat"
)

func TestWXOrderErrors(t *testing.T) {
	for _, tc := range []struct{ code, msg string }{
		{"SIGNERROR", "签名"},
		{"NOAUTH", "商户"},
		{"APPID_MCHID_NOT_MATCH", "商户号"},
		{"PARAM_ERROR", "参数"},
	} {
		err := wxOrderError(gopay.BodyMap{"err_code": tc.code, "return_msg": "private diagnostic content"})
		if !strings.Contains(err.Error(), tc.msg) || strings.Contains(err.Error(), "private") {
			t.Errorf("unsafe or unclear response for %s", tc.code)
		}
	}
}

func TestNativePrepay(t *testing.T) {
	key := randomKey()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fields := make(gopay.BodyMap)
		if err := xml.NewDecoder(r.Body).Decode(&fields); err != nil {
			t.Error(err)
			return
		}
		ok, err := wechat.VerifySign(key, wechat.SignType_HMAC_SHA256, fields)
		if err != nil || !ok || fields.GetString("total_fee") != "1234" || fields.GetString("trade_type") != "NATIVE" || fields.GetString("notify_url") != "https://local.test/weixin/call_back" {
			t.Error("invalid native request")
		}
		bm := gopay.BodyMap{"appid": "test", "mch_id": "merchant", "return_code": "SUCCESS", "result_code": "SUCCESS", "nonce_str": "test", "trade_type": "NATIVE", "sign_type": wechat.SignType_HMAC_SHA256, "code_url": "weixin://wxpay/bizpayurl?pr=TEST", "prepay_id": "test"}
		bm.Set("sign", wechat.GetReleaseSign(key, wechat.SignType_HMAC_SHA256, bm))
		xml.NewEncoder(w).Encode(bm)
	}))
	defer server.Close()
	client := wechat.NewClient("test", "merchant", key, true)
	client.BaseURL = server.URL
	g := &wxGateway{client, "test", "merchant", key, "https://local.test/weixin/call_back"}
	result, err := g.start(context.Background(), order{ID: randomKey(), Name: "测试", Price: 1234}, "127.0.0.1:1234", false)
	if err != nil || !strings.HasPrefix(result.QR, "data:image/png;base64,") {
		t.Fatal("failed to create payment QR", err)
	}
}
