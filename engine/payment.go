package engine

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"sync"
	"time"
)

type order struct {
	ID        string `json:"app_id"`
	DB        string `json:"db_name"`
	Type      string `json:"acc_type"`
	Platform  string `json:"plat_form"`
	Trade     string `json:"plat_trade_no"`
	Name      string
	Price     int64 // 分
	Created   time.Time
	LastIssue time.Time
	Status    string
}

func (o order) amount() string { return fmt.Sprintf("%d.%02d", o.Price/100, o.Price%100) }

var moneyPattern = regexp.MustCompile(`^([0-9]{1,8})(?:\.([0-9]{1,2}))?$`)

func cents(amount string) int64 {
	m := moneyPattern.FindStringSubmatch(amount)
	if m == nil {
		return 0
	}
	n, _ := strconv.ParseInt(m[1]+(m[2] + "00")[:2], 10, 64)
	return n
}

type payments struct {
	accountHost    string
	accountSignKey string
	dir            string
	providers      map[string]gateway
	client         *http.Client
	// Serialize writes for the same order, without blocking unrelated purchases.
	locks [256]sync.Mutex
}

func newPayments(c config, dir string) *payments {
	return &payments{
		accountHost:    c.Account,
		accountSignKey: c.AccountSignKey,
		dir:            dir,
		providers:      gateways(c),
		client: &http.Client{
			Timeout:       5 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

func (p *payments) routes(m *http.ServeMux) {
	m.HandleFunc("GET /api/pay/methods", func(w http.ResponseWriter, r *http.Request) {
		respond(w, 200, map[string]bool{"wx": p.providers["wx"] != nil, "zfb": p.providers["zfb"] != nil})
	})
	m.HandleFunc("POST /api/pay/create", p.create)
	m.HandleFunc("POST /api/pay/status", p.status)
	p.alipayRoutes(m)
	p.weixinRoutes(m)
}

func respond(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func readInput(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 2048)
	data, err := io.ReadAll(r.Body)
	if err != nil || r.Header.Get("Content-Type") != "application/json" || json.Unmarshal(data, v) != nil {
		respond(w, 400, map[string]string{"error": "请求参数无效"})
		return false
	}
	return true
}

func randomKey() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b[:])
}

// Only the originating browser has the token. The payment platform sees the order ID.
func orderID(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:16])
}

var validID = regexp.MustCompile("^[0-9a-f]{32}$")

