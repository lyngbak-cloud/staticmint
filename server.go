package main

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

type mintServer struct {
	cmd     *exec.Cmd
	logPath string
}

func startMint(cfg config) (*mintServer, error) {
	logFile, err := os.CreateTemp("", "mint-dev-*.log")
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(cfg.mintBin, "dev", "--no-open")
	cmd.Dir = cfg.docsDir
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	setProcGroup(cmd)
	fmt.Printf("Starting %s dev ...\n", cfg.mintBin)
	if err := cmd.Start(); err != nil {
		logFile.Close()
		return nil, fmt.Errorf("starting %s dev: %w", cfg.mintBin, err)
	}
	logFile.Close()
	return &mintServer{cmd: cmd, logPath: logFile.Name()}, nil
}

func (s *mintServer) stop() {
	if s == nil || s.cmd == nil || s.cmd.Process == nil {
		return
	}
	killProcGroup(s.cmd)
	s.cmd.Wait()
	os.Remove(s.logPath)
}

func (s *mintServer) logTail() string {
	if s == nil {
		return ""
	}
	b, err := os.ReadFile(s.logPath)
	if err != nil {
		return ""
	}
	lines := strings.Split(string(b), "\n")
	if len(lines) > 40 {
		lines = lines[len(lines)-40:]
	}
	return strings.Join(lines, "\n")
}

func waitReady(cfg config, srv *mintServer) error {
	fmt.Printf("Waiting for %s ...\n", cfg.base)
	client := &http.Client{Timeout: 3 * time.Second}
	for i := 0; i < cfg.waitTries; i++ {
		resp, err := client.Get(cfg.base + "/")
		if err == nil {
			resp.Body.Close()
			return nil
		}
		time.Sleep(2 * time.Second)
	}
	msg := fmt.Sprintf("dev server not reachable at %s", cfg.base)
	if tail := srv.logTail(); tail != "" {
		msg += "\n" + tail
	}
	return fmt.Errorf("%s", msg)
}
