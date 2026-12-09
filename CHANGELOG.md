# Changelog

All notable changes will be documented here.

## v0.1.1 - 2026-12-09

- Match user-agent product tokens in group names and request headers, preserving punctuation.
- Combine repeated groups and select Allow and Disallow rules from the same group.
- Normalize user agents in crawl delays and disallow reasons.
- Parse trailing comments, tabs after colons, CR and mixed line endings while preserving percent-encoded hashes.
- Port regression coverage from spatie/robots-txt PRs #93, #94 and #95.

## v0.1.0 - 2026-12-02

- Initial Go port of spatie/robots-txt, using spatie/robots-txt-rust as a reference.
- Parse robots.txt rules, user-agent groups, crawl delays and disallow reasons.
- Inspect robots meta tags and X-Robots-Tag headers.
- Check pages with context cancellation, injectable HTTP clients and replaceable robots.txt policies.
- Include documentation and cross-platform CI.
