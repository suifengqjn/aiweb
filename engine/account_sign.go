package engine

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strconv"
	"time"
)

// The account service expects hex(IV || AES-OFB(Unix seconds)) on every request.
func signAccountRequest(req *http.Request, key string, now time.Time) error {
	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		return err
	}
	plain := []byte(strconv.FormatInt(now.Unix(), 10))
	data := make([]byte, aes.BlockSize+len(plain))
	iv := data[:aes.BlockSize]
	if _, err := rand.Read(iv); err != nil {
		return err
	}
	cipher.NewOFB(block, iv).XORKeyStream(data[aes.BlockSize:], plain)
	query := req.URL.Query()
	query.Set("sign", hex.EncodeToString(data))
	req.URL.RawQuery = query.Encode()

	// Match the legacy rate limiter's per-request key format.
	apiKey := md5.Sum([]byte(strconv.FormatInt(now.UnixNano(), 10)))
	req.Header.Set("X-API-KEY", hex.EncodeToString(apiKey[:]))
	return nil
}
