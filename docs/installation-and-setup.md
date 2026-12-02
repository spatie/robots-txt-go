---
title: Installation and setup
weight: 2
---

Requires Go 1.27 or newer. You can install the package with Go:

```sh
go get github.com/spatie/robots-txt-go@v0.1.0
```

No external executables, PHP runtime or third-party Go dependencies are required. HTTP convenience methods use the standard library with certificate-verified HTTPS. Parsing supplied content does not access the network or filesystem.
