### List Go Test :
- 1-basic : basic go test
- 2-benchmark : go benchmark 
- 3-mock-db : mock db result
- 4-mock-http : mock http response
- 5-mock-grpc : mock grpc response

### How to run

Packages `3-mock-db`, `4-mock-http` and `5-mock-grpc` depend on private internal
modules (`github.com/tokopedia/tdk`, `github.com/tokopedia/grpc`). They do not
build outside that environment, so `go build ./...` and `go test ./...` fail.
Their source is still readable as examples of mocking a DB, HTTP and gRPC.

These commands work without any private access:

```sh
# unit tests
go test ./1-basic/... ./2-benchmark/...

# benchmarks
go test -run '^$' -bench . ./2-benchmark/...

# example program
go run .
```
