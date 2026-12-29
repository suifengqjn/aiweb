package engine

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

const testAccountKey = "0123456789abcdef"

func checkAccountAuth(t *testing.T, r *http.Request) {
	t.Helper()
	key, err := hex.DecodeString(r.Header.Get("X-API-KEY"))
	if err != nil || len(key) != md5.Size {
		t.Error("missing or invalid X-API-KEY")
	}
	data, err := hex.DecodeString(r.URL.Query().Get("sign"))
	if err != nil || len(data) <= aes.BlockSize {
		t.Error("invalid account signature")
		return
	}
	block, err := aes.NewCipher([]byte(testAccountKey))
	if err != nil {
		t.Error(err)
		return
	}
	iv, body := data[:aes.BlockSize], data[aes.BlockSize:]
	cipher.NewOFB(block, iv).XORKeyStream(body, body)
	sec, err := strconv.ParseInt(string(body), 10, 64)
	if err != nil || time.Since(time.Unix(sec, 0)).Abs() > 5*time.Second {
		t.Error("signature must contain current Unix seconds")
	}
}

func TestAccountSignature(t *testing.T) {
	now := time.Now()
	var prev string
	for i := 0; i < 2; i++ {
		r := httptest.NewRequest(http.MethodPost, "/create/order", nil)
		if err := signAccountRequest(r, testAccountKey, now); err != nil {
			t.Fatal(err)
		}
		checkAccountAuth(t, r)
		if r.URL.Query().Get("sign") == prev {
			t.Fatal("reused signature for same-second request")
		}
		prev = r.URL.Query().Get("sign")
		expected := fmt.Sprintf("%x", md5.Sum([]byte(strconv.FormatInt(now.UnixNano(), 10))))
		if r.Header.Get("X-API-KEY") != expected {
			t.Fatal("unexpected X-API-KEY")
		}
	}
}
