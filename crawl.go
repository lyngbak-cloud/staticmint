package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var httpClient = &http.Client{Timeout: 90 * time.Second}

func fetchTo(url, dest string, headers map[string]string, requireOK bool) error {
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Second)
		}
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return err
		}
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		resp, err := httpClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = err
			continue
		}
		if requireOK && resp.StatusCode != http.StatusOK {
			lastErr = fmt.Errorf("%s: HTTP %d", url, resp.StatusCode)
			if resp.StatusCode >= 400 && resp.StatusCode < 500 {
				break
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		return os.WriteFile(dest, body, 0o644)
	}
	return lastErr
}

func crawl(cfg config, routes []string, rep *report) {
	all := append([]string{""}, routes...)
	sem := make(chan struct{}, cfg.concurrency)
	var wg sync.WaitGroup
	var mu sync.Mutex
	for _, route := range all {
		route := route
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			url := cfg.base + "/" + route
			htmlDest := filepath.Join(cfg.out, filepath.FromSlash(route), "index.html")
			if err := fetchTo(url, htmlDest, nil, true); err != nil {
				mu.Lock()
				rep.failed = append(rep.failed, displayRoute(route))
				mu.Unlock()
				return
			}
			if cfg.rsc {
				rscDest := filepath.Join(cfg.out, filepath.FromSlash(route), "index.rsc")
				if err := fetchTo(url, rscDest, map[string]string{"RSC": "1"}, true); err != nil {
					mu.Lock()
					rep.rscMissing = append(rep.rscMissing, displayRoute(route))
					mu.Unlock()
				}
			}
		}()
	}
	wg.Wait()
}

func displayRoute(r string) string {
	if r == "" {
		return "/"
	}
	return r
}
