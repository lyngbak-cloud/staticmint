package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func collectRoutes(cfg config) ([]string, error) {
	set := map[string]bool{}

	navPath := filepath.Join(cfg.clientDir, "src", "_props", "generatedDocsNav.json")
	if data, err := os.ReadFile(navPath); err == nil {
		var nav any
		if json.Unmarshal(data, &nav) == nil {
			walkHrefs(nav, set)
		}
	} else {
		fmt.Fprintf(os.Stderr, "warning: %s not found, falling back to docs.json (OpenAPI endpoint pages may be missed)\n", navPath)
		if data, err := os.ReadFile(filepath.Join(cfg.docsDir, "docs.json")); err == nil {
			var docs any
			if json.Unmarshal(data, &docs) == nil {
				walkPages(docs, set)
			}
		}
	}

	absOut, _ := filepath.Abs(cfg.out)
	skipDirs := map[string]bool{"snippets": true, "node_modules": true}
	filepath.WalkDir(cfg.docsDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if p == cfg.docsDir {
				return nil
			}
			if abs, aerr := filepath.Abs(p); aerr == nil && abs == absOut {
				return filepath.SkipDir
			}
			if skipDirs[d.Name()] || strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(d.Name(), ".mdx") {
			if rel, rerr := filepath.Rel(cfg.docsDir, p); rerr == nil {
				set[strings.TrimSuffix(filepath.ToSlash(rel), ".mdx")] = true
			}
		}
		return nil
	})

	delete(set, "")
	delete(set, "index")
	routes := make([]string, 0, len(set))
	for r := range set {
		routes = append(routes, r)
	}
	sort.Strings(routes)
	return routes, nil
}

func walkHrefs(v any, set map[string]bool) {
	switch t := v.(type) {
	case map[string]any:
		if href, ok := t["href"].(string); ok && href != "" {
			set[strings.TrimPrefix(href, "/")] = true
		}
		for _, vv := range t {
			walkHrefs(vv, set)
		}
	case []any:
		for _, vv := range t {
			walkHrefs(vv, set)
		}
	}
}

func walkPages(v any, set map[string]bool) {
	switch t := v.(type) {
	case map[string]any:
		for _, vv := range t {
			walkPages(vv, set)
		}
	case []any:
		for _, vv := range t {
			if s, ok := vv.(string); ok {
				set[s] = true
			} else {
				walkPages(vv, set)
			}
		}
	}
}
