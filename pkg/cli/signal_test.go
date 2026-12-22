// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package cli_test

import (
	"bytes"
	stderrors "errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

var (
	buildOnce sync.Once
	builtBin  string
	errBuild  error
)

func cliBinary(t *testing.T) string {
	t.Helper()
	buildOnce.Do(func() {
		dir, err := os.MkdirTemp("", "distill-signal-bin-*")
		if err != nil {
			errBuild = err
			return
		}
		builtBin = filepath.Join(dir, "distill")
		cmd := exec.Command("go", "build", "-o", builtBin, "github.com/bborbe/distill")
		out, err := cmd.CombinedOutput()
		if err != nil {
			errBuild = fmt.Errorf("go build: %v\n%s", err, out)
		}
	})
	if errBuild != nil {
		t.Fatalf("build distill binary: %v", errBuild)
	}
	return builtBin
}

type signalRun struct {
	exitCode int
	elapsed  time.Duration
	stdout   string
	stderr   string
}

// runUntilSignal starts the binary with stdin left open, waits for it to reach
// its blocking state, confirms it is still running, sends sig and waits for
// exit. A process that already exited before the signal is a test failure.
func runUntilSignal(t *testing.T, sig syscall.Signal, env []string, args ...string) signalRun {
	t.Helper()
	cmd := exec.Command(cliBinary(t), args...)
	cmd.Env = env
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatalf("stdin pipe: %v", err)
	}
	defer func() { _ = stdin.Close() }()
	if err := cmd.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	time.Sleep(time.Second)
	select {
	case err := <-done:
		t.Fatalf(
			"process exited before signal (%v):\nstdout: %s\nstderr: %s",
			err,
			stdout.String(),
			stderr.String(),
		)
	default:
	}

	if err := cmd.Process.Signal(sig); err != nil {
		t.Fatalf("send %s: %v", sig, err)
	}
	start := time.Now()
	select {
	case err := <-done:
		elapsed := time.Since(start)
		code := 0
		if err != nil {
			var exitErr *exec.ExitError
			if !stderrors.As(err, &exitErr) {
				t.Fatalf("wait: %v", err)
			}
			code = exitErr.ExitCode()
		}
		return signalRun{
			exitCode: code,
			elapsed:  elapsed,
			stdout:   stdout.String(),
			stderr:   stderr.String(),
		}
	case <-time.After(5 * time.Second):
		_ = cmd.Process.Kill()
		t.Fatalf(
			"process still running 5s after %s:\nstdout: %s\nstderr: %s",
			sig,
			stdout.String(),
			stderr.String(),
		)
		return signalRun{}
	}
}

func signalEnv(overrides map[string]string) []string {
	env := make([]string, 0, len(os.Environ())+len(overrides))
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if _, ok := overrides[name]; ok {
			continue
		}
		env = append(env, kv)
	}
	for name, value := range overrides {
		env = append(env, name+"="+value)
	}
	return env
}

func killPidFile(pidFile string) {
	data, err := os.ReadFile(pidFile)
	if err != nil {
		return
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil || pid <= 0 {
		return
	}
	_ = syscall.Kill(pid, syscall.SIGKILL)
}

// setupFakeClaude writes a claude stub that spawns a grandchild holding the
// stdout pipe open, and returns the source dir, output path, fake bin dir and
// the grandchild pid file.
func setupFakeClaude(t *testing.T) (string, string, string, string) {
	t.Helper()
	tmp := t.TempDir()
	src := filepath.Join(tmp, "sources")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatalf("create source dir: %v", err)
	}
	rule := "---\ndistill:\n  section: Git\n  id: a\n---\nbody A\n"
	if err := os.WriteFile(filepath.Join(src, "a.md"), []byte(rule), 0o644); err != nil {
		t.Fatalf("write rule: %v", err)
	}
	fakeBin := filepath.Join(tmp, "bin")
	if err := os.MkdirAll(fakeBin, 0o755); err != nil {
		t.Fatalf("create fake bin dir: %v", err)
	}
	pidFile := filepath.Join(tmp, "grandchild.pid")
	script := "#!/bin/sh\nsleep 30 &\necho $! > \"$FAKE_CLAUDE_PIDFILE\"\nwait\n"
	if err := os.WriteFile(filepath.Join(fakeBin, "claude"), []byte(script), 0o755); err != nil {
		t.Fatalf("write claude stub: %v", err)
	}
	return src, filepath.Join(tmp, "out.md"), fakeBin, pidFile
}

func TestGrandchildHoldingStdoutStopsOnSignal(t *testing.T) {
	for _, sig := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM} {
		t.Run(sig.String(), func(t *testing.T) {
			src, out, fakeBin, pidFile := setupFakeClaude(t)
			defer killPidFile(pidFile)
			env := signalEnv(map[string]string{
				"PATH":                fakeBin + string(os.PathListSeparator) + os.Getenv("PATH"),
				"FAKE_CLAUDE_PIDFILE": pidFile,
			})
			result := runUntilSignal(t, sig, env, "--source", src, "--output", out, "--no-cache")
			if result.exitCode == 0 {
				t.Errorf(
					"exit status = 0 after %s, want non-zero\nstdout: %s\nstderr: %s",
					sig,
					result.stdout,
					result.stderr,
				)
			}
			if result.elapsed >= time.Second {
				t.Errorf("exit took %v after %s, want under 1s", result.elapsed, sig)
			}
		})
	}
}
