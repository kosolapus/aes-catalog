package service

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProbeHealthOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	if err := probeHealth(srv.URL); err != nil {
		t.Errorf("probe = %v, want nil", err)
	}
}

func TestProbeHealthUnhealthy(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	if err := probeHealth(srv.URL); err == nil {
		t.Error("probe on 503 = nil, want error")
	}
}

func TestProbeHealthConnRefused(t *testing.T) {
	if err := probeHealth("http://127.0.0.1:1/healthz"); err == nil {
		t.Error("probe on closed port = nil, want error")
	}
}

func TestHealthcheckURLOverride(t *testing.T) {
	t.Setenv("AES_HEALTHCHECK_URL", "http://example:9999/healthz")
	if u := healthcheckURL(); u != "http://example:9999/healthz" {
		t.Errorf("url = %s", u)
	}
	t.Setenv("AES_HEALTHCHECK_URL", "")
	if u := healthcheckURL(); u != "http://localhost:8080/healthz" {
		t.Errorf("default url = %s", u)
	}
}