func (p *payments) save(o *order) error {
	if err := os.MkdirAll(p.dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(p.dir, ".pending-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(o)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), filepath.Join(p.dir, o.ID+".json"))
}

func (p *payments) read(id string) (order, error) {
	var o order
	if !validID.MatchString(id) {
		return o, errors.New("invalid id")
	}
	data, err := os.ReadFile(filepath.Join(p.dir, id+".json"))
	if err != nil {
		return o, err
	}
	if json.Unmarshal(data, &o) != nil || o.ID != id {
		return o, errors.New("invalid order")
	}
	return o, nil
}

func (p *payments) create(w http.ResponseWriter, r *http.Request) {
	var in struct {
		DB       string `json:"db_name"`
		Type     string `json:"acc_type"`
		Platform string `json:"platform"`
		Mobile   bool   `json:"mobile"`
		Name     string `json:"name"`
		Price    string `json:"price"`
	}
	if !readInput(w, r, &in) {
		return
	}
	g := p.providers[in.Platform]
	if g == nil {
		respond(w, 503, map[string]string{"error": "该支付方式暂不可用"})
		return
	}
	groups, err := readCatalog()
	if err != nil {
		respond(w, 500, map[string]string{"error": "读取软件目录失败"})
		return
	}
	var o order
	for _, group := range []string{"core", "assistance"} {
		for _, app := range groups[group] {
			if app.DB == "" || app.DB != in.DB || app.Name != in.Name {
				continue
			}
			item, ok := app.Items[in.Type]
			if ok && item.Type == in.Type && item.Type != "" {
				o = order{DB: app.DB, Name: app.Name, Type: item.Type, Price: cents(item.Price), Platform: in.Platform, Status: "pending", Created: time.Now()}
			}
		}
	}
	if o.Price <= 0 || o.Price != cents(in.Price) {
		respond(w, 400, map[string]string{"error": "软件或套餐已变更，请刷新页面"})
		return
	}
	token := randomKey()
	o.ID = orderID(token)
	if err = p.save(&o); err != nil {
		respond(w, 500, map[string]string{"error": "订单保存失败"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	pay, err := g.start(ctx, o, r.RemoteAddr, in.Mobile)
	if err != nil {
		var reason checkoutError
		if !errors.As(err, &reason) {
			reason = "支付渠道下单失败，请稍后重试或联系客服"
		}
		log.Printf("支付渠道 %s 下单失败 [%T] %s", o.Platform, err, reason)
		respond(w, 502, map[string]string{"error": reason.Error()})
		return
	}
	respond(w, 201, map[string]any{"token": token, "name": o.Name, "amount": o.amount(), "platform": o.Platform, "url": pay.URL, "qr": pay.QR})
}

type accountResponse struct {
	Success *bool
	Code    string
	Order   *struct {
		order
		Channel string `json:"platform"`
		Amount  string `json:"amount"`
		Seller  string `json:"seller_trade_no"`
		Refund  int    `json:"refund"`
	}
	AccountInfo *struct {
		OriginalType int `json:"ori_type"`
	}
}

func (p *payments) account(ctx context.Context, path string, params map[string]string) (accountResponse, error) {
	var result accountResponse
	body, err := json.Marshal(params)
	if err != nil {
		return result, err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", p.accountHost+path, bytes.NewReader(body))
	if err != nil {
		return result, err
	}
	req.Header.Set("Content-Type", "application/json")
	if err := signAccountRequest(req, p.accountSignKey, time.Now().UTC()); err != nil {
		return result, err
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return result, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return result, fmt.Errorf("account HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 65537))
	if err != nil {
		return result, err
	}
	if len(data) > 65536 || json.Unmarshal(data, &result) != nil || result.Success == nil {
		return result, errors.New("账号系统响应无效")
	}
	return result, nil
}

// A timeout may happen after the account service committed. Check before replaying.
func (p *payments) issue(ctx context.Context, o *order, retry bool) error {
	if retry {
		existing, err := p.account(ctx, "/query/order", map[string]string{"app_id": o.ID, "db_name": o.DB})
		if err != nil {
			return err
		}
		if *existing.Success {
			prev := existing.Order
			if prev == nil || prev.ID != o.ID || prev.DB != o.DB || prev.Trade != o.Trade ||
				(prev.Platform != o.Platform && prev.Channel != o.Platform) ||
				prev.Refund != 0 || prev.Seller != o.ID || cents(prev.Amount) != o.Price ||
				existing.AccountInfo == nil || strconv.Itoa(existing.AccountInfo.OriginalType) != o.Type {
				return errors.New("订单信息不匹配")
			}
			o.Status = "issued"
			return p.save(o)
		}
		// Older account servers also return Success=false on database errors.
		if existing.Code != "ORDER_NOT_FOUND" || existing.Order != nil || existing.AccountInfo != nil {
			return errors.New("查单未确认订单和卡密均不存在，暂停补发")
		}
	}
	result, err := p.account(ctx, "/create/order", map[string]string{
		"db_name": o.DB, "app_id": o.ID, "amount": o.amount(), "acc_type": o.Type, "agent_id": "",
		"platform": o.Platform, "plat_form": o.Platform, "plat_trade_no": o.Trade, "seller_trade_no": o.ID,
	})
	if err != nil {
		return err
	}
	if !*result.Success {
		return errors.New("账号系统未确认发卡")
	}
	o.Status = "issued"
	return p.save(o)
}

func (p *payments) settle(ctx context.Context, platform string, n notice) error {
	if !validID.MatchString(n.ID) || n.Trade == "" {
		return errors.New("支付凭证缺失")
	}
	_, err := p.fulfill(ctx, n.ID, platform, &n)
	return err
}

// A browser can retry delivery of a verified payment, but only a signed
// notification can move an order from pending to paid.
func (p *payments) fulfill(ctx context.Context, id, platform string, n *notice) (order, error) {
	bucket, _ := strconv.ParseUint(id[:2], 16, 8)
	lock := &p.locks[bucket]
	lock.Lock()
	defer lock.Unlock()
	o, err := p.read(id)
	if err != nil {
		return o, err
	}
	if n == nil {
		if o.Status != "paid" || time.Since(o.LastIssue) < time.Minute {
			return o, nil
		}
	} else {
		if o.Platform != platform || o.Price <= 0 || o.Price != n.Cents {
			return o, errors.New("订单与支付凭证不符")
		}
		if o.Trade != "" && o.Trade != n.Trade {
			return o, errors.New("平台流水号不一致")
		}
		if o.Status == "issued" {
			return o, nil
		}
		o.Trade = n.Trade
	}
	retry := o.Status == "paid"
	o.Status = "paid"
	o.LastIssue = time.Now()
	if err := p.save(&o); err != nil {
		return o, err
	}
	if err := p.issue(ctx, &o, retry); err != nil {
		o.Status = "paid"
		return o, err
	}
	return o, nil
}

func (p *payments) status(w http.ResponseWriter, r *http.Request) {
	var in struct{ Token string }
	if !readInput(w, r, &in) {
		return
	}
	if !validID.MatchString(in.Token) {
		http.NotFound(w, r)
		return
	}
	o, err := p.read(orderID(in.Token))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if o.Status == "paid" && time.Since(o.LastIssue) > time.Minute {
		if updated, err := p.fulfill(r.Context(), o.ID, o.Platform, nil); err == nil {
			o = updated
		} else {
			log.Printf("账号系统补发失败 [%T]", err)
		}
	}
	res := map[string]string{"status": o.Status, "name": o.Name, "amount": o.amount(), "platform": o.Platform}
	if o.Status == "issued" {
		res["code"] = o.ID
	}
	respond(w, 200, res)
}

func (p *payments) notify(platform string, reply func(http.ResponseWriter, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
		var err error
		if g := p.providers[platform]; g != nil {
			var n notice
			n, err = g.verify(r)
			if err == nil {
				err = p.settle(r.Context(), platform, n)
			}
		} else {
			err = errors.New("支付渠道未配置")
		}
		if err != nil {
			log.Printf("%s 支付通知处理失败 [%T]", platform, err)
		}

		reply(w, err)
	}
}
