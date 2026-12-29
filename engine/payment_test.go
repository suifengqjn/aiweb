package engine

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/go-pay/gopay"
	"github.com/go-pay/gopay/wechat"
)

type testGateway struct{ gateway }

func (testGateway) start(_ context.Context, _ order, _ string, _ bool) (paymentLink, error) {
	return paymentLink{QR: "test"}, nil
}

func postJSON(h http.Handler, path string, data any) *httptest.ResponseRecorder {
	var b strings.Builder
	json.NewEncoder(&b).Encode(data)
	r := httptest.NewRequest("POST", path, strings.NewReader(b.String()))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestPurchase(t *testing.T) {
	// Use fixture software independent of the live catalog and merchant credentials.
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(root) })
	if err := os.MkdirAll("apps/core", 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("apps/core/test.json", []byte(`{"app_name":"测试","db_name":"test","sub_items":{"2":{"acc_type":"2","price":"19.90"}}}`), 0600); err != nil {
		t.Fatal(err)
	}
	var creates atomic.Int32
	accounts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		checkAccountAuth(t, r)
		if r.URL.Path != "/create/order" {
			t.Error("unexpected path")
			http.Error(w, "", 500)
			return
		}
		creates.Add(1)
		var fields map[string]string
		json.NewDecoder(r.Body).Decode(&fields)
		if fields["db_name"] != "test" || fields["amount"] != "19.90" || fields["acc_type"] != "2" || fields["plat_form"] != "wx" || fields["plat_trade_no"] != "transaction" || fields["app_id"] != fields["seller_trade_no"] {
			t.Error("incorrect order sent to account service")
		}
		fmt.Fprint(w, `{"Success":true}`)
	}))
	defer accounts.Close()
	p := newPayments(config{Account: accounts.URL, AccountSignKey: testAccountKey}, t.TempDir())
	key := randomKey()
	p.providers["wx"] = testGateway{&wxGateway{key: key, id: "app", merchant: "merchant"}}
	mux := http.NewServeMux()
	p.routes(mux)
	params := map[string]string{"db_name": "test", "name": "测试", "acc_type": "2", "platform": "wx", "price": "0.01"}
	if postJSON(mux, "/api/pay/create", params).Code != 400 {
		t.Fatal("accepted tampered price")
	}
	params["price"] = "19.90"
	created := postJSON(mux, "/api/pay/create", params)
	if created.Code != 201 {
		t.Fatal(created.Body.String())
	}
	var checkout struct{ Token string }
	json.Unmarshal(created.Body.Bytes(), &checkout)
	id := orderID(checkout.Token)
	status := func(token string) string {
		return postJSON(mux, "/api/pay/status", map[string]string{"token": token}).Body.String()
	}
	if strings.Contains(status(checkout.Token), id) || strings.Contains(status(id), id) {
		t.Fatal("exposed unissued license")
	}
	notify := func(amount string, valid bool) bool {
		bm := gopay.BodyMap{"return_code": "SUCCESS", "result_code": "SUCCESS", "trade_type": "NATIVE", "fee_type": "CNY", "appid": "app", "mch_id": "merchant", "transaction_id": "transaction", "out_trade_no": id, "total_fee": amount, "nonce_str": "test"}
		if valid {
			bm.Set("sign", wechat.GetReleaseSign(key, wechat.SignType_HMAC_SHA256, bm))
		}
		data, err := xml.Marshal(bm)
		if err != nil {
			t.Error(err)
			return false
		}
		req := httptest.NewRequest("POST", "/weixin/call_back", strings.NewReader(string(data)))
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		return strings.Contains(w.Body.String(), ">SUCCESS<")
	}
	if notify("1990", false) || notify("199", true) || creates.Load() != 0 {
		t.Fatal("accepted invalid callback")
	}
	var group sync.WaitGroup
	for i := 0; i < 5; i++ {
		group.Add(1)
		go func() {
			defer group.Done()
			if !notify("1990", true) {
				t.Error("notify failed")
			}
		}()
	}
	group.Wait()
	if creates.Load() != 1 || !strings.Contains(status(checkout.Token), id) || strings.Contains(status(id), id) {
		t.Fatal("incorrect delivery")
	}
}

