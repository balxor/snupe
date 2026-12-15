# pkg/platform

Shared Go module for all Snupe services (task T-1.1.08). Module path `github.com/balxor/snupe/pkg/platform`, listed in `go.work`.

| Package | Use |
|---------|-----|
| `platform` | `InitLogger(service, w, level)` once in `main`; `platform.Logger(ctx)` returns a JSON `slog` logger with `ts`, `level`, `service`, `msg`, and `trace_id` / `tenant_id` when the context has them |
| `config` | `config.Load(&cfg)` with tags `env`, `default`, `required`. `NAME_FILE` is read first and wins over `NAME` |
| `tenant` | `tenant.WithID`, `tenant.FromContext` (returns `ErrNoTenant`), `tenant.Parse` for token claims. No helper reads a tenant from an HTTP request |
| `db` | `db.WithTenantTx(ctx, pool, fn)` sets `app.tenant_id` for the transaction only (`set_config(..., true)`, same scope as `SET LOCAL`) |
| `telemetry` | `telemetry.Setup(ctx, Options)` installs the OpenTelemetry tracer provider (OTLP/HTTP) and W3C propagators |
| `metrics` | `metrics.NewRegistry()` with Go and process collectors, `metrics.Handler(reg)` for `/metrics` |

## Example

```go
type Config struct {
	DatabaseURL string `env:"SNUPE_INGESTOR_DATABASE_URL" required:"true"`
	OTLP        string `env:"SNUPE_OTLP_ENDPOINT"`
}

func main() {
	platform.InitLogger("findings-ingestor", os.Stdout, slog.LevelInfo)
	var cfg Config
	if err := config.Load(&cfg); err != nil {
		platform.Logger(context.Background()).Error("config", "err", err)
		os.Exit(1)
	}
	shutdown, _ := telemetry.Setup(ctx, telemetry.Options{Service: "findings-ingestor", Endpoint: cfg.OTLP})
	defer shutdown(context.Background())
	// ...
	err := db.WithTenantTx(tenant.WithID(ctx, id), pool, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, "UPDATE finding SET state = $1 WHERE id = $2", state, findingID)
		return err
	})
}
```

## Tests

```bash
cd pkg/platform
SNUPE_TEST_DATABASE_URL=postgres://snupe@localhost:5432/snupe?sslmode=disable go test -race -cover ./...
```

The `db` tests skip without `SNUPE_TEST_DATABASE_URL`. They use a pool of one connection to prove the tenant setting does not reach the next transaction.

Minimum Go version is 1.27 (`GO_MIN_VERSION` in the Makefile, `toolchain` in `go.work`). Dependencies follow their latest releases; `make scan-self` fails on known vulnerabilities.
