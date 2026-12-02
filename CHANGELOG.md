# Changelog

All notable changes will be documented here.

## v0.1.0 - 2026-12-02

- Initial Go port of spatie/robots-txt, using spatie/robots-txt-rust as a reference.
- Parse robots.txt rules, user-agent groups, crawl delays and disallow reasons.
- Inspect robots meta tags and X-Robots-Tag headers.
- Check pages with context cancellation, injectable HTTP clients and replaceable robots.txt policies.
- Include documentation and cross-platform CI.
