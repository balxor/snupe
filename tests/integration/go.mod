module github.com/balxor/snupe/tests/integration

go 1.27.0

require (
	github.com/balxor/snupe/pkg/natsx v0.0.0
	github.com/google/uuid v1.6.0
	github.com/nats-io/nats.go v1.56.0
)

require (
	github.com/klauspost/compress v1.21.0 // indirect
	github.com/kr/pretty v0.3.1 // indirect
	github.com/nats-io/nkeys v0.5.1 // indirect
	github.com/nats-io/nuid v1.0.1 // indirect
	github.com/santhosh-tekuri/jsonschema/v6 v6.0.3 // indirect
	golang.org/x/crypto v0.61.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace github.com/balxor/snupe/pkg/natsx => ../../pkg/natsx
