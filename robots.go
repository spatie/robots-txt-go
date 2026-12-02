package robots

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// Policy permits replacing robots.txt decisions with application behavior.
// Txt implements Policy.
type Policy interface{ Allows(string, ...string) bool }

// Robots checks robots.txt, meta tags and response headers together.
// The zero value is ready to use. Configure fields before concurrent use.
type Robots struct {
	UserAgent string
	Client    *http.Client
	Txt       Policy
}

var defaultClient = &http.Client{Timeout: 60 * time.Second}

func (r Robots) read(ctx context.Context, source, agent string) ([]byte, http.Header, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	if !strings.HasPrefix(strings.ToLower(source), "http://") && !strings.HasPrefix(strings.ToLower(source), "https://") {
		data, err := os.ReadFile(source)
		if err != nil {
			return nil, nil, fmt.Errorf("read source %q: %w", source, err)
		}
		return data, nil, ctx.Err()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, source, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("read source %q: %w", source, err)
	}
	req.Header.Set("User-Agent", agent)
	client := r.Client
	if client == nil {
		client = defaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("read source %q: %w", source, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, nil, fmt.Errorf("read source %q: HTTP %s", source, resp.Status)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("read source %q: %w", source, err)
	}
	return data, resp.Header, nil
}

// ReadTxt loads robots.txt from a file or HTTP(S) URL. Unlike PHP's fail-open
// reader, it returns errors explicitly. MayIndex retains fail-open discovery.
func (r Robots) ReadTxt(ctx context.Context, source string) (*Txt, error) {
	data, _, err := r.read(ctx, source, "spatie/robots-txt")
	if err != nil {
		return nil, err
	}
	return ParseTxt(string(data)), nil
}

// ReadMeta reads a file or HTTP(S) response and parses its meta tag.
func (r Robots) ReadMeta(ctx context.Context, source string) (Meta, error) {
	data, _, err := r.read(ctx, source, "spatie/robots-txt")
	return ParseMeta(string(data)), err
}

// ReadHeaders reads a source and parses its response headers. Files have none.
func (r Robots) ReadHeaders(ctx context.Context, source string) (Headers, error) {
	_, headers, err := r.read(ctx, source, "spatie/robots-txt")
	return ParseHeaders(headers), err
}

// MayIndex checks robots.txt first and avoids fetching a denied page.
// An optional agent overrides rule selection only, not the HTTP User-Agent.
// As in PHP, combined checks use global response headers.
func (r Robots) MayIndex(ctx context.Context, source string, userAgent ...string) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	agent := r.UserAgent
	if len(userAgent) > 0 {
		agent = userAgent[0]
	}
	txt := r.Txt
	if txt == nil {
		u, err := url.Parse(source)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return false, fmt.Errorf("invalid page URL %q", source)
		}
		robotsURL := &url.URL{Scheme: u.Scheme, Host: u.Host, Path: "/robots.txt"}
		parsed, err := r.ReadTxt(ctx, robotsURL.String())
		if err != nil {
			if ctx.Err() != nil {
				return false, ctx.Err()
			}
			parsed = ParseTxt("")
		}
		txt = parsed
	}
	if !txt.Allows(source, agent) {
		return false, nil
	}
	meta, headers, err := r.page(ctx, source)
	return err == nil && meta.MayIndex() && headers.MayIndex(), err
}

// MayFollowOn checks page meta and global headers, without consulting robots.txt.
func (r Robots) MayFollowOn(ctx context.Context, source string) (bool, error) {
	meta, headers, err := r.page(ctx, source)
	return err == nil && meta.MayFollow() && headers.MayFollow(), err
}

func (r Robots) page(ctx context.Context, source string) (Meta, Headers, error) {
	agent := r.UserAgent
	if agent == "" {
		agent = "spatie/robots-txt"
	}
	data, headers, err := r.read(ctx, source, agent)
	return ParseMeta(string(data)), ParseHeaders(headers), err
}
