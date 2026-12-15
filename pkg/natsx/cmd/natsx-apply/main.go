// Command natsx-apply creates or updates the JetStream streams in a
// definitions file.
//
//	go run ./pkg/natsx/cmd/natsx-apply -f deploy/nats/streams.yaml -replicas 1
//
// The server URL comes from SNUPE_NATS_URL (default nats://127.0.0.1:4222).
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	"github.com/balxor/snupe/pkg/natsx"
)

func main() {
	file := flag.String("f", "deploy/nats/streams.yaml", "stream definitions")
	replicas := flag.Int("replicas", 3, "replicas per stream (1 for local)")
	flag.Parse()
	if err := run(*file, *replicas); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(file string, replicas int) error {
	url := os.Getenv("SNUPE_NATS_URL")
	if url == "" {
		url = nats.DefaultURL
	}
	f, err := os.Open(filepath.Clean(file)) //nolint:gosec // G304: path given by the operator
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	defs, err := natsx.LoadStreams(f)
	if err != nil {
		return err
	}
	nc, err := nats.Connect(url)
	if err != nil {
		return err
	}
	defer nc.Close()
	js, err := jetstream.New(nc)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := natsx.EnsureStreams(ctx, js, defs, replicas); err != nil {
		return err
	}
	for _, d := range defs {
		fmt.Printf("stream %s ok\n", d.Name)
	}
	return nil
}
