package robots

import (
	"net/http"
	"regexp"
	"strings"
)

// Meta contains directives from the first PHP-compatible robots meta tag.
type Meta struct{ noindex, nofollow bool }

var metaPattern = regexp.MustCompile(`(?is)<meta name=("|')robots("|').*?>`)

// ParseMeta inspects the first tag starting with <meta name="robots".
// Single quotes and mixed case work. Attribute reordering does not match.
// Only noindex and nofollow substrings are checked, not the none shorthand.
func ParseMeta(html string) Meta {
	tag := strings.ToLower(metaPattern.FindString(html))
	return Meta{strings.Contains(tag, "noindex"), strings.Contains(tag, "nofollow")}
}

// Noindex reports the noindex directive.
func (m Meta) Noindex() bool { return m.noindex }

// Nofollow reports the nofollow directive.
func (m Meta) Nofollow() bool { return m.nofollow }

// MayIndex reports whether indexing is permitted.
func (m Meta) MayIndex() bool { return !m.noindex }

// MayFollow reports whether following links is permitted.
func (m Meta) MayFollow() bool { return !m.nofollow }

type directives struct{ noindex, nofollow, none bool }

// Headers contains global and agent-specific X-Robots-Tag directives.
// Agent keys are case-sensitive. The last value for an agent replaces earlier
// values, and agent-specific values replace rather than combine with globals.
type Headers struct{ agents map[string]directives }

// ParseHeaders parses net/http headers, retaining repeated values in order.
func ParseHeaders(headers http.Header) Headers {
	h := Headers{agents: map[string]directives{}}
	for name, values := range headers {
		if !strings.EqualFold(name, "X-Robots-Tag") {
			continue
		}
		for _, value := range values {
			parts := strings.Split(value, ":")
			agent := "*"
			if len(parts) == 2 {
				agent = strings.TrimSpace(parts[0])
			}
			options := strings.ToLower(parts[len(parts)-1])
			h.agents[agent] = directives{strings.Contains(options, "noindex"), strings.Contains(options, "nofollow"), strings.Contains(options, "none")}
		}
	}
	return h
}

func (h Headers) forAgent(userAgent []string) directives {
	agent := "*"
	if len(userAgent) > 0 {
		agent = userAgent[0]
	}
	if d, ok := h.agents[agent]; ok {
		return d
	}
	return h.agents["*"]
}

// Noindex reports noindex for an agent, falling back to global directives.
func (h Headers) Noindex(userAgent ...string) bool { return h.forAgent(userAgent).noindex }

// Nofollow reports nofollow for an agent, falling back to global directives.
func (h Headers) Nofollow(userAgent ...string) bool { return h.forAgent(userAgent).nofollow }

// None reports the none shorthand for an agent, falling back to global directives.
func (h Headers) None(userAgent ...string) bool { return h.forAgent(userAgent).none }

// MayIndex reports whether indexing is permitted. Omit userAgent for global directives.
func (h Headers) MayIndex(userAgent ...string) bool {
	d := h.forAgent(userAgent)
	return !d.none && !d.noindex
}

// MayFollow reports whether following links is permitted. Omit userAgent for global directives.
func (h Headers) MayFollow(userAgent ...string) bool {
	d := h.forAgent(userAgent)
	return !d.none && !d.nofollow
}
