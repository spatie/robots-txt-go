---
title: Testing
weight: 90
---

Run `go test -race ./...` to execute the tests and examples. Run `go vet ./...` for static checks and `go mod tidy -diff` to check dependency metadata. Format code with `gofmt -w .`.

Tests cover weighted allow/disallow rules, wildcard and anchored paths, queries, user-agent selection, repeated groups, diagnostic reasons, fractional crawl delays, meta tags and headers. HTTP tests use disposable HTTP and HTTPS servers to exercise discovery, redirects, source failures, repeated headers, custom clients, custom policies and cancellation. No public service or external test server is required.

CI runs formatting, module checks, vet and race-enabled tests on Linux, macOS and Windows. `ExampleParseTxt` is an executable public usage example.

The initial port was also validated against 83,424 PHP-generated assertions from the Rust port's `tests/fixtures/php.json`. Those fixtures reference PHP source commit `df0f6c8cdaa6565d9413db30b4a321a15cbd529e`, which was still the current PHP source when ported. They cover rule decisions, diagnostic reasons, delays, meta tags and headers. The Go repository keeps focused contract tests rather than duplicating the 11 MB fixture export.
