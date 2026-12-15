// Database baseline and Row-Level Security tests (T-1.1.04).
//
// Each test creates its own scratch database, prepared like the local stack
// (deploy/local/postgres/init/01-roles.sql), and drops it afterwards.
//
//	make dev-up && make bootstrap   # bin/goose
//	eval "$(scripts/dev-env.sh)"
//	go test ./tests/isolation/db/...
package db_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var root = func() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "../../..")
}()

type scratch struct {
	name  string
	owner string // URL as snupe_owner
	app   string // URL as snupe_app
	agent string // URL as agent_ro
	plat  string // URL as snupe_platform
}

func adminURL(t *testing.T) string {
	t.Helper()
	u := os.Getenv("SNUPE_TEST_ADMIN_URL")
	if u == "" {
		t.Skip("SNUPE_TEST_ADMIN_URL not set; run eval \"$(scripts/dev-env.sh)\" after make dev-up")
	}
	return u
}

func withUser(base, db, user string) string {
	u, _ := url.Parse(base)
	u.User = url.UserPassword(user, user)
	u.Path = "/" + db
	return u.String()
}

func connect(t *testing.T, dsn string) *pgx.Conn {
	t.Helper()
	c, err := pgx.Connect(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close(context.Background()) })
	return c
}

// newDB creates an empty database prepared like the local stack's snupe database.
func newDB(t *testing.T) scratch {
	t.Helper()
	admin := adminURL(t)
	ctx := context.Background()
	name := "snupe_iso_" + strings.ReplaceAll(uuid.NewString()[:8], "-", "")
	ac := connect(t, admin)
	if _, err := ac.Exec(ctx, fmt.Sprintf("CREATE DATABASE %s OWNER snupe_owner", name)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		c, err := pgx.Connect(ctx, admin)
		if err == nil {
			_, _ = c.Exec(ctx, fmt.Sprintf("DROP DATABASE %s WITH (FORCE)", name))
			_ = c.Close(ctx)
		}
	})
	u, _ := url.Parse(admin)
	u.Path = "/" + name
	dc := connect(t, u.String())
	if _, err := dc.Exec(ctx, `
		CREATE EXTENSION IF NOT EXISTS pgcrypto;
		CREATE EXTENSION IF NOT EXISTS vector;
		REVOKE ALL ON SCHEMA public FROM PUBLIC;
		ALTER SCHEMA public OWNER TO snupe_owner;
		GRANT USAGE ON SCHEMA public TO snupe_app, snupe_platform, agent_ro;
		ALTER DEFAULT PRIVILEGES FOR ROLE snupe_owner IN SCHEMA public GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO snupe_app;
		ALTER DEFAULT PRIVILEGES FOR ROLE snupe_owner IN SCHEMA public GRANT USAGE, SELECT ON SEQUENCES TO snupe_app;
		ALTER DEFAULT PRIVILEGES FOR ROLE snupe_owner IN SCHEMA public GRANT SELECT ON TABLES TO agent_ro;`); err != nil {
		t.Fatal(err)
	}
	return scratch{
		name:  name,
		owner: withUser(admin, name, "snupe_owner"),
		app:   withUser(admin, name, "snupe_app"),
		agent: withUser(admin, name, "agent_ro"),
		plat:  withUser(admin, name, "snupe_platform"),
	}
}

func goose(t *testing.T, dsn, cmd string) {
	t.Helper()
	bin := filepath.Join(root, "bin", "goose")
	if _, err := os.Stat(bin); err != nil {
		t.Skip("bin/goose missing; run make bootstrap")
	}
	out, err := exec.CommandContext(context.Background(), bin, "-dir", filepath.Join(root, "specs/db/migrations"), "postgres", dsn, cmd).CombinedOutput() //nolint:gosec // test helper, fixed binary
	if err != nil {
		t.Fatalf("goose %s: %v\n%s", cmd, err, out)
	}
}

