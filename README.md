# Tendstead backend

Reusable backend components for independently hosted Tendstead applications.

The first components cover structured logging, health checks and private
metrics. Each application owns its domain logic and can run without a monitoring
service. Shared behavior belongs here with tests and small integration examples.

## HTTP lifecycle

Use `httpserver.Run(ctx, server, 10*time.Second)` for a plain HTTP listener.
The application supplies the address, handler, timeouts and cancellation signal.
Cancel the context to drain requests before closing database pools. A deadline
forces remaining connections closed and returns the shutdown error. Applications
with hijacked connections must handle their own protocol shutdown.

## Integrating a Go service

Use a registry per server. Keep the management mux private and leave its
listener disabled unless the operator configures a trusted network.

```go
reg := metrics.New()
appHandler := reg.Wrap(appMux)
management := http.NewServeMux()
management.Handle("GET /metrics", reg.Handler())
management.Handle("GET /healthz", health.Handler(0, nil))
management.Handle("GET /readyz", health.Handler(time.Second, pool.Ping))
```

Serve appHandler on the application listener. Place panic recovery inside
the instrumentation wrapper so recovered errors are counted. The standard
Go mux supplies route patterns. Other routers without a registered pattern
report unmatched requests together. Never assign raw URLs to Request.Pattern.
Register additional Prometheus collectors with reg.Register and keep labels
bounded. Attach service and instance labels in the scraper.

Use logging.New(os.Stdout, name, version, slog.LevelInfo) for JSON Lines.
Pass constant messages and classified event names. The logger filters
attribute keys but cannot remove sensitive values from free text. Never
include credentials, user input, raw errors or file paths in messages.

Run `make check` for formatting, vet, race tests and module verification.
This module produces no container image. Track issues in the Tendstead
Roadmap repository. Consumers should pin a reviewed module revision.

For the standard HTTP defaults, use the following before starting a server.

```go
stopMetrics := metrics.Attach(server, os.Getenv("TENDSTEAD_METRICS_ADDR"))
defer stopMetrics()
```

The empty default leaves the handler unchanged. Supply an explicit loopback
or private IP and port. Wildcard binds and hostnames are rejected. Only use
a trusted network with access restricted to the collector. No authentication
is provided. A listener failure logs a warning and leaves the app running.
Use New and Register directly when supplying custom metrics.

## Release the Go module

After review and merge, open **Actions → Release Go module → Run workflow**
on `main`. Choose `minor` for the first release (`v0.1.0`). Later, choose
`patch` for fixes, `minor` for new features, or `major` when committing to
the v1 API. Moving to v2 requires a module path change.

The workflow runs the same checks as a pull request before tagging the
tested commit and publishing GitHub release notes. The tag is immediately
available to Go consumers. If publication fails, rerun the original run
to reuse its version. A fresh dispatch allocates another version.

Consumers can select a published version with
`go get github.com/tendstead/backend@v0.1.0` and then run `go mod tidy`.
