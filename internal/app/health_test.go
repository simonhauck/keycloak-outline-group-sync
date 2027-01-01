package app_test

import (
	"bytes"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"
)

// startService runs the long-running service until the test ends or stop is called.
func startService(t *testing.T, env []string) (stop func()) {
	t.Helper()
	command := exec.Command(serviceBinary)
	command.Env = env
	var stderr bytes.Buffer
	command.Stderr = &stderr
	if err := command.Start(); err != nil {
		t.Fatalf("starting service: %v", err)
	}
	stopped := false
	stop = func() {
		if stopped {
			return
		}
		stopped = true
		_ = command.Process.Signal(syscall.SIGTERM)
		if err := command.Wait(); err != nil {
			t.Errorf("service did not exit cleanly: %v\n%s", err, stderr.String())
		}
	}
	t.Cleanup(stop)
	return stop
}

// checkHealth runs --healthcheck with nothing but the temp dir, as a container
// runtime may not pass more.
func checkHealth(tempDir string) (healthy bool, output string) {
	command := exec.Command(serviceBinary, "--healthcheck")
	command.Env = []string{"TMPDIR=" + tempDir}
	raw, err := command.CombinedOutput()
	return err == nil, string(raw)
}

func waitForHealth(t *testing.T, tempDir string, want bool) string {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		healthy, output := checkHealth(tempDir)
		// "No Sync Run yet" is also unhealthy, but not the state under test.
		if healthy == want && !strings.Contains(output, "no Sync Run has finished yet") {
			return output
		}
		if time.Now().After(deadline) {
			t.Fatalf("healthy = %v, want %v; output: %s", healthy, want, output)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestHealthcheckFollowsTheLastSyncRun(t *testing.T) {
	kc := newFakeKeycloak(t, []clientRole{{ID: "role-uuid", Name: "Team A"}})
	ol := newFakeOutline(t)
	tempDir := t.TempDir()
	startService(t, append(serviceEnv(kc, ol), "SYNC_INTERVAL=10ms", "TMPDIR="+tempDir))

	waitForHealth(t, tempDir, true)

	ol.failNextListGroups(1_000_000)
	output := waitForHealth(t, tempDir, false)
	if !strings.Contains(output, "listing Outline Groups") {
		t.Fatalf("health check output does not name the cause:\n%s", output)
	}

	ol.failNextListGroups(0)
	waitForHealth(t, tempDir, true)
}

func TestHealthcheckReportsAFailedOutlineWrite(t *testing.T) {
	kc := newFakeKeycloak(t, []clientRole{{ID: "role-uuid", Name: "Team A"}})
	kc.seedUsers(keycloakUser{
		ID: "kc-alice", Username: "alice", Email: "alice@example.com", Enabled: true,
		DirectRoles: []string{"Team A"},
	})
	ol := newFakeOutline(t)
	ol.seedUsers(outlineUser{ID: "outline-alice", Email: "alice@example.com"})
	ol.failNextAddUser(1_000_000)
	tempDir := t.TempDir()
	startService(t, append(serviceEnv(kc, ol), "SYNC_INTERVAL=10ms", "TMPDIR="+tempDir))

	waitForHealth(t, tempDir, false)
}

func TestHealthcheckIsUnhealthyBeforeTheFirstSyncRun(t *testing.T) {
	healthy, output := checkHealth(t.TempDir())
	if healthy || !strings.Contains(output, "no Sync Run has finished yet") {
		t.Fatalf("healthy = %v, output: %s", healthy, output)
	}
}

func TestRestartForgetsThePreviousResult(t *testing.T) {
	kc := newFakeKeycloak(t, nil)
	ol := newFakeOutline(t)
	tempDir := t.TempDir()
	env := append(serviceEnv(kc, ol), "SYNC_INTERVAL=1h", "TMPDIR="+tempDir)
	stop := startService(t, env)
	waitForHealth(t, tempDir, true)
	stop()

	ol.failNextListGroups(1)
	startService(t, env)
	waitForHealth(t, tempDir, false)
}
