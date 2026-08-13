package main

import (
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/net/html"
)

func localRefs(file string) []string {
	f, err := os.Open(file)
	if err != nil {
		return nil
	}
	defer f.Close()
	doc, err := html.Parse(f)
	if err != nil {
		return nil
	}
	var raw []string
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			for _, a := range n.Attr {
				switch a.Key {
				case "href", "src":
					raw = append(raw, a.Val)
				case "srcset":
					for _, part := range strings.Split(a.Val, ",") {
						if fields := strings.Fields(strings.TrimSpace(part)); len(fields) > 0 {
							raw = append(raw, fields[0])
						}
					}
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)

	var refs []string
	for _, r := range raw {
		if !strings.HasPrefix(r, "/") || strings.HasPrefix(r, "//") {
			continue
		}
		if i := strings.IndexAny(r, "?#"); i >= 0 {
			r = r[:i]
		}
		if r == "" || r == "/" || strings.HasPrefix(r, "/_next/") {
			continue
		}
		refs = append(refs, r)
	}
	return refs
}

func allHTMLFiles(root string) []string {
	var files []string
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".html") {
			files = append(files, p)
		}
		return nil
	})
	return files
}

var selfGenerated = map[string]bool{
	"/llms.txt":      true,
	"/llms-full.txt": true,
	"/sitemap.xml":   true,
	"/robots.txt":    true,
}

func fetchAssets(cfg config, rep *report) {
	fmt.Println("Fetching referenced assets ...")
	seen := map[string]bool{}
	for _, f := range allHTMLFiles(cfg.out) {
		for _, r := range localRefs(f) {
			if path.Ext(r) == "" || strings.HasSuffix(r, ".md") || selfGenerated[r] {
				continue
			}
			seen[r] = true
		}
	}
	paths := make([]string, 0, len(seen))
	for p := range seen {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		dest := filepath.Join(cfg.out, filepath.FromSlash(strings.TrimPrefix(p, "/")))
		if _, err := os.Stat(dest); err == nil {
			continue
		}
		u := cfg.base + (&url.URL{Path: p}).EscapedPath()
		if err := fetchTo(u, dest, nil, true); err != nil {
			rep.assetFailed = append(rep.assetFailed, p)
		}
	}
}

func copyNextStatic(cfg config) error {
	fmt.Println("Copying _next/static ...")
	src := filepath.Join(cfg.clientDir, ".next", "static")
	dst := filepath.Join(cfg.out, "_next", "static")
	return copyDir(src, dst)
}

func copyDir(src, dst string) error {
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
		return copyFile(p, target)
	})
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}