func TestRecoverPaidOrder(t *testing.T) {
	var creates int
	id := randomKey()
	svc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		checkAccountAuth(t, r)
		if r.URL.Path == "/create/order" {
			creates++
			http.Error(w, "connection lost after write", 502)
			return
		}
		if r.URL.Path != "/query/order" {
			t.Error("unexpected recovery path")
			http.Error(w, "", 404)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{
			"Success": true, "AccountInfo": map[string]int{"ori_type": 1},
			"Order": map[string]string{"app_id": id, "db_name": "test", "plat_trade_no": "trade",
				"platform": "zfb", "amount": "6.00", "seller_trade_no": id},
		})
	}))
	defer svc.Close()
	cfg := config{Account: svc.URL, AccountSignKey: testAccountKey}
	p := newPayments(cfg, t.TempDir())
	o := order{ID: id, Platform: "zfb", DB: "test", Price: 600, Type: "1", Status: "pending"}
	if err := p.save(&o); err != nil {
		t.Fatal(err)
	}
	n := notice{id, "trade", 600}
	if p.settle(context.Background(), "zfb", n) == nil {
		t.Fatal("unexpected acknowledgement")
	}
	saved, err := p.read(id)
	if err != nil || saved.Status != "paid" {
		t.Fatal("payment not saved")
	}
	restarted := newPayments(cfg, p.dir)
	if err := restarted.settle(context.Background(), "zfb", n); err != nil {
		t.Fatal(err)
	}
	saved, _ = restarted.read(id)
	if creates != 1 || saved.Status != "issued" {
		t.Fatal("recovery failed")
	}
}

func TestRetryRequiresConfirmedAbsence(t *testing.T) {
	for _, tc := range []struct {
		name       string
		httpStatus int
		body       string
		recreate   bool
	}{
		{"database error", 200, `{"Success":false,"Code":"QUERY_FAILED"}`, false},
		{"legacy ambiguous failure", 200, `{"Success":false,"Msg":"未找到卡密订单"}`, false},
		{"license without order", 200, `{"Success":false,"Code":"INCOMPLETE_ORDER"}`, false},
		{"order without license", 200, `{"Success":false,"Code":"ORDER_NOT_FOUND","Order":{}}`, false},
		{"invalid result", 200, `{"Code":"ORDER_NOT_FOUND"}`, false},
		{"incomplete success", 200, `{"Success":true,"Order":{}}`, false},
		{"truncated JSON", 200, `{"Success":false,"Code":"ORDER_NOT_FOUND"`, false},
		{"unavailable", 503, `{"Success":false,"Code":"ORDER_NOT_FOUND"}`, false},
		{"rolled back", 200, `{"Success":false,"Code":"ORDER_NOT_FOUND"}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var creates, queries atomic.Int32
			id := randomKey()
			svc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				checkAccountAuth(t, r)
				switch r.URL.Path {
				case "/create/order":
					if creates.Add(1) == 1 {
						http.Error(w, "ambiguous failure", 502)
						return
					}
					fmt.Fprint(w, `{"Success":true}`)
				case "/query/order":
					queries.Add(1)
					var params map[string]string
					if err := json.NewDecoder(r.Body).Decode(&params); err != nil || params["db_name"] != "test" || params["app_id"] != id {
						t.Error("invalid query")
					}
					w.WriteHeader(tc.httpStatus)
					fmt.Fprint(w, tc.body)
				default:
					t.Error("unexpected path")
					http.NotFound(w, r)
				}
			}))
			defer svc.Close()
			p := newPayments(config{Account: svc.URL, AccountSignKey: testAccountKey}, t.TempDir())
			o := order{ID: id, Platform: "wx", DB: "test", Price: 600, Type: "1", Status: "pending"}
			if err := p.save(&o); err != nil {
				t.Fatal(err)
			}
			n := notice{id, "trade", 600}
			if err := p.settle(context.Background(), "wx", n); err == nil {
				t.Fatal("first attempt unexpectedly confirmed")
			}
			for i := 0; i < 2; i++ {
				err := p.settle(context.Background(), "wx", n)
				if (err == nil) != tc.recreate {
					t.Fatalf("unexpected replay result: %v", err)
				}
			}
			saved, err := p.read(id)
			if err != nil {
				t.Fatal(err)
			}
			if tc.recreate {
				if saved.Status != "issued" || creates.Load() != 2 || queries.Load() != 1 {
					t.Fatal("confirmed rollback was not recovered exactly once")
				}
			} else if saved.Status != "paid" || creates.Load() != 1 || queries.Load() != 2 {
				t.Fatal("ambiguous lookup caused a duplicate write or false delivery")
			}
		})
	}
}
