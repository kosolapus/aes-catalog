package service

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

// RunHealthcheckIfRequested implements the container healthcheck contract
// (E07-F01): distroless images have no shell or curl, so the service binary
// doubles as the probe. When invoked with -healthcheck it GETs its own
// /healthz endpoint and exits 0/1. Call it first in every main().
func RunHealthcheckIfRequested() {
	for _, arg := range os.Args[1:] {
		if arg == "-healthcheck" || arg == "--healthcheck" {
			if err := probeHealth(healthcheckURL()); err != nil {
				fmt.Fprintln(os.Stderr, "healthcheck failed:", err)
				os.Exit(1)
			}
			os.Exit(0)
		}
	}
}

func healthcheckURL() string {
	if u := os.Getenv("AES_HEALTHCHECK_URL"); u != "" {
		return u
	}
	return "http://localhost:8080/healthz"
}

func probeHealth(url string) error {
	client := http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	return nil
}
