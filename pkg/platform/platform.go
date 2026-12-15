// Package platform holds the logger shared by all Snupe Go services.
// Sub-packages: config (environment), tenant (context), db (tenant
// transactions), telemetry (OpenTelemetry tracing), metrics (Prometheus).
package platform

import (
	"context"
	"io"
	"log/slog"
	"os"
	"sync/atomic"

	"go.opentelemetry.io/otel/trace"

	"github.com/balxor/snupe/pkg/platform/tenant"
)

var base atomic.Pointer[slog.Logger]

func init() {
	InitLogger("unknown", os.Stdout, slog.LevelInfo)
}

// InitLogger sets the process-wide JSON logger. Call once from main.
func InitLogger(service string, w io.Writer, level slog.Leveler) {
	h := slog.NewJSONHandler(w, &slog.HandlerOptions{
		Level: level,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if len(groups) == 0 && a.Key == slog.TimeKey {
				a.Key = "ts"
			}
			return a
		},
	})
	base.Store(slog.New(h).With("service", service))
}

// Logger returns the process logger with trace_id and tenant_id taken
// from ctx. Fields that are not present in ctx are omitted.
func Logger(ctx context.Context) *slog.Logger {
	l := base.Load()
	if sc := trace.SpanContextFromContext(ctx); sc.HasTraceID() {
		l = l.With("trace_id", sc.TraceID().String())
	}
	if id, err := tenant.FromContext(ctx); err == nil {
		l = l.With("tenant_id", id.String())
	}
	return l
}
