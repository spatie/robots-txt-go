---
title: Introduction
weight: 1
---

Determine if a page may be crawled from robots.txt, robots meta tags and robot headers.

This is the Go port of [spatie/robots-txt](https://github.com/spatie/robots-txt). It includes robots.txt rules and crawl delays, robots meta tags, X-Robots-Tag headers, and a checker that combines them.

```go
txt := robots.ParseTxt("User-agent: *\nDisallow: /admin\nCrawl-delay: 1.5")
txt.Allows("/admin", "google") // false
txt.CrawlDelay() // "1.5", true
```

Examples use `import "github.com/spatie/robots-txt-go"`, whose package name is `robots`.

Start with [installation and setup](installation-and-setup.md), then read [usage](usage.md).
