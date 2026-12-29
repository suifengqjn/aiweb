package engine

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
)

type Software struct {
	DB       string   `json:"db_name"`
	Name     string   `json:"app_name"`
	Index    int      `json:"index"`
	URL      string   `json:"url"`
	Video    string   `json:"video_url"`
	Download string   `json:"download_url"`
	Tips     []string `json:"tips"`
	Items    map[string]struct {
		Type        string `json:"acc_type"`
		Price       string `json:"price"`
		Description string `json:"desc"`
	} `json:"sub_items"`
}

func readCatalog() (map[string][]Software, error) {
	groups := make(map[string][]Software)
	for _, category := range []string{"core", "assistance", "free"} {
		apps := []Software{}
		files, err := filepath.Glob(filepath.Join("apps", category, "*.json"))
		if err != nil {
			return nil, err
		}
		for _, file := range files {
			var app Software
			data, err := os.ReadFile(file)
			if err == nil {
				err = json.Unmarshal(data, &app)
			}
			if err != nil || app.Name == "" {
				log.Printf("跳过无效软件配置 %s: %v", file, err)
				continue
			}
			apps = append(apps, app)
		}
		sort.SliceStable(apps, func(i, j int) bool { return apps[i].Index < apps[j].Index })
		groups[category] = apps
	}
	return groups, nil
}

func catalog(w http.ResponseWriter, r *http.Request) {
	groups, err := readCatalog()
	if err != nil {
		http.Error(w, "无法读取软件目录", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(groups)
}
