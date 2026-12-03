---
title: Usage
weight: 3
---

```go
import (
    "context"

    "github.com/spatie/robots-txt-go"
)

func mayIndex(ctx context.Context, url string) (bool, error) {
    checker := robots.Robots{}
    return checker.MayIndex(ctx, url)
}
```

Use `MayFollowOn(ctx, url)` to determine whether links on the page may be followed. Both methods return an error if the page cannot be read.

You can also parse robots.txt content directly:

```go
func allowsAdmin() bool {
    txt := robots.ParseTxt(`
      User-agent: *
      Disallow: /admin
      Crawl-delay: 1.5
    `)
    return txt.Allows("/admin", "google") // false
}
```

`txt.WhyDisallows("/admin", "google")[0].UserAgent` is `"*"`. `txt.CrawlDelay()` returns `"1.5", true`. The boolean tells you whether a delay was specified.

You can also specify a user agent:

```go
func mayIndexAsAgent(ctx context.Context, url string) (bool, error) {
    checker := robots.Robots{UserAgent: "UserAgent007"}
    return checker.MayIndex(ctx, url)
}
```

By default, `Robots` will look for a `robots.txt` file on `https://host.com/robots.txt`. Another location can be specified like so:

```go
func withCustomTxt(ctx context.Context, url string) (bool, error) {
    checker := robots.Robots{}
    txt, err := checker.ReadTxt(ctx, "https://www.spatie.be/robots-custom.txt")
    if err != nil {
        return false, err
    }
    checker.Txt = txt
    return checker.MayIndex(ctx, url)
}
```

Pass `"public/robots.txt"` to read a local file instead. `ReadTxt` returns loading errors. During automatic discovery, an unreadable robots.txt allows crawling, but context cancellation is still returned.

Set `Client` to your own `*http.Client` to customize HTTP requests. Only fetch URLs you trust, as the package does not block private network destinations.
