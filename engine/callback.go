package engine

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"regexp"
	"time"
)

var mobile = regexp.MustCompile(`^1[3-9][0-9]{9}$`)

func callback(w http.ResponseWriter, r *http.Request) {
	var lead struct {
		Phone     string    `json:"phone"`
		Topic     string    `json:"topic"`
		CreatedAt time.Time `json:"created_at"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 2048)
	if r.Header.Get("Content-Type") != "application/json" || json.NewDecoder(r.Body).Decode(&lead) != nil ||
		!mobile.MatchString(lead.Phone) || len(lead.Topic) > 300 {
		http.Error(w, "请检查手机号和咨询内容", http.StatusBadRequest)
		return
	}
	lead.CreatedAt = time.Now()
	file, err := os.OpenFile("callbacks.jsonl", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err == nil {
		err = json.NewEncoder(file).Encode(lead)
		if closeErr := file.Close(); err == nil {
			err = closeErr
		}
	}
	if err != nil {
		log.Printf("保存回访记录失败: %v", err)
		http.Error(w, "暂时无法保存，请稍后重试", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
}
