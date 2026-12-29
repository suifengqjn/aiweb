package engine

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

// Run prepares the frontend and starts the HTTP service from the project root.
func Run() error {
	if err := prepareFront(); err != nil {
		return err
	}
	cfg, err := readConfig("conf/config.json")
	if err != nil {
		return err
	}
	mux := http.NewServeMux()
	payments := newPayments(cfg, "data/orders")
	payments.routes(mux)
	mux.HandleFunc("POST /api/callback", callback)
	mux.HandleFunc("GET /api/apps", catalog)
	mux.HandleFunc("GET /images/weixin.png", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "images/weixin.png")
	})
	mux.Handle("GET /", http.FileServer(http.Dir("front/dist")))
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":" + cfg.Port
	}
	fmt.Println("九届科技", addr)
	server := http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	return server.ListenAndServe()
}
