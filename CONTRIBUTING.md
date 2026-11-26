# Contributing

Open pull requests against `v0`. For changes to raster operations, include
a small mask and the expected result in a regression test.

Run the tests with a standalone Go toolchain.

```sh
GOWORK=off CGO_ENABLED=0 go test ./...
GOWORK=off go test -race ./...
```

See the [code of conduct](CODE_OF_CONDUCT.md).
