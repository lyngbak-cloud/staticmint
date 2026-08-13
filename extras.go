package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

func fetchSpecial(cfg config) {
	_ = fetchTo(cfg.base+"/__static_export_404__", filepath.Join(cfg.out, "404.html"), nil, false)
	_ = fetchTo(cfg.base+"/favicon.ico", filepath.Join(cfg.out, "favicon.ico"), nil, true)
}

func copyMDCompanions(cfg config, routes []string) {
	fmt.Println("Copying source MDX as .md companions ...")
	for _, route := range append([]string{"index"}, routes...) {
		if src := sourceFor(cfg, route); src != "" {
			dest := filepath.Join(cfg.out, filepath.FromSlash(route)+".md")
			os.MkdirAll(filepath.Dir(dest), 0o755)
			copyFile(src, dest)
		}
	}
}

func sourceFor(cfg config, route string) string {
	for _, ext := range []string{".mdx", ".md"} {
		p := filepath.Join(cfg.docsDir, filepath.FromSlash(route)+ext)
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p
		}
	}
	return ""
}

var (
	fmTitleRe = regexp.MustCompile(`(?m)^title:\s*["']?([^"'\n]+?)["']?\s*$`)
	fmDescRe  = regexp.MustCompile(`(?m)^description:\s*["']?([^"'\n]+?)["']?\s*$`)
)

func frontmatter(file string) (title, desc string) {
	b, err := os.ReadFile(file)
	if err != nil {
		return "", ""
	}
	s := string(b)
	if !strings.HasPrefix(s, "---\n") {
		return "", ""
	}
	end := strings.Index(s[4:], "\n---")
	if end < 0 {
		return "", ""
	}
	block := s[4 : 4+end]
	if m := fmTitleRe.FindStringSubmatch(block); m != nil {
		title = strings.TrimSpace(m[1])
	}
	if m := fmDescRe.FindStringSubmatch(block); m != nil {
		desc = strings.TrimSpace(m[1])
	}
	return title, desc
}

func writeLLMs(cfg config, routes []string) {
	if err := fetchTo(cfg.base+"/llms.txt", filepath.Join(cfg.out, "llms.txt"), nil, true); err == nil {
		_ = fetchTo(cfg.base+"/llms-full.txt", filepath.Join(cfg.out, "llms-full.txt"), nil, true)
		return
	}
	fmt.Println("Generating llms.txt + llms-full.txt from source MDX ...")
	name, desc := docsMeta(cfg)
	var list, full strings.Builder
	fmt.Fprintf(&list, "# %s\n\n> %s\n\n## Docs\n\n", name, desc)
	for _, route := range append([]string{"index"}, routes...) {
		src := sourceFor(cfg, route)
		if src == "" {
			continue
		}
		t, d := frontmatter(src)
		if t == "" {
			t = route
		}
		fmt.Fprintf(&list, "- [%s](%s/%s.md)", t, cfg.siteURL, route)
		if d != "" {
			fmt.Fprintf(&list, ": %s", d)
		}
		list.WriteString("\n")
		if b, err := os.ReadFile(src); err == nil {
			fmt.Fprintf(&full, "\n\n---\nurl: %s/%s\n---\n\n", cfg.siteURL, route)
			full.Write(b)
		}
	}
	os.WriteFile(filepath.Join(cfg.out, "llms.txt"), []byte(list.String()), 0o644)
	os.WriteFile(filepath.Join(cfg.out, "llms-full.txt"), []byte(full.String()), 0o644)
}

func docsMeta(cfg config) (string, string) {
	b, err := os.ReadFile(filepath.Join(cfg.docsDir, "docs.json"))
	if err != nil {
		return "Docs", ""
	}
	var d struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	json.Unmarshal(b, &d)
	if d.Name == "" {
		d.Name = "Docs"
	}
	return d.Name, d.Description
}

func writeRedirects(cfg config) {
	b, err := os.ReadFile(filepath.Join(cfg.docsDir, "docs.json"))
	if err != nil {
		return
	}
	var d struct {
		Redirects []struct {
			Source      string `json:"source"`
			Destination string `json:"destination"`
		} `json:"redirects"`
	}
	if json.Unmarshal(b, &d) != nil || len(d.Redirects) == 0 {
		return
	}
	fmt.Println("Materializing docs.json redirects ...")
	for _, r := range d.Redirects {
		src := strings.TrimPrefix(r.Source, "/")
		if src == "" {
			continue
		}
		if path.Ext(src) != "" {
			dest := filepath.Join(cfg.out, filepath.FromSlash(src))
			if _, err := os.Stat(dest); err == nil {
				continue
			}
			os.MkdirAll(filepath.Dir(dest), 0o755)
			os.WriteFile(dest, []byte(fmt.Sprintf("Moved to: %s%s\n", cfg.siteURL, r.Destination)), 0o644)
		} else {
			dest := filepath.Join(cfg.out, filepath.FromSlash(src), "index.html")
			os.MkdirAll(filepath.Dir(dest), 0o755)
			stub := fmt.Sprintf(`<!doctype html><html><head><meta charset="utf-8"><meta http-equiv="refresh" content="0;url=%s"><link rel="canonical" href="%s"><title>Redirecting</title></head><body><a href="%s">Moved here</a></body></html>`,
				r.Destination, r.Destination, r.Destination)
			os.WriteFile(dest, []byte(stub), 0o644)
		}
	}
}

func writeSitemapRobots(cfg config, routes []string) {
	fmt.Println("Generating sitemap.xml and robots.txt ...")
	today := time.Now().Format("2006-01-02")
	var sm strings.Builder
	sm.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<urlset xmlns=\"http://www.sitemaps.org/schemas/sitemap/0.9\">\n")
	fmt.Fprintf(&sm, "  <url><loc>%s</loc><lastmod>%s</lastmod><changefreq>weekly</changefreq><priority>1.0</priority></url>\n", cfg.siteURL, today)
	for _, r := range routes {
		fmt.Fprintf(&sm, "  <url><loc>%s/%s</loc><lastmod>%s</lastmod><changefreq>weekly</changefreq><priority>0.8</priority></url>\n", cfg.siteURL, r, today)
	}
	sm.WriteString("</urlset>\n")
	os.WriteFile(filepath.Join(cfg.out, "sitemap.xml"), []byte(sm.String()), 0o644)

	robots := fmt.Sprintf("User-agent: *\nAllow: /\n\nSitemap: %s/sitemap.xml\n", cfg.siteURL)
	if !cfg.allowIndexing {
		robots = "User-agent: *\nDisallow: /\n"
	}
	os.WriteFile(filepath.Join(cfg.out, "robots.txt"), []byte(robots), 0o644)
}
