// Package robots parses robots.txt, robots meta tags and X-Robots-Tag headers.
package robots

import "strings"

// Disallow describes a literal disallow entry for a user-agent group.
type Disallow struct {
	UserAgent string
	BasePath  string
}

type rule string

type group struct {
	agent             string
	allows, disallows []rule
	delay             string
	hasDelay          bool
}

// Txt contains parsed rules. Its zero value allows all paths.
// Configuration methods return copies, so parsed values can be shared by goroutines.
type Txt struct {
	content               string
	groups                []group
	partial, ignoreGlobal bool
}

// ParseTxt parses literal content without I/O. Repeated agent groups combine rules.
func ParseTxt(content string) *Txt {
	t := &Txt{content: content}
	var agents, delayAgents []int
	seenRule, agentList := false, false
	for _, line := range strings.FieldsFunc(content, func(r rune) bool { return r == '\r' || r == '\n' }) {
		line, _, _ = strings.Cut(line, "#")
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "user-agent") {
			if seenRule {
				agents = nil
				seenRule = false
			}
			if !agentList {
				delayAgents = nil
				agentList = true
			}
			agent := productToken(strings.Trim(strings.ReplaceAll(lower, "user-agent", ""), ": \t"))
			i := 0
			for i < len(t.groups) && t.groups[i].agent != agent {
				i++
			}
			if i == len(t.groups) {
				t.groups = append(t.groups, group{agent: agent})
			}
			agents = append(agents, i)
			delayAgents = append(delayAgents, i)
			continue
		}
		agentList = false
		directive := strings.ReplaceAll(lower, " ", "")
		isDisallow := strings.Trim(prefix(directive, 8), ": ") == "disallow"
		isAllow := strings.Trim(prefix(directive, 6), ": ") == "allow"
		if isAllow || isDisallow {
			seenRule = true
		}
		for _, i := range agents {
			// Preserve PHP's treatment of non-rule directives as literal paths.
			if !isAllow {
				t.groups[i].disallows = append(t.groups[i].disallows, rule(suffix(line, 8)))
			}
			if !isDisallow {
				t.groups[i].allows = append(t.groups[i].allows, rule(suffix(line, 6)))
			}
		}
		if strings.Trim(prefix(directive, 11), ": ") == "crawl-delay" {
			for _, i := range delayAgents {
				t.groups[i].delay = suffix(line, 11)
				t.groups[i].hasDelay = true
			}
		}
	}
	return t
}

func prefix(s string, n int) string {
	if len(s) < n {
		return s
	}
	return s[:n]
}
func suffix(s string, n int) string {
	if len(s) < n {
		return ""
	}
	return strings.Trim(s[n:], ": \t")
}

func (r rule) matches(path string) bool {
	if r == "" {
		return false
	}
	anchored := strings.HasSuffix(string(r), "$")
	pattern := strings.TrimSuffix(string(r), "$")
	p, s, star, retry := 0, 0, -1, 0
	for {
		if p == len(pattern) && (!anchored || s == len(path)) {
			return true
		}
		switch {
		case p < len(pattern) && pattern[p] == '*':
			star, retry = p, s
			p++
		case p < len(pattern) && s < len(path) && pattern[p] == path[s]:
			p++
			s++
		case star >= 0 && retry < len(path) && path[retry] != '\n':
			retry++
			s, p = retry, star+1
		default:
			// PHP's end anchor also matches immediately before a final newline.
			return anchored && p == len(pattern) && path[s:] == "\n"
		}
	}
}

// Content returns the unmodified source.
func (t Txt) Content() string { return t.content }

// WithPartialMatches combines contained agent names and the global group.
func (t Txt) WithPartialMatches() *Txt { t.partial = true; return &t }

// ExactMatchesOnly restores product-token matching with global fallback.
func (t Txt) ExactMatchesOnly() *Txt { t.partial = false; return &t }

// IgnoreGlobalGroup excludes wildcard rules and delays.
func (t Txt) IgnoreGlobalGroup() *Txt { t.ignoreGlobal = true; return &t }

