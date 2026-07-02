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

// composeStartupBudget is AC-D1: the demo stack must be serving traffic
// within five minutes of `docker compose up`.
const composeStartupBudget = 5 * time.Minute

// TestComposeDemoStartup covers AC-D1. It is opt-in (set
// AES_ACCEPTANCE_COMPOSE=1) because it builds and boots the entire demo
// stack on the host Docker daemon.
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
		return append([]string{"compose", "-f", composeFile, "--profile", "dev"}, args...)
	}

	// Images are built outside the timed window: AC-D1 measures startup,
	// not compilation.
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

	// Host port mappings from deploy/compose/docker-compose.yaml.
	services := map[string]int{
		"gateway":     8080,
		"ontology":    8081,
		"repository":  8082,
		"projection":  8083,
		"interceptor": 8084,
		"validation":  8085,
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
				t.Fatalf("%s not ready within %s (AC-D1)", name, composeStartupBudget)
			case <-time.After(2 * time.Second):
			}
		}
	}

	elapsed := time.Since(start)
	t.Logf("demo stack ready in %s (budget %s)", elapsed.Round(time.Second), composeStartupBudget)
	if elapsed > composeStartupBudget {
		t.Errorf("startup took %s, budget is %s", elapsed, composeStartupBudget)
	}
}
