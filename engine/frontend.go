package engine

import (
	"os"
	"os/exec"
	"path/filepath"
)

// Prebuilt deployments only need front/dist, apps and images alongside the binary.
func prepareFront() error {
	dist, err := os.Stat("front/dist/index.html")
	if err == nil {
		stale := false
		for _, pattern := range []string{"front/src/*", "front/index.html", "front/package*.json", "front/vite.config.js"} {
			files, _ := filepath.Glob(pattern)
			for _, file := range files {
				if info, err := os.Stat(file); err == nil && info.ModTime().After(dist.ModTime()) {
					stale = true
				}
			}
		}
		if !stale {
			return nil
		}
	}
	npm := func(args ...string) error {
		cmd := exec.Command("npm", args...)
		cmd.Dir = "front"
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		return cmd.Run()
	}
	if _, err := os.Stat("front/node_modules/vite/package.json"); os.IsNotExist(err) {
		if err := npm("ci", "--no-audit", "--no-fund"); err != nil {
			return err
		}
	}
	return npm("run", "build")
}
