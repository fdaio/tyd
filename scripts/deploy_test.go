package scripts_test

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func deployScriptPath(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Join(wd, "deploy.sh")
}

func skipWindowsDeploy(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix shell only")
	}
}

func writeExecutable(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
}

// fakeTools provides docker and curl that log their arguments. curl answers
// the health checks with "ok" unless it is told to fail.
func fakeTools(t *testing.T) (dir, logPath string) {
	t.Helper()
	dir = t.TempDir()
	logPath = filepath.Join(dir, "calls.log")
	writeExecutable(t, filepath.Join(dir, "docker"), `#!/bin/sh
printf 'docker %s\n' "$*" >> "$FAKE_LOG"
case "$1" in
  compose)
    if [ "$2" = "version" ]; then exit 0; fi
    exit 0
    ;;
esac
exit 0
`)
	writeExecutable(t, filepath.Join(dir, "curl"), `#!/bin/sh
printf 'curl %s\n' "$*" >> "$FAKE_LOG"
out=""
prev=""
health=0
for a in "$@"; do
  if [ "$prev" = "-o" ]; then out="$a"; fi
  case "$a" in */healthz) health=1 ;; esac
  prev="$a"
done
if [ -n "$out" ]; then
  cp "$FAKE_ARCHIVE" "$out"
  exit 0
fi
if [ "$health" = 1 ]; then
  if [ "${FAKE_CURL_FAIL:-0}" = 1 ]; then exit 22; fi
  printf 'ok\n'
  exit 0
fi
exit 22
`)
	return dir, logPath
}

