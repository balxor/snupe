package db

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/balxor/snupe/pkg/platform/tenant"
)

// testPool connects to SNUPE_TEST_DATABASE_URL (set by `make dev-up` and in CI)
// with a single connection, so consecutive transactions reuse it.
func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("SNUPE_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("SNUPE_TEST_DATABASE_URL not set")
	}
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.MaxConns = 1
	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func currentTenant(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
},
) (string, error) {
	var v *string
	err := q.QueryRow(ctx, "SELECT current_setting('app.tenant_id', true)").Scan(&v)
	if v == nil {
		return "", err
	}
	return *v, err
}

func TestNoTenant(t *testing.T) {
	err := WithTenantTx(context.Background(), nil, func(context.Context, pgx.Tx) error { return nil })
	if !errors.Is(err, tenant.ErrNoTenant) {
		t.Fatalf("err = %v", err)
	}
}

// AC3: the setting is visible inside the transaction and gone afterwards on
// the same pooled connection.
func TestTenantSettingDoesNotLeak(t *testing.T) {
	pool := testPool(t)
	id := uuid.New()
	ctx := tenant.WithID(context.Background(), id)

	var pid1, pid2 int
	err := WithTenantTx(ctx, pool, func(ctx context.Context, tx pgx.Tx) error {
		got, err := currentTenant(ctx, tx)
		if err != nil {
			return err
		}
		if got != id.String() {
			t.Errorf("inside tx: app.tenant_id = %q, want %q", got, id)
		}
		return tx.QueryRow(ctx, "SELECT pg_backend_pid()").Scan(&pid1)
	})
	if err != nil {
		t.Fatal(err)
	}

	tx, err := pool.Begin(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	if err := tx.QueryRow(context.Background(), "SELECT pg_backend_pid()").Scan(&pid2); err != nil {
		t.Fatal(err)
	}
	if pid1 != pid2 {
		t.Fatalf("pool used a different connection (%d, %d); test is not meaningful", pid1, pid2)
	}
	got, err := currentTenant(context.Background(), tx)
	if err != nil {
		t.Fatal(err)
	}
	if got != "" {
		t.Fatalf("next transaction sees app.tenant_id = %q", got)
	}
}

func TestRollbackOnError(t *testing.T) {
	pool := testPool(t)
	ctx := tenant.WithID(context.Background(), uuid.New())
	if _, err := pool.Exec(ctx, "CREATE TEMP TABLE IF NOT EXISTS tx_probe (n int)"); err != nil {
		t.Fatal(err)
	}
	boom := errors.New("boom")
	err := WithTenantTx(ctx, pool, func(ctx context.Context, tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "INSERT INTO tx_probe VALUES (1)"); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v", err)
	}
	var n int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM tx_probe").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("rows after rollback = %d", n)
	}
}

func TestRollbackOnPanic(t *testing.T) {
	pool := testPool(t)
	ctx := tenant.WithID(context.Background(), uuid.New())
	func() {
		defer func() {
			if recover() == nil {
				t.Error("panic not propagated")
			}
		}()
		_ = WithTenantTx(ctx, pool, func(context.Context, pgx.Tx) error { panic("x") })
	}()
	// The single connection must be usable again.
	if err := WithTenantTx(ctx, pool, func(context.Context, pgx.Tx) error { return nil }); err != nil {
		t.Fatal(err)
	}
}

type failBegin struct{}

func (failBegin) Begin(context.Context) (pgx.Tx, error) { return nil, errors.New("down") }

func TestBeginError(t *testing.T) {
	ctx := tenant.WithID(context.Background(), uuid.New())
	if err := WithTenantTx(ctx, failBegin{}, nil); err == nil {
		t.Fatal("want error")
	}
}
