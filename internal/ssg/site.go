package ssg

import (
	"log"
	"path/filepath"
	"time"
)

type Site struct {
	Config
	Options
	Root     string
	Pages    []*Page
	OutDir   string
	Rendered uint // number of pages rendered
	Year     int
}

type Options struct {
	Minify bool
}

func Build(root string, opts Options) (*Site, error) {
	log.Printf("building root %s\n", root)
	cfg, err := loadConfig(root)
	if err != nil {
		return nil, err
	}
	// TODO: pass in `content` dir separately
	pages, err := loadPages(filepath.Join(root, "content"))
	if err != nil {
		return nil, err
	}
	site := &Site{
		Config:  cfg,
		Options: opts,
		Root:    root,
		Pages:   pages,
		// TODO: pass in `out` dir separately
		OutDir: filepath.Join(root, "public"),
		Year:   time.Now().Year(),
	}
	if err := site.render(); err != nil {
		return nil, err
	}
	return site, nil
}
