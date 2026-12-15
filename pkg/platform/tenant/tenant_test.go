package tenant

import (
	"context"
	"errors"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestFromContext(t *testing.T) {
	if _, err := FromContext(context.Background()); !errors.Is(err, ErrNoTenant) {
		t.Fatalf("empty context: err = %v, want ErrNoTenant", err)
	}
	if _, err := FromContext(WithID(context.Background(), uuid.Nil)); !errors.Is(err, ErrNoTenant) {
		t.Fatalf("nil id: err = %v, want ErrNoTenant", err)
	}
	id := uuid.New()
	got, err := FromContext(WithID(context.Background(), id))
	if err != nil || got != id {
		t.Fatalf("got %v, %v; want %v", got, err, id)
	}
}

func TestParse(t *testing.T) {
	if _, err := Parse("not-a-uuid"); err == nil {
		t.Error("invalid id accepted")
	}
	if _, err := Parse(uuid.Nil.String()); !errors.Is(err, ErrNoTenant) {
		t.Error("nil id accepted")
	}
	id := uuid.New()
	if got, err := Parse(id.String()); err != nil || got != id {
		t.Errorf("Parse = %v, %v", got, err)
	}
}

// AC2: the package must not offer a way to read a tenant from a request.
func TestNoHTTPImport(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	for _, e := range entries {
		n := e.Name()
		if !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, n, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range f.Imports {
			if p := strings.Trim(imp.Path.Value, `"`); strings.HasPrefix(p, "net/http") {
				t.Errorf("%s imports %s", n, p)
			}
		}
	}
}
