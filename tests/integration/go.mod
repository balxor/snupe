module github.com/balxor/snupe/tests/integration

go 1.24

require (
	github.com/balxor/snupe/pkg/natsx v0.0.0
	github.com/google/uuid v1.6.0
	github.com/nats-io/nats.go v1.45.0
)

require (
	github.com/klauspost/compress v1.18.0 // indirect
	github.com/kr/text v0.2.0 // indirect
	github.com/nats-io/nkeys v0.4.11 // indirect
	github.com/nats-io/nuid v1.0.1 // indirect
	github.com/santhosh-tekuri/jsonschema/v6 v6.0.2 // indirect
	golang.org/x/crypto v0.41.0 // indirect
	golang.org/x/sys v0.35.0 // indirect
	golang.org/x/text v0.28.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace github.com/balxor/snupe/pkg/natsx => ../../pkg/natsx
