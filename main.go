package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const badgeCSS = "<style data-staticmint>div.fixed.z-999.touch-none.cursor-grab{display:none!important}</style>"

type config struct {
	base          string
	out           string
	siteURL       string
	docsDir       string
	clientDir     string
	mintBin       string
	injectHead    string
	startServer   bool
	copyMD        bool
	keepBadge     bool
	allowIndexing bool
	rsc           bool
	waitTries     int
	concurrency   int
}

type report struct {
	failed        []string
	rscMissing    []string
	assetFailed   []string
	missingPages  []string
	missingAssets []string
}

func main() {
	home, _ := os.UserHomeDir()
	var cfg config
	flag.StringVar(&cfg.base, "base", "http://127.0.0.1:3000", "mint dev server origin")
	flag.StringVar(&cfg.out, "out", "out", "output directory (deleted and recreated)")
	flag.StringVar(&cfg.siteURL, "site-url", "", "canonical site URL for sitemap.xml, robots.txt and llms.txt (required)")
	flag.StringVar(&cfg.docsDir, "docs", ".", "docs repo directory (where docs.json lives)")
	flag.StringVar(&cfg.clientDir, "client-dir", filepath.Join(home, ".mintlify", "mint", "apps", "client"), "mintlify client app directory")
	flag.StringVar(&cfg.mintBin, "mint-bin", "mint", "mint CLI binary")
	flag.StringVar(&cfg.injectHead, "inject-head", "", "extra HTML injected before </head> in every page")
	flag.BoolVar(&cfg.startServer, "start-server", false, "start \"mint dev\" and stop it when done")
	flag.BoolVar(&cfg.copyMD, "copy-md", true, "copy source .mdx files as <route>.md companions")
	flag.BoolVar(&cfg.keepBadge, "keep-preview-badge", false, "keep the floating Mintlify preview toolbar")
	flag.BoolVar(&cfg.allowIndexing, "allow-indexing", true, "robots.txt allows indexing")
	flag.BoolVar(&cfg.rsc, "rsc", true, "export RSC payloads for client-side navigation")
	flag.IntVar(&cfg.waitTries, "wait-tries", 60, "2s-interval readiness checks (raise in CI where the first run downloads the client)")
	flag.IntVar(&cfg.concurrency, "concurrency", 8, "parallel page fetches")
	flag.Parse()

	if cfg.siteURL == "" {
		fmt.Fprintln(os.Stderr, "error: -site-url is required (e.g. -site-url https://docs.example.com)")
		os.Exit(2)
	}
	cfg.siteURL = strings.TrimRight(cfg.siteURL, "/")

	ok, err := run(cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	if !ok {
		os.Exit(1)
	}
}

func run(cfg config) (bool, error) {
	var srv *mintServer
	if cfg.startServer {
		var err error
		srv, err = startMint(cfg)
		if err != nil {
			return false, err
		}
		defer srv.stop()
	}
	if err := waitReady(cfg, srv); err != nil {
		return false, err
	}

	routes, err := collectRoutes(cfg)
	if err != nil {
		return false, err
	}
	fmt.Printf("Exporting %d pages -> %s\n", len(routes)+1, cfg.out)

	if err := os.RemoveAll(cfg.out); err != nil {
		return false, err
	}
	if err := os.MkdirAll(cfg.out, 0o755); err != nil {
		return false, err
	}

	rep := &report{}
	crawl(cfg, routes, rep)
	fetchSpecial(cfg)
	if err := copyNextStatic(cfg); err != nil {
		return false, err
	}
	fetchAssets(cfg, rep)
	if cfg.copyMD {
		copyMDCompanions(cfg, routes)
	}
	writeLLMs(cfg, routes)
	writeRedirects(cfg)
	writeSitemapRobots(cfg, routes)
	injectHead(cfg)
	verify(cfg, rep)
	return printSummary(cfg, rep), nil
}
