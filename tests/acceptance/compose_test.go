package acceptance

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"testing"
	"time"
)

// composeStartupBudget: slim catalog demo stack must be ready within 5 minutes.
const composeStartupBudget = 5 * time.Minute

// TestComposeDemoStartup boots postgres + migrate + ontology/repository/registry + admin.
// Opt-in: AES_ACCEPTANCE_COMPOSE=1.
func TestComposeDemoStartup(t *testing.T) {
	if os.Getenv("AES_ACCEPTANCE_COMPOSE") == "" {
		t.Skip("set AES_ACCEPTANCE_COMPOSE=1 to run the compose startup acceptance test")
	}
	if _, err := exec.LookPath("docker"); err != nil {
		t.Skip("docker not available")
	}

	root := repoRoot(t)
	composeFile := root + "/deploy/compose/docker-compose.yaml"
	composeArgs := func(args ...string) []string {
		return append([]string{"compose", "-f", composeFile, "--profile", "demo"}, args...)
	}

	build := exec.Command("docker", composeArgs("build")...)
	build.Stdout, build.Stderr = os.Stdout, os.Stderr
	if err := build.Run(); err != nil {
		t.Fatalf("compose build: %v", err)
	}

	t.Cleanup(func() {
		down := exec.Command("docker", composeArgs("down", "-v")...)
		down.Stdout, down.Stderr = os.Stdout, os.Stderr
		_ = down.Run()
	})

	start := time.Now()
	up := exec.Command("docker", composeArgs("up", "-d")...)
	up.Stdout, up.Stderr = os.Stdout, os.Stderr
	if err := up.Run(); err != nil {
		t.Fatalf("compose up: %v", err)
	}

	services := map[string]int{
		"ontology":   8081,
		"repository": 8082,
		"registry":   8086,
	}

	ctx, cancel := context.WithDeadline(context.Background(), start.Add(composeStartupBudget))
	defer cancel()
	client := &http.Client{Timeout: 2 * time.Second}

	for name, port := range services {
		url := fmt.Sprintf("http://localhost:%d/readyz", port)
		for {
			req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
			resp, err := client.Do(req)
			if err == nil {
				_ = resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					t.Logf("%s ready after %s", name, time.Since(start).Round(time.Second))
					break
				}
			}
			select {
			case <-ctx.Done():
				t.Fatalf("%s not ready within %s", name, composeStartupBudget)
			case <-time.After(2 * time.Second):
			}
		}
	}

	// Admin UI responds on :3001
	adminURL := "http://localhost:3001/"
	for {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, adminURL, nil)
		resp, err := client.Do(req)
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode < 500 {
				t.Logf("admin ready after %s", time.Since(start).Round(time.Second))
				break
			}
		}
		select {
		case <-ctx.Done():
			t.Fatalf("admin not ready within %s", composeStartupBudget)
		case <-time.After(2 * time.Second):
		}
	}

	elapsed := time.Since(start)
	t.Logf("slim catalog stack ready in %s (budget %s)", elapsed.Round(time.Second), composeStartupBudget)
	if elapsed > composeStartupBudget {
		t.Errorf("startup took %s, budget is %s", elapsed, composeStartupBudget)
	}
}
