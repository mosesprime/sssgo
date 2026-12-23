package ssg

import (
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

type Page struct {
	Title       string
	Description string
	Date        time.Time
	Layout      string
	Params      map[string]string
	URL         string
	OutPath     string
	Content     template.HTML
	SrcPath     string
}

func loadPages(contentDir string) ([]*Page, error) {
	log.Printf("loading content directory %s\n", contentDir)
	var pages []*Page
	err := filepath.WalkDir(contentDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !strings.HasSuffix(strings.ToLower(d.Name()), ".md") {
			return nil
		}
		rel, err := filepath.Rel(contentDir, p)
		if err != nil {
			return err
		}
		log.Printf("loading content page %s\n", rel)
		rel = filepath.ToSlash(rel)
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		log.Printf("parsing front matter %s\n", rel)
		fm, body := parseFrontMatter(string(raw))
		page := &Page{
			Title:       fm.Title,
			Description: fm.Description,
			Layout:      fm.Layout,
			Params:      fm.Params,
			SrcPath:     p,
		}
		if fm.Date != "" {
			if t, err := parseDate(fm.Date); err == nil {
				page.Date = t
			}
		}
		page.Content = template.HTML(renderMarkdown(body))
		page.URL, page.OutPath = urlFor(rel)
		pages = append(pages, page)
		log.Printf("loaded content page %s", rel)
		return nil
	})
	log.Println("loaded content pages")
	return pages, err
}

func urlFor(rel string) (url string, outPath string) {
	noExt := strings.TrimSuffix(rel, path.Ext(rel))
	dir := path.Dir(noExt)
	base := path.Base(noExt)

	switch {
	case base == "index":
		if dir == "." {
			return "/", "index.html"
		}
		return "/" + dir + "/", dir + "/index.html"
	case base == "404":
		return "/404.html", "404.html"
	default:
		if dir == "." {
			return "/" + base + "/", base + "/index.html"
		}
		return "/" + dir + "/" + base + "/", dir + "/" + base + "/index.html"
	}
}

func parseDate(t string) (time.Time, error) {
	layouts := []string{
		"2006-01-02",
		time.RFC3339,
		"2006-01-02 15:04",
		"2006-01-02T15:04:05",
	}
	for _, l := range layouts {
		if t, err := time.Parse(l, t); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unrecognized date %q", t)
}