// sourceFixture is the minimum tree deploy.sh stages from a local checkout.
func sourceFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	files := []string{
		"docker-compose.yml",
		"Dockerfile.controlpanel",
		"Dockerfile.relay",
		"go.mod",
		"go.sum",
		"cmd/controlpanel/main.go",
		"cmd/relay/main.go",
		"scripts/install.sh",
	}
	for _, f := range files {
		p := filepath.Join(dir, f)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("fixture\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(dir, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".git", "HEAD"), []byte("ref: refs/heads/main\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("FROM_SOURCE=1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

type deployRun struct {
	env    []string
	cmd    *exec.Cmd
	stdout bytes.Buffer
	stderr bytes.Buffer
}

func runDeploy(t *testing.T, path, tmpDir, logPath string, extraEnv []string, args ...string) (string, string, error) {
	t.Helper()
	env := []string{
		"PATH=" + path + string(os.PathListSeparator) + os.Getenv("PATH"),
		"HOME=" + tmpDir,
		"TMPDIR=" + tmpDir,
		"FAKE_LOG=" + logPath,
		"TYD_DEPLOY_HEALTH_TIMEOUT=2",
	}
	env = append(env, extraEnv...)
	cmd := exec.Command("sh", append([]string{deployScriptPath(t)}, args...)...)
	cmd.Env = env
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	err := cmd.Run()
	return out.String(), errb.String(), err
}

func TestDeployScriptSyntaxAndHelp(t *testing.T) {
	skipWindowsDeploy(t)
	if out, err := exec.Command("sh", "-n", deployScriptPath(t)).CombinedOutput(); err != nil {
		t.Fatalf("sh -n: %v\n%s", err, out)
	}
	out, err := exec.Command("sh", deployScriptPath(t), "--help").CombinedOutput()
	if err != nil {
		t.Fatalf("--help: %v\n%s", err, out)
	}
	for _, want := range []string{
		"https://raw.githubusercontent.com/fdaio/tyd/main/scripts/deploy.sh",
		"--cp-url URL",
		"--relay-url URL",
		"--cp-port N",
		"--relay-port N",
		"--dir PATH",
		"--source PATH",
		"--ref REF",
	} {
		if !strings.Contains(string(out), want) {
			t.Errorf("help missing %q", want)
		}
	}
}

func TestDeployScriptOneShot(t *testing.T) {
	skipWindowsDeploy(t)
	fakeDir, logPath := fakeTools(t)
	src := sourceFixture(t)
	tmp := t.TempDir()
	deployDir := filepath.Join(tmp, "selfhost")
	ref := "https://cp.example.com"
	relayURL := "https://relay.example.com"

	stdout, stderr, err := runDeploy(t, fakeDir, tmp, logPath, nil,
		"--source", src, "--dir", deployDir,
		"--cp-url", ref, "--relay-url", relayURL,
		"--cp-port", "18080", "--relay-port", "19090")
	if err != nil {
		t.Fatalf("deploy: %v\nstdout:\n%s\nstderr:\n%s", err, stdout, stderr)
	}
	for _, want := range []string{
		"Control Panel ready: " + ref,
		"Relay ready:         " + relayURL,
		"tyd --platform " + ref + " register",
		"tyd up --platform " + ref + " --relay " + relayURL,
		"tyd --platform " + ref + " --relay " + relayURL + " accept TOKEN --as laptop",
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout missing %q:\n%s", want, stdout)
		}
	}

	envPath := filepath.Join(deployDir, ".env")
	envInfo, err := os.Stat(envPath)
	if err != nil {
		t.Fatal(err)
	}
	if envInfo.Mode().Perm() != 0o600 {
		t.Errorf(".env mode = %o, want 600", envInfo.Mode().Perm())
	}
	envBody, err := os.ReadFile(envPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"TYD_CP_BASE_URL=" + ref,
		"TYD_CP_PORT=18080",
		"TYD_RELAY_PORT=19090",
		"TYD_DEPLOY_RELAY_URL=" + relayURL,
		"TYD_CP_RELEASE_HOST_DIR=" + filepath.Join(deployDir, "releases"),
	} {
		if !strings.Contains(string(envBody), want) {
			t.Errorf(".env missing %q:\n%s", want, envBody)
		}
	}
	for _, f := range []string{"docker-compose.yml", "Dockerfile.controlpanel", "Dockerfile.relay", "scripts/install.sh"} {
		if _, err := os.Stat(filepath.Join(deployDir, "src", f)); err != nil {
			t.Errorf("staged source missing %s: %v", f, err)
		}
	}
	if _, err := os.Stat(filepath.Join(deployDir, "src", ".git")); !os.IsNotExist(err) {
		t.Errorf(".git was staged: %v", err)
	}
	if _, err := os.Stat(filepath.Join(deployDir, "src", ".env")); !os.IsNotExist(err) {
		t.Errorf("source .env was staged: %v", err)
	}
	if _, err := os.Stat(filepath.Join(deployDir, "releases")); err != nil {
		t.Errorf("releases dir missing: %v", err)
	}

	calls, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	log := string(calls)
	for _, want := range []string{
		"docker compose version",
		"compose -p tyd-selfhost --env-file " + envPath,
		"-f " + filepath.Join(deployDir, "src", "docker-compose.yml"),
		"--profile standalone-relay up -d --build",
		"http://127.0.0.1:18080/healthz",
		"http://127.0.0.1:19090/healthz",
	} {
		if !strings.Contains(log, want) {
			t.Errorf("calls missing %q:\n%s", want, log)
		}
	}
}

func TestDeployScriptRerunKeepsConfig(t *testing.T) {
	skipWindowsDeploy(t)
	fakeDir, logPath := fakeTools(t)
	src := sourceFixture(t)
	tmp := t.TempDir()
	deployDir := filepath.Join(tmp, "selfhost")
	ref := "https://cp.example.com"
	relayURL := "https://relay.example.com"

	if out, errb, err := runDeploy(t, fakeDir, tmp, logPath, nil,
		"--source", src, "--dir", deployDir,
		"--cp-url", ref, "--relay-url", relayURL,
		"--cp-port", "18080", "--relay-port", "19090"); err != nil {
		t.Fatalf("first deploy: %v\n%s\n%s", err, out, errb)
	}
	envPath := filepath.Join(deployDir, ".env")
	firstEnv, err := os.ReadFile(envPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(logPath, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	// Second run omits URLs and ports: it must reuse the stored .env.
	stdout, stderr, err := runDeploy(t, fakeDir, tmp, logPath, nil,
		"--source", src, "--dir", deployDir)
	if err != nil {
		t.Fatalf("second deploy: %v\n%s\n%s", err, stdout, stderr)
	}
	if !strings.Contains(stdout, "Control Panel ready: "+ref) || !strings.Contains(stdout, "Relay ready:         "+relayURL) {
		t.Errorf("rerun lost stored URLs:\n%s", stdout)
	}
	secondEnv, err := os.ReadFile(envPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(firstEnv) != string(secondEnv) {
		t.Errorf(".env changed on rerun:\nfirst:\n%s\nsecond:\n%s", firstEnv, secondEnv)
	}
	calls, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(calls), "--profile standalone-relay up -d --build") != 1 {
		t.Errorf("rerun compose calls wrong:\n%s", calls)
	}
	if !strings.Contains(string(calls), "http://127.0.0.1:18080/healthz") {
		t.Errorf("rerun did not check stored CP port:\n%s", calls)
	}
}

func TestDeployScriptDownloadsGitHubSource(t *testing.T) {
	skipWindowsDeploy(t)
	fakeDir, logPath := fakeTools(t)
	archiveDir := t.TempDir()
	stageRoot := filepath.Join(archiveDir, "tyd-main")
	for _, f := range []string{
		"docker-compose.yml", "Dockerfile.controlpanel", "Dockerfile.relay",
		"go.mod", "go.sum", "cmd/controlpanel/main.go", "cmd/relay/main.go", "scripts/install.sh",
	} {
		p := filepath.Join(stageRoot, f)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("fixture\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	archive := filepath.Join(t.TempDir(), "src.tar.gz")
	if out, err := exec.Command("tar", "-C", archiveDir, "-czf", archive, "tyd-main").CombinedOutput(); err != nil {
		t.Fatalf("tar: %v\n%s", err, out)
	}
	tmp := t.TempDir()
	deployDir := filepath.Join(tmp, "selfhost")
	stdout, stderr, err := runDeploy(t, fakeDir, tmp, logPath, []string{"FAKE_ARCHIVE=" + archive},
		"--dir", deployDir, "--ref", "v1.2.3")
	if err != nil {
		t.Fatalf("download deploy: %v\n%s\n%s", err, stdout, stderr)
	}
	if !strings.Contains(stdout, "Control Panel ready: http://127.0.0.1:8080") ||
		!strings.Contains(stdout, "Relay ready:         http://127.0.0.1:9090") {
		t.Errorf("defaults not printed:\n%s", stdout)
	}
	if _, err := os.Stat(filepath.Join(deployDir, "src", "docker-compose.yml")); err != nil {
		t.Errorf("downloaded source not staged: %v", err)
	}
	calls, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(calls), "https://github.com/fdaio/tyd/archive/v1.2.3.tar.gz") {
		t.Errorf("archive URL not requested:\n%s", calls)
	}
}

func TestDeployScriptHealthFailure(t *testing.T) {
	skipWindowsDeploy(t)
	fakeDir, logPath := fakeTools(t)
	src := sourceFixture(t)
	tmp := t.TempDir()
	_, stderr, err := runDeploy(t, fakeDir, tmp, logPath, []string{"FAKE_CURL_FAIL=1", "TYD_DEPLOY_HEALTH_TIMEOUT=1"},
		"--source", src, "--dir", filepath.Join(tmp, "selfhost"),
		"--cp-port", "18080", "--relay-port", "19090")
	if err == nil {
		t.Fatal("expected health failure")
	}
	if !strings.Contains(stderr, "Control Panel did not become healthy") &&
		!strings.Contains(stderr, "did not become healthy") {
		t.Errorf("stderr does not explain health failure:\n%s", stderr)
	}
	calls, readErr := os.ReadFile(logPath)
	if readErr != nil {
		t.Fatal(readErr)
	}
	for _, want := range []string{"compose", "ps", "logs --tail 40"} {
		if !strings.Contains(string(calls), want) {
			t.Errorf("failure path missing %q:\n%s", want, calls)
		}
	}
}

func TestDeployScriptMissingDocker(t *testing.T) {
	skipWindowsDeploy(t)
	empty := t.TempDir()
	tmp := t.TempDir()
	cmd := exec.Command("sh", deployScriptPath(t),
		"--source", sourceFixture(t), "--dir", filepath.Join(tmp, "selfhost"))
	cmd.Env = []string{"PATH=" + empty, "HOME=" + tmp, "TMPDIR=" + tmp}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err == nil {
		t.Fatal("expected missing docker failure")
	}
	if !strings.Contains(stderr.String(), "docker is not installed") {
		t.Errorf("stderr: %s", stderr.String())
	}
}

func TestDeployScriptRejectsBadInputs(t *testing.T) {
	skipWindowsDeploy(t)
	fakeDir, logPath := fakeTools(t)
	src := sourceFixture(t)
	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "scheme", args: []string{"--cp-url", "ftp://cp.example.com"}, want: "must be an http:// or https:// URL"},
		{name: "backslash", args: []string{"--cp-url", `http://cp\bad`}, want: "unsupported characters"},
		{name: "ampersand", args: []string{"--cp-url", "http://cp&bad"}, want: "unsupported characters"},
		{name: "space", args: []string{"--relay-url", "http://relay bad"}, want: "unsupported characters"},
		{name: "cp port high", args: []string{"--cp-port", "70000"}, want: "--cp-port must be a number"},
		{name: "relay port zero", args: []string{"--relay-port", "0"}, want: "--relay-port must be a number"},
		{name: "port not numeric", args: []string{"--cp-port", "abc"}, want: "--cp-port must be a number"},
		{name: "ref traversal", args: []string{"--ref", "../evil"}, want: "--ref contains unsupported characters"},
		{name: "relative dir", args: []string{"--dir", "relative/dir"}, want: "must be an absolute path"},
		{name: "unknown flag", args: []string{"--bogus"}, want: "unknown option"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tmp := t.TempDir()
			args := append([]string{"--source", src, "--dir", filepath.Join(tmp, "selfhost")}, tc.args...)
			_, stderr, err := runDeploy(t, fakeDir, tmp, logPath, nil, args...)
			if err == nil {
				t.Fatalf("expected failure for %v", tc.args)
			}
			if !strings.Contains(stderr, tc.want) {
				t.Errorf("stderr missing %q:\n%s", tc.want, stderr)
			}
		})
	}
}

func TestDeployScriptEnvOverride(t *testing.T) {
	skipWindowsDeploy(t)
	fakeDir, logPath := fakeTools(t)
	src := sourceFixture(t)
	tmp := t.TempDir()
	deployDir := filepath.Join(tmp, "selfhost")
	env := []string{
		"TYD_CP_BASE_URL=https://env-cp.example.com",
		"TYD_RELAY_URL=https://env-relay.example.com",
		"TYD_CP_PORT=18181",
		"TYD_RELAY_PORT=19191",
	}
	stdout, stderr, err := runDeploy(t, fakeDir, tmp, logPath, env,
		"--source", src, "--dir", deployDir)
	if err != nil {
		t.Fatalf("env deploy: %v\n%s\n%s", err, stdout, stderr)
	}
	if !strings.Contains(stdout, "Control Panel ready: https://env-cp.example.com") ||
		!strings.Contains(stdout, "Relay ready:         https://env-relay.example.com") {
		t.Errorf("env URLs not used:\n%s", stdout)
	}
	body, err := os.ReadFile(filepath.Join(deployDir, ".env"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "TYD_CP_PORT=18181") || !strings.Contains(string(body), "TYD_RELAY_PORT=19191") {
		t.Errorf("env ports not stored:\n%s", body)
	}
}

func Example_deployCommand() {
	fmt.Println("curl -fsSL https://raw.githubusercontent.com/fdaio/tyd/main/scripts/deploy.sh | sh -s -- --cp-url https://cp.example.com --relay-url https://relay.example.com")
	// Output:
	// curl -fsSL https://raw.githubusercontent.com/fdaio/tyd/main/scripts/deploy.sh | sh -s -- --cp-url https://cp.example.com --relay-url https://relay.example.com
}

// The deploy build uses the Dockerfiles directly; their Go image must satisfy
// the module's go directive.
func TestDockerfilesMatchModuleGoVersion(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	mod, err := os.ReadFile(filepath.Join(wd, "..", "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	version := ""
	for _, line := range strings.Split(string(mod), "\n") {
		if strings.HasPrefix(line, "go ") {
			version = strings.TrimSpace(strings.TrimPrefix(line, "go "))
			break
		}
	}
	if version == "" {
		t.Fatal("go.mod has no go directive")
	}
	want := "FROM golang:" + version + "-alpine AS build"
	for _, name := range []string{"Dockerfile.controlpanel", "Dockerfile.relay"} {
		body, err := os.ReadFile(filepath.Join(wd, "..", name))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(body), want) {
			t.Errorf("%s should contain %q", name, want)
		}
	}
}
