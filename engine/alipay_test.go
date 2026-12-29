package engine

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestAliNotify(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := x509.MarshalPKIXPublicKey(&key.PublicKey)
	g := aliGateway{id: "test", public: base64.StdEncoding.EncodeToString(raw)}
	params := url.Values{"app_id": {"test"}, "trade_status": {"TRADE_SUCCESS"}, "trade_no": {"trade"}, "out_trade_no": {randomKey()}, "total_amount": {"6.00"}}
	hash := sha256.Sum256([]byte(params.Encode()))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, hash[:])
	if err != nil {
		t.Fatal(err)
	}
	params.Set("sign_type", "RSA2")
	params.Set("sign", base64.StdEncoding.EncodeToString(sig))
	verify := func() (notice, error) {
		req := httptest.NewRequest("POST", "/", strings.NewReader(params.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		return g.verify(req)
	}
	if n, err := verify(); err != nil || n.Cents != 600 {
		t.Fatal("valid notification rejected")
	}
	params.Set("total_amount", "600")
	if _, err := verify(); err == nil {
		t.Fatal("unsigned change accepted")
	}
}

func TestAliCheckout(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := x509.MarshalPKIXPublicKey(&key.PublicKey)
	cfg := config{Server: "https://local.test"}
	cfg.Ali.AppID = "test"
	cfg.Ali.Public = base64.StdEncoding.EncodeToString(raw)
	cfg.Ali.Private = base64.StdEncoding.EncodeToString(x509.MarshalPKCS1PrivateKey(key))
	if newAliGateway(cfg) != nil {
		t.Fatal("application public key accepted as Alipay verification key")
	}
	platform, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	raw, err = x509.MarshalPKIXPublicKey(&platform.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Ali.Public = base64.StdEncoding.EncodeToString(raw)
	g := gateways(cfg)["zfb"]
	if g == nil {
		t.Fatal("valid credentials rejected")
	}
	for _, mobile := range []bool{true, false} {
		result, err := g.start(context.Background(), order{ID: randomKey(), Name: "测试", Price: 1900}, "", mobile)
		if err != nil {
			t.Fatal("local checkout failed")
		}
		u, err := url.Parse(result.URL)
		if err != nil || u.Scheme != "https" || u.Query().Get("notify_url") != cfg.Server+"/zhifubao/call_back" || u.Query().Get("sign_type") != "RSA2" || strings.Contains(u.Query().Get("method"), ".wap.") != mobile {
			t.Fatal("incorrect checkout parameters")
		}
	}
}
