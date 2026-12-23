package ssg

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type templateData struct {
	Site  *Site
	Page  *Page
	Posts []*Page
}

var templateFuncs = template.FuncMap{
	"formatDate": func(t time.Time) string {
		if t.IsZero() {
			return ""
		}
		return t.Format("Jan 2, 2006")
	},
}

func (site *Site) render() error {
	log.Println("starting rendering")
	// Clear output directory
	if err := os.RemoveAll(site.OutDir); err != nil {
		return err
	}
	// Make output directory
	if err := os.MkdirAll(site.OutDir, 0o755); err != nil {
		return err
	}
	// TODO: pass `static` asset path
	if err := copyDir(filepath.Join(site.Root, "static"), site.OutDir); err != nil {
		return fmt.Errorf("copy static: %w", err)
	}
	// TODO: pass `layouts` path
	layoutsDir := filepath.Join(site.Root, "layouts")
	baseSrc, err := os.ReadFile(filepath.Join(layoutsDir, "base.html"))
	if err != nil {
		return fmt.Errorf("read base layout: %w", err)
	}
	// TODO: ??
	partials, err := loadPartials(filepath.Join(layoutsDir, "partials"))
	if err != nil {
		return err
	}
	sorted := make([]*Page, len(site.Pages))
	copy(sorted, site.Pages)
	sort.SliceStable(sorted, func(i int, j int) bool {
		return sorted[i].Date.After(sorted[j].Date)
	})
	var posts []*Page
	for _, p := range sorted {
		// TODO: drafts?
		if p.URL == "/" || p.URL == "/404.html" {
			continue
		}
		posts = append(posts, p)
	}
	for _, p := range site.Pages {
		// TODO: drafts?
		layoutName := p.Layout
		if layoutName == "" {
			layoutName = "page" // TODO: default layout name??
		}
		layoutSrc, err := os.ReadFile(filepath.Join(layoutsDir, layoutName+".html"))
		if err != nil {
			return fmt.Errorf("read layout %q for %q: %w", layoutName, p.Title, err)
		}
		tmpl := template.New("base").Funcs(templateFuncs)
		if _, err := tmpl.Parse(string(baseSrc)); err != nil {
			return fmt.Errorf("parse base layout: %w", err)
		}
		for name, src := range partials {
			if _, err := tmpl.New(name).Parse(src); err != nil {
				return fmt.Errorf("parse partial %q: %w", name, err)
			}
		}
		if _, err := tmpl.New("layout").Parse(string(layoutSrc)); err != nil {
			return fmt.Errorf("parse layout %q; %w", layoutName, err)
		}
		data := templateData{Site: site, Page: p, Posts: posts}
		var buf bytes.Buffer
		if err := tmpl.ExecuteTemplate(&buf, "base", data); err != nil {
			return fmt.Errorf("render %s: %w", p.SrcPath, err)
		}
		outPath := filepath.Join(site.OutDir, filepath.FromSlash(p.OutPath))
		if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(outPath, buf.Bytes(), 0o644); err != nil {
			return err
		}
		site.Rendered++
	}
	if site.Minify {
		log.Println("minifying output")
		if err := minifyDir(site.OutDir); err != nil {
			return fmt.Errorf("minify: %w", err)
		}
	}
	return nil
}

func loadPartials(dir string) (map[string]string, error) {
	out := map[string]string{}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return out, nil
		}
		return nil, err
	}
	for _, e := range entries {
		log.Printf("loading partial %s\n", e.Name())
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".html") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		out[e.Name()] = string(data)
	}
	return out, nil
}

func copyDir(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if !info.IsDir() {
		return nil
	}
	log.Printf("copying directory %s to %s\n", src, dst)
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		log.Printf("copying %s to %s\n", p, target)
		return os.WriteFile(target, data, 0o644)
	})
}
