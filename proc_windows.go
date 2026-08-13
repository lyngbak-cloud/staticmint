//go:build windows

package main

import "os/exec"

func setProcGroup(cmd *exec.Cmd) {}

func killProcGroup(cmd *exec.Cmd) {
	cmd.Process.Kill()
}
