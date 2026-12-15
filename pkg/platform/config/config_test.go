package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

type sample struct {
	DSN      string        `env:"SNUPE_T_DSN" required:"true"`
	Port     int           `env:"SNUPE_T_PORT" default:"8080"`
	Debug    bool          `env:"SNUPE_T_DEBUG"`
	Timeout  time.Duration `env:"SNUPE_T_TIMEOUT" default:"30s"`
	Ratio    float64       `env:"SNUPE_T_RATIO" default:"0.5"`
	Max      int64         `env:"SNUPE_T_MAX" default:"10"`
	Brokers  []string      `env:"SNUPE_T_BROKERS"`
	ignored  string        `env:"SNUPE_T_IGNORED"` //nolint:unused // proves unexported fields are skipped
	Untagged string
}

func TestLoadDefaultsAndValues(t *testing.T) {
	t.Setenv("SNUPE_T_DSN", "postgres://x")
	t.Setenv("SNUPE_T_DEBUG", "true")
	t.Setenv("SNUPE_T_BROKERS", "a:4222, b:4222,,")
	var c sample
	if err := Load(&c); err != nil {
		t.Fatal(err)
	}
	if c.DSN != "postgres://x" || c.Port != 8080 || !c.Debug || c.Timeout != 30*time.Second ||
		c.Ratio != 0.5 || c.Max != 10 || !reflect.DeepEqual(c.Brokers, []string{"a:4222", "b:4222"}) {
		t.Fatalf("unexpected config: %+v", c)
	}
}

// AC4: NAME_FILE wins over NAME.
func TestFilePreferredOverPlain(t *testing.T) {
	p := filepath.Join(t.TempDir(), "dsn")
	if err := os.WriteFile(p, []byte("postgres://from-file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SNUPE_T_DSN", "postgres://from-env")
	t.Setenv("SNUPE_T_DSN_FILE", p)
	var c sample
	if err := Load(&c); err != nil {
		t.Fatal(err)
	}
	if c.DSN != "postgres://from-file" {
		t.Fatalf("DSN = %q, want file content", c.DSN)
	}
}

func TestErrorsCollected(t *testing.T) {
	t.Setenv("SNUPE_T_DSN_FILE", filepath.Join(t.TempDir(), "missing"))
	t.Setenv("SNUPE_T_PORT", "eighty")
	t.Setenv("SNUPE_T_DEBUG", "maybe")
	t.Setenv("SNUPE_T_TIMEOUT", "soon")
	t.Setenv("SNUPE_T_RATIO", "half")
	t.Setenv("SNUPE_T_MAX", "x")
	var c sample
	err := Load(&c)
	if err == nil {
		t.Fatal("want error")
	}
	for _, name := range []string{"SNUPE_T_DSN_FILE", "SNUPE_T_PORT", "SNUPE_T_DEBUG", "SNUPE_T_TIMEOUT", "SNUPE_T_RATIO", "SNUPE_T_MAX"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("error does not mention %s: %v", name, err)
		}
	}
}

func TestRequired(t *testing.T) {
	var c sample
	err := Load(&c)
	if err == nil || !strings.Contains(err.Error(), "SNUPE_T_DSN is required") {
		t.Fatalf("err = %v", err)
	}
}

func TestBadTargets(t *testing.T) {
	if err := Load(sample{}); err == nil {
		t.Error("non-pointer accepted")
	}
	type bad struct {
		M map[string]string `env:"SNUPE_T_MAP"`
		N []int             `env:"SNUPE_T_INTS"`
	}
	t.Setenv("SNUPE_T_MAP", "a")
	t.Setenv("SNUPE_T_INTS", "1")
	if err := Load(&bad{}); err == nil || !strings.Contains(err.Error(), "unsupported") {
		t.Errorf("err = %v", err)
	}
}
