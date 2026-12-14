package logging

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"testing"
)

func parseLine(t *testing.T, buf *bytes.Buffer) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(buf.Bytes(), &m); err != nil {
		t.Fatalf("output is not JSON: %v\n%s", err, buf.String())
	}
	return m
}

func TestJSONFormat(t *testing.T) {
	var buf bytes.Buffer
	log := NewWithWriter(&buf, "info", "aes-test")

	log.Info("hello", "key", "value")

	m := parseLine(t, &buf)
	if m["msg"] != "hello" {
		t.Errorf("msg = %v, want hello", m["msg"])
	}
	if m["key"] != "value" {
		t.Errorf("key = %v, want value", m["key"])
	}
	if m["service"] != "aes-test" {
		t.Errorf("service = %v, want aes-test", m["service"])
	}
}

func TestLogLevelFiltersDebug(t *testing.T) {
	var buf bytes.Buffer
	log := NewWithWriter(&buf, "info", "aes-test")

	log.Debug("should not appear")

	if buf.Len() != 0 {
		t.Errorf("debug record emitted at info level: %s", buf.String())
	}
}

func TestLogLevelDebugEnabled(t *testing.T) {
	var buf bytes.Buffer
	log := NewWithWriter(&buf, "debug", "aes-test")

	log.Debug("visible")

	if buf.Len() == 0 {
		t.Error("debug record not emitted at debug level")
	}
}

func TestTraceIDInjection(t *testing.T) {
	var buf bytes.Buffer
	log := NewWithWriter(&buf, "info", "aes-test")

	ctx := WithTraceID(context.Background(), "trace-123")
	log.InfoContext(ctx, "with trace")

	m := parseLine(t, &buf)
	if m["trace_id"] != "trace-123" {
		t.Errorf("trace_id = %v, want trace-123", m["trace_id"])
	}
}

func TestNoTraceIDNoField(t *testing.T) {
	var buf bytes.Buffer
	log := NewWithWriter(&buf, "info", "aes-test")

	log.InfoContext(context.Background(), "no trace")

	m := parseLine(t, &buf)
	if _, ok := m["trace_id"]; ok {
		t.Error("trace_id present without context value")
	}
}

func TestUnknownLevelDefaultsToInfo(t *testing.T) {
	var buf bytes.Buffer
	log := NewWithWriter(&buf, "bogus", "aes-test")

	log.Debug("hidden")
	if buf.Len() != 0 {
		t.Error("debug emitted, unknown level should default to info")
	}
	log.Info("shown")
	if buf.Len() == 0 {
		t.Error("info not emitted at default level")
	}
}

var _ = slog.Logger{} // keep slog import for doc reference
