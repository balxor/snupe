package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"testing"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/trace"

	"github.com/balxor/snupe/pkg/platform/tenant"
)

func capture(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	InitLogger("ingestor", &buf, slog.LevelInfo)
	t.Cleanup(func() { InitLogger("unknown", os.Stdout, slog.LevelInfo) })
	return &buf
}

func decode(t *testing.T, buf *bytes.Buffer) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(buf.Bytes(), &m); err != nil {
		t.Fatalf("not JSON: %v: %s", err, buf)
	}
	return m
}

func TestLoggerRequiredFields(t *testing.T) {
	buf := capture(t)
	id := uuid.MustParse("7f3c0000-0000-4000-8000-000000000001")
	tid, _ := trace.TraceIDFromHex("4bf92f3577b34da6a3ce929d0e0e4736")
	sid, _ := trace.SpanIDFromHex("00f067aa0ba902b7")
	ctx := trace.ContextWithSpanContext(context.Background(),
		trace.NewSpanContext(trace.SpanContextConfig{TraceID: tid, SpanID: sid}))
	ctx = tenant.WithID(ctx, id)

	Logger(ctx).Info("scan queued")

	m := decode(t, buf)
	for k, want := range map[string]string{
		"level": "INFO", "service": "ingestor", "msg": "scan queued",
		"trace_id": tid.String(), "tenant_id": id.String(),
	} {
		if m[k] != want {
			t.Errorf("%s = %v, want %q", k, m[k], want)
		}
	}
	if _, ok := m["ts"]; !ok {
		t.Error("missing ts")
	}
	if _, ok := m["time"]; ok {
		t.Error("time key not renamed to ts")
	}
}

func TestLoggerOmitsUnknownFields(t *testing.T) {
	buf := capture(t)
	Logger(context.Background()).Info("startup")
	m := decode(t, buf)
	if _, ok := m["tenant_id"]; ok {
		t.Error("tenant_id present without tenant")
	}
	if _, ok := m["trace_id"]; ok {
		t.Error("trace_id present without span")
	}
}
