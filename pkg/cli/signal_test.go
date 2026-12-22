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
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var (
	signalBuildOnce sync.Once
	signalBinary    string
	errSignalBuild  error
)

func cliBinary() string {
	signalBuildOnce.Do(func() {
		dir, err := os.MkdirTemp("", "distill-signal-bin-*")
		if err != nil {
			errSignalBuild = err
			return
		}
		signalBinary = filepath.Join(dir, "distill")
		cmd := exec.Command("go", "build", "-o", signalBinary, "github.com/bborbe/distill")
		out, err := cmd.CombinedOutput()
		if err != nil {
			errSignalBuild = fmt.Errorf("go build: %v\n%s", err, out)
		}
	})
	Expect(errSignalBuild).NotTo(HaveOccurred())
	return signalBinary
}

type signalRun struct {
	exitCode int
	elapsed  time.Duration
	stdout   string
	stderr   string
}

// runUntilSignal starts the binary with stdin left open, waits for proveBlocked
// to confirm the child was spawned (never a bare sleep: a signal sent before
// the handler is installed kills the process by default and reads as a false
// pass), sends sig and waits for exit.
func runUntilSignal(
	sig syscall.Signal,
	env []string,
	proveBlocked func(),
	args ...string,
) signalRun {
	GinkgoHelper()
	cmd := exec.Command(cliBinary(), args...)
	cmd.Env = env
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	stdin, err := cmd.StdinPipe()
	Expect(err).NotTo(HaveOccurred())
	defer func() { _ = stdin.Close() }()
	Expect(cmd.Start()).To(Succeed())

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	proveBlocked()
	select {
	case waitErr := <-done:
		Fail(
			fmt.Sprintf(
				"process exited before signal (%v):\nstdout: %s\nstderr: %s",
				waitErr,
				stdout.String(),
				stderr.String(),
			),
		)
	default:
	}

	Expect(cmd.Process.Signal(sig)).To(Succeed())
	start := time.Now()
	select {
	case waitErr := <-done:
		elapsed := time.Since(start)
		code := 0
		if waitErr != nil {
			var exitErr *exec.ExitError
			if !stderrors.As(waitErr, &exitErr) {
				Fail(fmt.Sprintf("wait: %v", waitErr))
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
		Fail(
			fmt.Sprintf(
				"process still running 5s after %s:\nstdout: %s\nstderr: %s",
				sig,
				stdout.String(),
				stderr.String(),
			),
		)
		return signalRun{}
	}
}

// runSignalled retries when the process died from the default signal action
// (exit code -1, handler not installed yet) so that race can never pass and
// does not flake. reset runs before every attempt and clears the marker the
// proof function waits for, so a retry never reads the previous attempt's
// stale pid file.
func runSignalled(
	sig syscall.Signal, env []string, reset func(), proveBlocked func(), args ...string,
) signalRun {
	GinkgoHelper()
	var result signalRun
	for attempt := 0; attempt < 3; attempt++ {
		if reset != nil {
			reset()
		}
		result = runUntilSignal(sig, env, proveBlocked, args...)
		if result.exitCode != -1 {
			return result
		}
	}
	return result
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
// stdout pipe open and records its pid, and returns the source dir, output
// path, fake bin dir and the grandchild pid file.
func setupFakeClaude() (string, string, string, string) {
	GinkgoHelper()
	tmp, err := os.MkdirTemp("", "distill-signal-*")
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(func() { _ = os.RemoveAll(tmp) })
	src := filepath.Join(tmp, "sources")
	Expect(os.MkdirAll(src, 0o755)).To(Succeed())
	rule := "---\ndistill:\n  section: Git\n  id: a\n---\nbody A\n"
	Expect(os.WriteFile(filepath.Join(src, "a.md"), []byte(rule), 0o644)).To(Succeed())
	fakeBin := filepath.Join(tmp, "bin")
	Expect(os.MkdirAll(fakeBin, 0o755)).To(Succeed())
	pidFile := filepath.Join(tmp, "grandchild.pid")
	script := "#!/bin/sh\nsleep 30 &\necho $! > \"$FAKE_CLAUDE_PIDFILE\"\nwait\n"
	Expect(os.WriteFile(filepath.Join(fakeBin, "claude"), []byte(script), 0o755)).To(Succeed())
	return src, filepath.Join(tmp, "out.md"), fakeBin, pidFile
}

var _ = Describe("Signal handling", func() {
	DescribeTable("a grandchild holding stdout ends on signal with a non-zero status within 1s",
		func(sig syscall.Signal) {
			src, out, fakeBin, pidFile := setupFakeClaude()
			DeferCleanup(func() { killPidFile(pidFile) })
			env := signalEnv(map[string]string{
				"PATH":                fakeBin + string(os.PathListSeparator) + os.Getenv("PATH"),
				"FAKE_CLAUDE_PIDFILE": pidFile,
			})
			proveBlocked := func() {
				// The pid file appears once the fake claude child has spawned its
				// grandchild: the handler is installed and the pipe is held open.
				Eventually(func() string {
					data, err := os.ReadFile(pidFile)
					if err != nil {
						return ""
					}
					return strings.TrimSpace(string(data))
				}, 15*time.Second, 50*time.Millisecond).ShouldNot(BeEmpty())
			}
			reset := func() {
				killPidFile(pidFile)
				_ = os.Remove(pidFile)
			}
			result := runSignalled(
				sig,
				env,
				reset,
				proveBlocked,
				"--source",
				src,
				"--output",
				out,
				"--no-cache",
			)
			// Exit code -1 is a signal-killed process, not the fix's non-zero exit.
			Expect(
				result.exitCode,
			).To(BeNumerically(">", 0), "stdout: %s\nstderr: %s", result.stdout, result.stderr)
			Expect(result.elapsed).To(BeNumerically("<", time.Second))
		},
		Entry("SIGINT", syscall.SIGINT),
		Entry("SIGTERM", syscall.SIGTERM),
	)
})
