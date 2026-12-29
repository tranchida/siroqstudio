package siroq

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// TestRunResult captures the outcome of running `siroq test` (and optional `node --test`).
type TestRunResult struct {
	Passed     bool    `json:"passed"`
	ExitCode   int     `json:"exitCode"`
	DurationMs float64 `json:"durationMs"`
	Command    string  `json:"command"`
	Output     string  `json:"output"`
	Error      string  `json:"error,omitempty"`
}

// FindBinary locates the `siroq` CLI binary via SIROQ_BIN, PATH, or sibling ../siroq/bin/siroq.
func FindBinary() string {
	if v := os.Getenv("SIROQ_BIN"); v != "" {
		if _, err := os.Stat(v); err == nil {
			return v
		}
	}
	if p, err := exec.LookPath("siroq"); err == nil {
		return p
	}
	// Check common local development sibling paths
	for _, cand := range []string{
		"../siroq/bin/siroq",
		filepath.Join(os.Getenv("HOME"), "dev/siroq/bin/siroq"),
		filepath.Join(os.Getenv("HOME"), "go/bin/siroq"),
	} {
		if _, err := os.Stat(cand); err == nil {
			if abs, err := filepath.Abs(cand); err == nil {
				return abs
			}
			return cand
		}
	}
	return ""
}

// RunTests executes `siroq test <dir>` with a 30s timeout and returns combined output.
func RunTests(ctx context.Context, dir string) TestRunResult {
	bin := FindBinary()
	if bin == "" {
		return TestRunResult{
			Passed:   false,
			ExitCode: -1,
			Error:    "siroq binary not found (set SIROQ_BIN or add siroq to PATH)",
		}
	}

	absDir, err := filepath.Abs(dir)
	if err != nil {
		absDir = dir
	}

	runCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	start := time.Now()
	cmd := exec.CommandContext(runCtx, bin, "test", absDir)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	err = cmd.Run()
	durMs := float64(time.Since(start).Microseconds()) / 1000.0

	res := TestRunResult{
		Passed:     err == nil,
		ExitCode:   0,
		DurationMs: durMs,
		Command:    fmt.Sprintf("%s test %s", filepath.Base(bin), absDir),
		Output:     out.String(),
	}
	if err != nil {
		res.Error = err.Error()
		if exitErr, ok := err.(*exec.ExitError); ok {
			res.ExitCode = exitErr.ExitCode()
		} else {
			res.ExitCode = -1
		}
	}
	return res
}