// AC1: migrations produce the schema in specs/db/schema.sql.
func TestMigrationMatchesSchemaSpec(t *testing.T) {
	pgDump, err := exec.LookPath("pg_dump")
	if err != nil {
		t.Skip("pg_dump not in PATH")
	}
	migrated, spec := newDB(t), newDB(t)
	goose(t, migrated.owner, "up")
	sql, err := os.ReadFile(filepath.Join(root, "specs/db/schema.sql")) //nolint:gosec // G304: fixed repository path
	if err != nil {
		t.Fatal(err)
	}
	if _, err := connect(t, spec.owner).Exec(context.Background(), string(sql)); err != nil {
		t.Fatalf("load schema.sql: %v", err)
	}
	dump := func(dsn string) string {
		out, err := exec.CommandContext(context.Background(), pgDump, "--schema-only", "--schema=public", //nolint:gosec // G204: test helper, arguments built here
			"--exclude-table=public.goose_db_version*", "--exclude-table=public.*_p2*", dsn).Output()
		if err != nil {
			t.Fatalf("pg_dump: %v", err)
		}
		var keep []string
		for _, l := range strings.Split(string(out), "\n") {
			if l == "" || strings.HasPrefix(l, "--") || strings.HasPrefix(l, `\restrict`) || strings.HasPrefix(l, `\unrestrict`) {
				continue
			}
			keep = append(keep, l)
		}
		return strings.Join(keep, "\n")
	}
	a, b := dump(migrated.owner), dump(spec.owner)
	if a != b {
		t.Fatalf("migrated schema differs from schema.sql:\n%s", diff(b, a))
	}
}

func diff(want, got string) string {
	w, g := strings.Split(want, "\n"), strings.Split(got, "\n")
	var buf bytes.Buffer
	for i := 0; i < len(w) || i < len(g); i++ {
		var lw, lg string
		if i < len(w) {
			lw = w[i]
		}
		if i < len(g) {
			lg = g[i]
		}
		if lw != lg {
			fmt.Fprintf(&buf, "line %d\n- spec:     %s\n+ migrated: %s\n", i+1, lw, lg)
			if buf.Len() > 2000 {
				break
			}
		}
	}
	return buf.String()
}

// AC2: rolling back every migration removes everything, up works again.
func TestDownThenUp(t *testing.T) {
	db := newDB(t)
	goose(t, db.owner, "up")
	goose(t, db.owner, "reset")
	var left string
	err := connect(t, db.owner).QueryRow(context.Background(), `
		SELECT coalesce(string_agg(name, ', '), '') FROM (
		  SELECT relname::text AS name FROM pg_class
		   WHERE relnamespace = 'public'::regnamespace AND relname NOT LIKE 'goose_db_version%'
		  UNION ALL SELECT typname FROM pg_type
		   WHERE typnamespace = 'public'::regnamespace AND typtype = 'e'
		  UNION ALL SELECT proname FROM pg_proc WHERE pronamespace = 'public'::regnamespace
		    AND proname = 'snupe_ensure_partitions') x`).Scan(&left)
	if err != nil {
		t.Fatal(err)
	}
	if left != "" {
		t.Fatalf("left after down: %s", left)
	}
	goose(t, db.owner, "up")
}

func TestPartitionsCreated(t *testing.T) {
	db := newDB(t)
	goose(t, db.owner, "up")
	for _, parent := range []string{"finding_event", "audit_log"} {
		var n int
		if err := connect(t, db.owner).QueryRow(context.Background(),
			"SELECT count(*) FROM pg_inherits WHERE inhparent = $1::regclass", parent).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 13 {
			t.Errorf("%s: %d partitions, want 13 (current month + 12)", parent, n)
		}
	}
	// Idempotent.
	var created int
	if err := connect(t, db.owner).QueryRow(context.Background(),
		"SELECT snupe_ensure_partitions('finding_event', 12)").Scan(&created); err != nil || created != 0 {
		t.Fatalf("second run created %d (%v)", created, err)
	}
}

type fixture struct {
	tenantA, tenantB   uuid.UUID
	findingA, findingB uuid.UUID
	projectB           uuid.UUID
	scanB              uuid.UUID
}

