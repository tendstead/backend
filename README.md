# Tendstead backend

Reusable backend components for independently hosted Tendstead applications.

The first components cover structured logging, health checks and private
metrics. Each application owns its domain logic and can run without a monitoring
service. Shared behavior belongs here with tests and small integration examples.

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
