# Parse `robots.txt`, `robots` meta and headers

[![Latest version](https://img.shields.io/github/v/release/spatie/robots-txt-go?style=flat-square)](https://github.com/spatie/robots-txt-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/robots-txt-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/robots-txt-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/robots-txt-go.svg)](https://pkg.go.dev/github.com/spatie/robots-txt-go)

Determine if a page may be crawled from robots.txt, robots meta tags and robot headers.

This is the Go port of [spatie/robots-txt](https://github.com/spatie/robots-txt).

## Support us

[<img src="https://spatie.be/github-ad-image/robots-txt-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/robots-txt-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

Requires Go 1.27 or newer. You can install the package with Go:

```sh
go get github.com/spatie/robots-txt-go@v0.1.0
```

## Usage

```go
import "github.com/spatie/robots-txt-go"

txt := robots.ParseTxt(`
  User-agent: *
  Disallow: /admin
  Crawl-delay: 1.5
`)
txt.Allows("/admin", "google") // false
reason := txt.WhyDisallows("/admin", "google")[0]
// reason.UserAgent is "*" and reason.BasePath is "/admin".
txt.CrawlDelay() // "1.5", true
```

Use `robots.Robots{}` to check a page with `MayIndex(ctx, url)` or `MayFollowOn(ctx, url)`. Set `UserAgent`, `Client` or `Txt` to customize the checker.

See the [documentation](https://spatie.be/docs/robots-txt-go/v1/introduction).

## Testing

```sh
go test -race ./...
```

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details. Coding agents should read [AGENTS.md](AGENTS.md) and load the relevant skills in `.agents/skills/`.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Brent Roose](https://github.com/brendt)
- [Freek Van der Herten](https://github.com/freekmurze)
- [All Contributors](https://github.com/spatie/robots-txt-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
