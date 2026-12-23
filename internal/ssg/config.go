package ssg

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	Title       string
	Description string
	BaseUrl     string
	Author      string
}

func loadConfig(root string) (Config, error) {
	cfg := Config{Title: "mysite"}
	cfgPath := filepath.Join(root, "site.conf")
	log.Printf("loading site config %s\n", cfgPath)
	// TODO: pass `site.conf`
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		return cfg, err
	}
	for l, line := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = unquote(strings.TrimSpace(val))
		switch key {
		case "title":
			cfg.Title = val
		case "description":
			cfg.Description = val
		case "baseURL":
			cfg.BaseUrl = val
		case "author":
			cfg.Author = val
		default:
			return cfg, fmt.Errorf("unknown key %s (%s line %d)", key, cfgPath, l+1)
		}
	}
	return cfg, nil
}
