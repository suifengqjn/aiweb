package engine

import (
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"strconv"
	"strings"
)

type config struct {
	Port           string `json:"port"`
	Account        string `json:"account_host"`
	AccountSignKey string `json:"account_sign_key"`
	Server         string `json:"api_server_host"`
	Ali            struct {
		AppID   string `json:"app_id"`
		Public  string `json:"public_key"`
		Private string `json:"private_key"`
	} `json:"ali"`
	WX struct {
		AppID    string `json:"app_id"`
		Merchant string `json:"mch_id"`
		Key      string `json:"api_key"`
		Cert     string `json:"cert"`
	} `json:"weixin"`
}

func readConfig(path string) (config, error) {
	var c config
	data, err := os.ReadFile(path)
	if err != nil {
		return c, err
	}
	if json.Unmarshal(data, &c) != nil {
		return c, errors.New("支付配置 JSON 格式错误")
	}
	if len(c.AccountSignKey) != 16 {
		return c, errors.New("account_sign_key 必须是 16 字节的账号系统签名密钥")
	}
	port, err := strconv.Atoi(c.Port)
	if err != nil || port < 1 || port > 65535 {
		return c, errors.New("port 端口号无效")
	}
	c.Server = strings.TrimRight(c.Server, "/")
	c.Account = strings.TrimRight(c.Account, "/")
	for _, host := range []string{c.Server, c.Account} {
		u, err := url.Parse(host)
		if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "https" && u.Scheme != "http") {
			return c, errors.New("支付服务地址配置无效")
		}
	}
	return c, nil
}
