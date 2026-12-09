# Parse `robots.txt`, `robots` meta and headers

[![Latest version](https://img.shields.io/github/v/release/spatie/robots-txt-go?style=flat-square)](https://github.com/spatie/robots-txt-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/robots-txt-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/robots-txt-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/robots-txt-go.svg)](https://pkg.go.dev/github.com/spatie/robots-txt-go)

Determine if a page may be crawled from robots.txt, robots meta tags and robot headers.

## Support us

[<img src="https://spatie.be/github-ad-image/robots-txt-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/robots-txt-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

Requires Go 1.27 or newer. You can install the package with Go:

```sh
go get github.com/spatie/robots-txt-go@v0.1.1
```

## Usage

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

Use `MayFollowOn(ctx, url)` to check whether links may be followed. You can also parse robots.txt content directly:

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

`txt.WhyDisallows("/admin", "google")[0].UserAgent` is `"*"`. `txt.CrawlDelay()` returns `"1.5", true`.

User-agent groups match case-insensitive product tokens, so `GPTBot`, `GPTBot/1.0` and `GPTBot/2.0 (+https://example.com/bot)` select the same group. Repeated groups combine their rules. A named group uses only its own Allow and Disallow rules, even when it is empty. Agents without a matching group use the global `*` rules.

The parser accepts LF, CRLF, CR and mixed line endings, tabs after colons, and trailing `#` comments. Percent-encoded `%23` remains part of a rule.

You can also specify a user agent with `robots.Robots{UserAgent: "UserAgent007"}`.

By default, `Robots` will look for a `robots.txt` file on `https://host.com/robots.txt`. To use another location, load it with `checker.ReadTxt(ctx, source)`, check the error, and assign the result to `checker.Txt`. The source can be an HTTP(S) URL or a local path such as `"public/robots.txt"`.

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
