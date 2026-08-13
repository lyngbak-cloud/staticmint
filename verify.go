package main

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

func verify(cfg config, rep *report) {
	fmt.Println("Verifying internal references ...")
	pages := map[string]bool{}
	assets := map[string]bool{}
	for _, f := range allHTMLFiles(cfg.out) {
		for _, r := range localRefs(f) {
			if path.Ext(r) != "" {
				assets[r] = true
			} else {
				pages[r] = true
			}
		}
	}
	for p := range pages {
		t := strings.Trim(p, "/")
		f := filepath.Join(cfg.out, "index.html")
		if t != "" {
			f = filepath.Join(cfg.out, filepath.FromSlash(t), "index.html")
		}
		if _, err := os.Stat(f); err != nil {
			rep.missingPages = append(rep.missingPages, p)
		}
	}
	for a := range assets {
		f := filepath.Join(cfg.out, filepath.FromSlash(strings.TrimPrefix(a, "/")))
		if _, err := os.Stat(f); err != nil {
			rep.missingAssets = append(rep.missingAssets, a)
		}
	}
	sort.Strings(rep.missingPages)
	sort.Strings(rep.missingAssets)
}

func countByName(root, name string) int {
	n := 0
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && d.Name() == name {
			n++
		}
		return nil
	})
	return n
}

func dirSizeMB(root string) int64 {
	var size int64
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if info, ierr := d.Info(); ierr == nil {
				size += info.Size()
			}
		}
		return nil
	})
	return size / (1 << 20)
}

func printList(label string, items []string, cap int) {
	fmt.Printf("%s: %d\n", label, len(items))
	for i, it := range items {
		if i >= cap {
			fmt.Printf("  ... and %d more\n", len(items)-cap)
			break
		}
		fmt.Printf("  - %s\n", it)
	}
}

func printSummary(cfg config, rep *report) bool {
	fmt.Println()
	fmt.Println("==================== summary ====================")
	fmt.Printf("pages exported : %d\n", countByName(cfg.out, "index.html"))
	if cfg.rsc {
		fmt.Printf("rsc payloads   : %d\n", countByName(cfg.out, "index.rsc"))
		if len(rep.rscMissing) > 0 {
			fmt.Printf("rsc misses     : %d (those pages fall back to full page loads)\n", len(rep.rscMissing))
		}
	}
	fmt.Printf("total size     : %d MB\n", dirSizeMB(cfg.out))
	if n := len(rep.failed) + len(rep.assetFailed); n > 0 {
		printList("FETCH FAILURES", append(append([]string{}, rep.failed...), rep.assetFailed...), 20)
	} else {
		fmt.Println("fetch failures : 0")
	}
	if len(rep.missingPages) > 0 {
		printList("missing pages referenced in HTML", rep.missingPages, 20)
	} else {
		fmt.Println("missing pages  : 0")
	}
	if len(rep.missingAssets) > 0 {
		printList("missing assets referenced in HTML", rep.missingAssets, 20)
	} else {
		fmt.Println("missing assets : 0")
	}
	fmt.Println("=================================================")
	return len(rep.failed) == 0 && len(rep.assetFailed) == 0
}
