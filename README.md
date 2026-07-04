# goserve

A zero-config static file HTTP server.

## Install

```sh
go install ./...
```

Or build a local binary:

```sh
go build -o goserve .
```

## Usage

```sh
goserve                        # serve . on :8080
goserve -dir ./public -addr :3000
```

## License

MIT