// seed inserts one project, scan, finding and finding_event per tenant.
// FORCE ROW LEVEL SECURITY applies to the owner too, so each tenant's rows
// are written with that tenant's app.tenant_id.
func seed(t *testing.T, db scratch) fixture {
	t.Helper()
	ctx := context.Background()
	c := connect(t, db.owner)
	f := fixture{tenantA: uuid.New(), tenantB: uuid.New()}
	ins := func(tenant uuid.UUID, name string) (uuid.UUID, uuid.UUID, uuid.UUID) {
		tx, err := c.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		var project, scan, finding uuid.UUID
		steps := []struct {
			sql  string
			args []any
			out  *uuid.UUID
		}{
			{"SELECT set_config('app.tenant_id', $1, true)", []any{tenant.String()}, nil},
			{"INSERT INTO tenant (id, name) VALUES ($1, $2)", []any{tenant, name}, nil},
			{
				"INSERT INTO project (tenant_id, name, scm_provider, repo_url) VALUES ($1, $2, 'github', $3) RETURNING id",
				[]any{tenant, name, "https://git.example/" + name},
				&project,
			},
		}
		for _, s := range steps {
			if s.out != nil {
				if err := tx.QueryRow(ctx, s.sql, s.args...).Scan(s.out); err != nil {
					t.Fatal(err)
				}
			} else if _, err := tx.Exec(ctx, s.sql, s.args...); err != nil {
				t.Fatal(err)
			}
		}
		if err := tx.QueryRow(ctx, `INSERT INTO scan (tenant_id, project_id, type, head_sha, trigger)
			VALUES ($1, $2, 'full', repeat('a', 40), 'api') RETURNING id`, tenant, project).Scan(&scan); err != nil {
			t.Fatal(err)
		}
		if err := tx.QueryRow(ctx, `INSERT INTO finding (tenant_id, project_id, fingerprint, rule_id, severity, message,
			file_path, start_line, end_line, sources, branch, first_seen_scan_id, last_seen_scan_id)
			VALUES ($1, $2, repeat('f', 64), 'java.sqli.x', 'high', 'm', 'a.java', 1, 2, '{opengrep}', 'main', $3, $3)
			RETURNING id`, tenant, project, scan).Scan(&finding); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO finding_event (tenant_id, finding_id, actor_type, actor_id, to_state)
			VALUES ($1, $2, 'system', 'ingestor', 'open')`, tenant, finding); err != nil {
			t.Fatal(err)
		}
		if err := tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}
		return project, scan, finding
	}
	_, _, f.findingA = ins(f.tenantA, "a")
	f.projectB, f.scanB, f.findingB = ins(f.tenantB, "b")
	return f
}

func count(t *testing.T, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, table string,
) int {
	t.Helper()
	var n int
	if err := q.QueryRow(context.Background(), "SELECT count(*) FROM "+table).Scan(&n); err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	return n
}

func asTenant(t *testing.T, c *pgx.Conn, tenant uuid.UUID) pgx.Tx {
	t.Helper()
	tx, err := c.Begin(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(context.Background()) })
	if _, err := tx.Exec(context.Background(), "SELECT set_config('app.tenant_id', $1, true)", tenant.String()); err != nil {
		t.Fatal(err)
	}
	return tx
}

var rlsTables = []string{"project", "scan", "finding", "finding_event"}

// AC3: without app.tenant_id, snupe_app sees no tenant rows.
func TestNoTenantSeesNothing(t *testing.T) {
	db := newDB(t)
	goose(t, db.owner, "up")
	seed(t, db)
	c := connect(t, db.app)
	for _, tbl := range rlsTables {
		if n := count(t, c, tbl); n != 0 {
			t.Errorf("%s: snupe_app without tenant sees %d rows", tbl, n)
		}
	}
	if n := count(t, connect(t, db.owner), "finding"); n != 0 {
		t.Errorf("owner without tenant sees %d findings (FORCE RLS missing)", n)
	}
}

// AC4: tenant A cannot see or write tenant B rows.
func TestTenantIsolation(t *testing.T) {
	db := newDB(t)
	goose(t, db.owner, "up")
	f := seed(t, db)
	ctx := context.Background()
	tx := asTenant(t, connect(t, db.app), f.tenantA)
	for _, tbl := range rlsTables {
		if n := count(t, tx, tbl); n != 1 {
			t.Errorf("%s: tenant A sees %d rows, want 1", tbl, n)
		}
	}
	var visible bool
	if err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM finding WHERE id = $1)", f.findingB).Scan(&visible); err != nil || visible {
		t.Errorf("tenant A sees tenant B finding (%v)", err)
	}
	if tag, err := tx.Exec(ctx, "UPDATE finding SET state = 'fixed' WHERE id = $1", f.findingB); err != nil || tag.RowsAffected() != 0 {
		t.Errorf("tenant A updated tenant B finding: rows=%d err=%v", tag.RowsAffected(), err)
	}

	_, err := tx.Exec(ctx, `INSERT INTO suppression (tenant_id, project_id, kind, value, reason, created_by)
		VALUES ($1, $2, 'path', 'x/**', 'test', 'u')`, f.tenantB, f.projectB)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "42501" {
		t.Fatalf("insert with tenant B: err = %v, want RLS violation 42501", err)
	}
}

func TestSOCTenantList(t *testing.T) {
	db := newDB(t)
	goose(t, db.owner, "up")
	f := seed(t, db)
	ctx := context.Background()
	tx, err := connect(t, db.app).Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, "SELECT set_config('app.soc_tenants', $1, true)", f.tenantA.String()); err != nil {
		t.Fatal(err)
	}
	if n := count(t, tx, "finding"); n != 1 {
		t.Fatalf("SOC session with tenant A sees %d findings, want 1", n)
	}
	if _, err := tx.Exec(ctx, "SELECT set_config('app.soc_tenants', $1, true)", f.tenantA.String()+","+f.tenantB.String()); err != nil {
		t.Fatal(err)
	}
	if n := count(t, tx, "finding"); n != 2 {
		t.Fatalf("SOC session with A,B sees %d findings, want 2", n)
	}
}

// AC5: finding_event is append-only for snupe_app.
func TestFindingEventAppendOnly(t *testing.T) {
	db := newDB(t)
	goose(t, db.owner, "up")
	f := seed(t, db)
	ctx := context.Background()
	c := connect(t, db.app)
	for _, stmt := range []string{
		"UPDATE finding_event SET reason = 'x'",
		"DELETE FROM finding_event",
		"UPDATE audit_log SET actor = 'x'",
		"DELETE FROM audit_log",
	} {
		tx := asTenant(t, c, f.tenantA)
		_, err := tx.Exec(ctx, stmt)
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "42501" {
			t.Errorf("%s: err = %v, want permission denied", stmt, err)
		}
		_ = tx.Rollback(ctx)
	}
	tx := asTenant(t, c, f.tenantA)
	if _, err := tx.Exec(ctx, `INSERT INTO finding_event (tenant_id, finding_id, actor_type, actor_id, from_state, to_state)
		VALUES ($1, $2, 'user', 'u1', 'open', 'confirmed')`, f.tenantA, f.findingA); err != nil {
		t.Fatalf("insert finding_event: %v", err)
	}
}

// Partitions are reachable only through the parent, which enforces RLS.
func TestPartitionsNotDirectlyAccessible(t *testing.T) {
	db := newDB(t)
	goose(t, db.owner, "up")
	seed(t, db)
	var part string
	if err := connect(t, db.owner).QueryRow(context.Background(),
		"SELECT inhrelid::regclass::text FROM pg_inherits WHERE inhparent = 'finding_event'::regclass LIMIT 1").Scan(&part); err != nil {
		t.Fatal(err)
	}
	for _, dsn := range []string{db.app, db.agent} {
		_, err := connect(t, dsn).Exec(context.Background(), "SELECT count(*) FROM "+part)
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "42501" {
			t.Errorf("direct read of %s: err = %v, want permission denied", part, err)
		}
	}
}

// A tenant session sees only its own tenant row; the platform role sees all.
func TestTenantRowIsolation(t *testing.T) {
	db := newDB(t)
	goose(t, db.owner, "up")
	f := seed(t, db)
	c := connect(t, db.app)
	if n := count(t, c, "tenant"); n != 0 {
		t.Errorf("no tenant set: sees %d tenant rows", n)
	}
	tx := asTenant(t, c, f.tenantA)
	var id uuid.UUID
	if err := tx.QueryRow(context.Background(), "SELECT id FROM tenant").Scan(&id); err != nil || id != f.tenantA {
		t.Errorf("tenant A sees tenant %v (%v)", id, err)
	}
	if n := count(t, connect(t, db.plat), "tenant"); n != 2 {
		t.Errorf("snupe_platform sees %d tenants, want 2", n)
	}
}

// audit_log: tenant rows per tenant, platform rows (tenant_id NULL) only for snupe_platform.
func TestAuditLogIsolation(t *testing.T) {
	db := newDB(t)
	goose(t, db.owner, "up")
	f := seed(t, db)
	ctx := context.Background()
	p := connect(t, db.plat)
	for _, tenant := range []any{f.tenantA, f.tenantB, nil} {
		if _, err := p.Exec(ctx, `INSERT INTO audit_log (tenant_id, actor, action, target, hash)
			VALUES ($1, 'u', 'role.assign', 'x', repeat('0', 64))`, tenant); err != nil {
			t.Fatal(err)
		}
	}
	if n := count(t, p, "audit_log"); n != 3 {
		t.Errorf("snupe_platform sees %d audit rows, want 3", n)
	}
	c := connect(t, db.app)
	if n := count(t, c, "audit_log"); n != 0 {
		t.Errorf("no tenant set: sees %d audit rows", n)
	}
	tx := asTenant(t, c, f.tenantA)
	if n := count(t, tx, "audit_log"); n != 1 {
		t.Errorf("tenant A sees %d audit rows, want 1", n)
	}
	_, err := tx.Exec(ctx, `INSERT INTO audit_log (tenant_id, actor, action, target, hash)
		VALUES ($1, 'u', 'x', 'x', repeat('0', 64))`, f.tenantB)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "42501" {
		t.Errorf("tenant A writes tenant B audit row: err = %v", err)
	}
}

// Platform role assignments (tenant_id NULL) are invisible to tenant sessions.
func TestPlatformRoleAssignmentsHidden(t *testing.T) {
	db := newDB(t)
	goose(t, db.owner, "up")
	f := seed(t, db)
	ctx := context.Background()
	if _, err := connect(t, db.plat).Exec(ctx, `INSERT INTO role_assignment (tenant_id, principal_type, principal_id, role, scope, created_by)
		VALUES (NULL, 'user', 'soc1', 'soc_analyst', 'platform', 'admin')`); err != nil {
		t.Fatal(err)
	}
	if n := count(t, asTenant(t, connect(t, db.app), f.tenantA), "role_assignment"); n != 0 {
		t.Errorf("tenant A sees %d role assignments, want 0", n)
	}
	if n := count(t, connect(t, db.plat), "role_assignment"); n != 1 {
		t.Errorf("snupe_platform sees %d role assignments, want 1", n)
	}
}

// Platform roles cannot be assigned at tenant or project scope, and tenant
// roles cannot be assigned at platform scope.
func TestRoleScopeConstraint(t *testing.T) {
	db := newDB(t)
	goose(t, db.owner, "up")
	f := seed(t, db)
	ctx := context.Background()
	tx := asTenant(t, connect(t, db.app), f.tenantA)
	for _, role := range []string{"platform_admin", "rule_author", "sre", "support", "soc_analyst"} {
		for _, scope := range []string{"tenant", "project:" + uuid.NewString()} {
			_, err := tx.Exec(ctx, "SAVEPOINT s")
			if err != nil {
				t.Fatal(err)
			}
			_, err = tx.Exec(ctx, `INSERT INTO role_assignment (tenant_id, principal_type, principal_id, role, scope, created_by)
				VALUES ($1, 'user', 'x', $2, $3, 'x')`, f.tenantA, role, scope)
			var pgErr *pgconn.PgError
			if !errors.As(err, &pgErr) || pgErr.Code != "23514" {
				t.Errorf("%s at %s: err = %v, want check violation", role, scope, err)
			}
			_, _ = tx.Exec(ctx, "ROLLBACK TO SAVEPOINT s")
		}
	}
	if _, err := tx.Exec(ctx, `INSERT INTO role_assignment (tenant_id, principal_type, principal_id, role, scope, created_by)
		VALUES ($1, 'group', 'sec-team', 'analyst', 'tenant', 'x')`, f.tenantA); err != nil {
		t.Fatalf("tenant role at tenant scope: %v", err)
	}
	_, err := connect(t, db.plat).Exec(ctx, `INSERT INTO role_assignment (tenant_id, principal_type, principal_id, role, scope, created_by)
		VALUES (NULL, 'user', 'x', 'analyst', 'platform', 'x')`)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23514" {
		t.Errorf("tenant role at platform scope: err = %v, want check violation", err)
	}
}

// snupe_app may change the tenant name and SOC access only.
func TestTenantColumnUpdates(t *testing.T) {
	db := newDB(t)
	goose(t, db.owner, "up")
	f := seed(t, db)
	ctx := context.Background()
	c := connect(t, db.app)
	tx := asTenant(t, c, f.tenantA)
	if _, err := tx.Exec(ctx, "UPDATE tenant SET name = 'A Corp', soc_access_enabled = true"); err != nil {
		t.Fatalf("allowed columns: %v", err)
	}
	for _, stmt := range []string{
		"UPDATE tenant SET deployment_class = 'dedicated'",
		"UPDATE tenant SET id = gen_random_uuid()",
		"UPDATE tenant SET created_at = now()",
	} {
		_, _ = tx.Exec(ctx, "SAVEPOINT s")
		_, err := tx.Exec(ctx, stmt)
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "42501" {
			t.Errorf("%s: err = %v, want permission denied", stmt, err)
		}
		_, _ = tx.Exec(ctx, "ROLLBACK TO SAVEPOINT s")
	}
	if _, err := connect(t, db.plat).Exec(ctx, "UPDATE tenant SET deployment_class = 'dedicated' WHERE id = $1", f.tenantB); err != nil {
		t.Fatalf("snupe_platform update deployment_class: %v", err)
	}
}
