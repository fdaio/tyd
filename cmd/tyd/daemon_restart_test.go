package main

import (
	"crypto/ed25519"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"tyd/internal/auth"
	"tyd/internal/controlpanel"
	"tyd/internal/live"
	"tyd/internal/policy"
)

// startTestDaemon runs `tyd up` in its own process and returns once the first
// trust sync has run. The returned function stops it the way `tyd down` does,
// which leaves its live-agents running.
func startTestDaemon(t *testing.T, opts options) (stop func()) {
	t.Helper()
	// The first trust sync of a daemon creates a missing policy file, so
	// removing it here makes its return the signal that the sync ran.
	policyPath := policy.PathFor(opts.peers)
	if err := os.Remove(policyPath); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	logPath := filepath.Join(t.TempDir(), "daemon.log")
	logf, err := os.Create(logPath)
	if err != nil {
		t.Fatal(err)
	}
	defer logf.Close()
	cmd := exec.Command(os.Args[0], daemonArgs(opts)...)
	cmd.Env = append(os.Environ(), testDaemonEnv+"=1")
	cmd.Stdout = logf
	cmd.Stderr = logf
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	stopped := false
	stop = func() {
		if stopped {
			return
		}
		stopped = true
		_ = cmd.Process.Signal(syscall.SIGTERM)
		kill := time.AfterFunc(10*time.Second, func() { _ = cmd.Process.Kill() })
		defer kill.Stop()
		_ = cmd.Wait()
	}
	t.Cleanup(stop)

	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(policyPath); err == nil && localDaemonReady(opts.socket) {
			return stop
		}
		time.Sleep(20 * time.Millisecond)
	}
	stop()
	out, _ := os.ReadFile(logPath)
	t.Fatalf("daemon did not finish its first trust sync:\n%s", out)
	return nil
}

// A daemon that restarts with a live session re-adopts it and re-grants its
// owner, which is usually this host's own key. The trust sync that follows
// must not treat that key as an unlisted peer: every local command would then
// fail with "untrusted public key".
func TestLocalCommandsWorkAfterDaemonRestartWithLiveSession(t *testing.T) {
	// Short, because the live-agent socket path has to fit in AF_UNIX.
	home, err := os.MkdirTemp("/tmp", "tydrs")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(home) })
	t.Setenv("HOME", home)
	t.Setenv("SHELL", "/bin/sh")

	_, priv, err := auth.Generate()
	if err != nil {
		t.Fatal(err)
	}
	// Only a registered daemon runs the trust sync.
	cp := startRestartableCP(t, false)
	daemonID := "0123456789abcdef"
	opts, _, _ := registeredDaemon(t, cp.srv.URL, daemonID, priv)
	pub := priv.Public().(ed25519.PublicKey)
	if _, err := cp.service().Restore(controlpanel.RestoreRequest{
		ID:           daemonID,
		PublicKey:    auth.EncodePublic(pub),
		ApprovalMode: controlpanel.DefaultApproval,
	}); err != nil {
		t.Fatal(err)
	}
	if err := auth.WriteBootstrapTrust(opts.trust, "local", pub); err != nil {
		t.Fatal(err)
	}
	opts.socket = filepath.Join(home, "tyd.sock")
	opts.live = filepath.Join(home, "live")
	opts.recent = filepath.Join(home, "recent.json")
	opts.aliases = filepath.Join(home, "aliases.json")
	opts.sessions = filepath.Join(home, "sessions.json")
	opts.listen = "off"
	opts.dataListen = "127.0.0.1:0"
	opts.relay = "off"

	// Registered before the daemons so it runs after they stop. It does not go
	// through the daemon, which refuses this key when the test fails.
	t.Cleanup(func() {
		dirs, _ := live.ListDirs(opts.live)
		for _, dir := range dirs {
			_ = live.RequestClose(dir)
		}
	})

	session := func(args ...string) string {
		t.Helper()
		o := opts
		o.cmd = "session"
		o.rest = args
		o.detach = args[0] == "create"
		var runErr error
		out := captureStdout(t, func() { runErr = run(o) })
		if runErr != nil {
			t.Fatalf("session %s: %v", args[0], runErr)
		}
		return out
	}
	// The quotes keep the marker out of the echo of the typed command.
	sendAndRead := func(id, marker string) {
		t.Helper()
		session("send", id, "echo "+marker[:1]+"''"+marker[1:]+`\n`)
		out := session("read", id, "--wait", "10s", "--until-match", marker)
		if !strings.Contains(out, marker) {
			t.Fatalf("read of %s is missing %q: %q", id, marker, out)
		}
	}

	stop := startTestDaemon(t, opts)
	before := strings.TrimSpace(session("create"))
	sendAndRead(before, "BEFORE_RESTART")
	stop()

	startTestDaemon(t, opts)
	after := strings.TrimSpace(session("create"))
	sendAndRead(after, "NEW_SESSION")
	sendAndRead(before, "RESTORED_SESSION")
}
