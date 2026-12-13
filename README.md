### List Go Test :
- 1-basic : basic go test
- 2-benchmark : go benchmark 
- 3-mock-db : mock db result (`pgx` + `pgxmock`)
- 4-mock-http : mock http response (`net/http` + `httptest`)
- 5-mock-grpc : mock grpc response (`grpc` + `gomock`)

### How to run

No database, network service or private module is needed; all dependencies are mocked.

```sh
# unit tests
go test ./...

# benchmarks
go test -run '^$' -bench . ./2-benchmark/...

# example program
go run .
```

To regenerate the gRPC code and mock, install `protoc`, `protoc-gen-go` and
`protoc-gen-go-grpc`, then run `go generate ./5-mock-grpc/...`.
