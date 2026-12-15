// Package config loads service configuration from environment variables.
//
// Fields are tagged `env:"NAME"`, with optional `default:"value"` and
// `required:"true"`. For every NAME the loader first checks NAME_FILE: if it
// is set, the file content (trailing newline removed) is used and the plain
// NAME variable is ignored. Secrets mounted by External Secrets Operator use
// this path.
//
// Supported field types: string, bool, int, int64, float64, time.Duration
// and []string (comma separated).
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// Lookup returns the value of name, preferring the file named by name_FILE.
func Lookup(name string) (string, bool, error) {
	if path, ok := os.LookupEnv(name + "_FILE"); ok && path != "" {
		// The path comes from the deployment (ESO mount), not from user input.
		b, err := os.ReadFile(filepath.Clean(path)) //nolint:gosec // G304: operator-controlled path
		if err != nil {
			return "", false, fmt.Errorf("config: %s_FILE: %w", name, err)
		}
		return strings.TrimRight(string(b), "\r\n"), true, nil
	}
	v, ok := os.LookupEnv(name)
	return v, ok, nil
}

// Load fills the tagged fields of the struct pointed to by dst.
// All problems are collected and returned together.
func Load(dst any) error {
	rv := reflect.ValueOf(dst)
	if rv.Kind() != reflect.Pointer || rv.Elem().Kind() != reflect.Struct {
		return errors.New("config: Load needs a pointer to a struct")
	}
	v := rv.Elem()
	t := v.Type()
	var errs []error
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		name, ok := f.Tag.Lookup("env")
		if !ok || !f.IsExported() {
			continue
		}
		raw, set, err := Lookup(name)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if !set || raw == "" {
			if d, ok := f.Tag.Lookup("default"); ok {
				raw, set = d, true
			}
		}
		if !set || raw == "" {
			if f.Tag.Get("required") == "true" {
				errs = append(errs, fmt.Errorf("config: %s is required", name))
			}
			continue
		}
		if err := assign(v.Field(i), raw); err != nil {
			errs = append(errs, fmt.Errorf("config: %s: %w", name, err))
		}
	}
	return errors.Join(errs...)
}

var durationType = reflect.TypeOf(time.Duration(0))

func assign(fv reflect.Value, raw string) error {
	if fv.Type() == durationType {
		d, err := time.ParseDuration(raw)
		if err != nil {
			return err
		}
		fv.SetInt(int64(d))
		return nil
	}
	switch fv.Kind() {
	case reflect.String:
		fv.SetString(raw)
	case reflect.Bool:
		b, err := strconv.ParseBool(raw)
		if err != nil {
			return err
		}
		fv.SetBool(b)
	case reflect.Int, reflect.Int64:
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return err
		}
		fv.SetInt(n)
	case reflect.Float64:
		n, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return err
		}
		fv.SetFloat(n)
	case reflect.Slice:
		if fv.Type().Elem().Kind() != reflect.String {
			return fmt.Errorf("unsupported type %s", fv.Type())
		}
		parts := strings.Split(raw, ",")
		out := make([]string, 0, len(parts))
		for _, p := range parts {
			if p = strings.TrimSpace(p); p != "" {
				out = append(out, p)
			}
		}
		fv.Set(reflect.ValueOf(out))
	default:
		return fmt.Errorf("unsupported type %s", fv.Type())
	}
	return nil
}