// IncludeGlobalGroup restores wildcard rules and delays.
func (t Txt) IncludeGlobalGroup() *Txt { t.ignoreGlobal = false; return &t }

func agentName(agents []string) string {
	if len(agents) == 0 {
		return "*"
	}
	return strings.ToLower(strings.TrimSpace(agents[0]))
}

func productToken(agent string) string {
	if i := strings.IndexAny(agent, "/ \t\r\n\v\f"); i > 0 {
		return agent[:i]
	}
	return agent
}

func (t Txt) groupFor(agent string) string {
	token := productToken(agent)
	for _, g := range t.groups {
		if g.agent == token {
			return token
		}
	}
	return "*"
}

func (t Txt) rules(agent string, allow bool) []rule {
	if !t.partial {
		agent = t.groupFor(agent)
	}
	var partial []rule
	for _, g := range t.groups {
		if t.ignoreGlobal && g.agent == "*" {
			continue
		}
		rules := g.disallows
		if allow {
			rules = g.allows
		}
		if !t.partial && g.agent == agent {
			return rules
		}
		if t.partial && (g.agent == "*" || strings.Contains(agent, g.agent)) {
			partial = append(partial, rules...)
		}
	}
	return partial
}

func requestURI(source string) string {
	path, _, _ := strings.Cut(source, "#")
	if scheme, rest, ok := strings.Cut(path, ":"); ok && scheme != "" && strings.IndexFunc(scheme, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("+.-", r))
	}) == -1 {
		path = rest
	}
	if rest, ok := strings.CutPrefix(path, "//"); ok {
		i := strings.IndexAny(rest, "/?")
		if i == -1 {
			return "/"
		}
		path = rest[i:]
		if path[0] == '?' {
			path = "/" + path
		}
	}
	return path
}

func weight(path string, rules []rule) int {
	w := 0
	for _, r := range rules {
		if len(r) > w && r.matches(path) {
			w = len(r)
		}
	}
	return w
}

// Allows checks a URL or path, including its query but excluding its fragment.
// Omit userAgent to use "*". The longest rule wins, with allows winning ties.
func (t Txt) Allows(source string, userAgent ...string) bool {
	agent := agentName(userAgent)
	allows := t.rules(agent, true)
	for _, r := range allows {
		if string(r) == source {
			return true
		}
	}
	path := requestURI(source)
	denied := weight(path, t.rules(agent, false))
	return denied == 0 || weight(path, allows) >= denied
}

// CrawlDelay returns a product token's delay with global fallback, preserving fractions.
// The boolean distinguishes a missing directive from an explicitly empty one.
func (t Txt) CrawlDelay(userAgent ...string) (string, bool) {
	agent := productToken(agentName(userAgent))
	var fallback string
	hasFallback := false
	for _, g := range t.groups {
		if t.ignoreGlobal && g.agent == "*" {
			continue
		}
		if !g.hasDelay {
			continue
		}
		if g.agent == agent {
			return g.delay, true
		}
		if g.agent == "*" {
			fallback, hasFallback = g.delay, true
		}
	}
	return fallback, hasFallback
}

// WhyDisallows returns nil when allowed, otherwise literal-prefix reasons.
// Like PHP, diagnostics use the selected group, then global rules, without
// expanding wildcards. A denied path can therefore have an empty non-nil result.
func (t Txt) WhyDisallows(path, userAgent string) []Disallow {
	if t.Allows(path, userAgent) {
		return nil
	}
	userAgent = t.groupFor(agentName([]string{userAgent}))
	reasons := []Disallow{}
	agents := []string{userAgent}
	if userAgent != "*" {
		agents = append(agents, "*")
	}
	for _, agent := range agents {
		for _, g := range t.groups {
			if g.agent != agent {
				continue
			}
			seen := map[string]bool{}
			for _, r := range g.disallows {
				if !seen[string(r)] && strings.HasPrefix(path, string(r)) {
					reasons = append(reasons, Disallow{agent, string(r)})
					seen[string(r)] = true
				}
			}
		}
	}
	return reasons
}
