package main

import (
	"bytes"
	"fmt"
	"os"
)

func injectHead(cfg config) {
	var inject string
	if !cfg.keepBadge {
		inject += badgeCSS
	}
	inject += cfg.injectHead
	if inject == "" {
		return
	}
	fmt.Println("Injecting head snippet ...")
	needle := []byte("</head>")
	replacement := []byte(inject + "</head>")
	for _, f := range allHTMLFiles(cfg.out) {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		nb := bytes.Replace(b, needle, replacement, 1)
		if !bytes.Equal(nb, b) {
			os.WriteFile(f, nb, 0o644)
		}
	}
}
