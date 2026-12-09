package robots_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/spatie/robots-txt-go"
)

func ExampleParseTxt() {
	txt := robots.ParseTxt("User-agent: *\nDisallow: /admin\nCrawl-delay: 1.5")
	fmt.Println(txt.Allows("/admin", "google"))
	fmt.Println(txt.WhyDisallows("/admin", "google")[0].UserAgent)
	fmt.Println(txt.CrawlDelay())
	// Output:
	// false
	// *
	// 1.5 true
}

func TestRules(t *testing.T) {
	for _, tc := range []struct {
		name, content, path string
		want                bool
	}{
		{"empty", "", "/", true},
		{"empty disallow", "User-agent: *\nDisallow:", "/", true},
		{"wildcard", "User-agent: *\nDisallow: /en/admin/*", "/en/admin/users", false},
		{"prefix boundary", "User-agent: *\nDisallow: /en/admin/*", "/en/admin", true},
		{"anchor", "User-agent: *\nDisallow: /fr/admin$", "/fr/admin", false},
		{"empty query", "User-agent: *\nDisallow: /fr/admin$", "/fr/admin?#x", true},
		{"query", "User-agent: *\nDisallow: /*?print", "https://example.com/admin?print=true#x", false},
		{"query other", "User-agent: *\nDisallow: /*?print", "/admin?id=1", true},
		{"case", "User-agent: *\nDisallow: /Case", "/case", true},
		{"weighted allow", "User-agent: *\nDisallow: /policies/\nAllow: /*/shipping-policy", "https://example.com/policies/shipping-policy", true},
		{"weighted deny", "User-agent: *\nAllow: /shop/\nDisallow: /shop/*/checkout", "/shop/shoes/checkout", false},
		{"tie", "User-agent: *\nDisallow: /def/\nAllow: /de*/", "/def/page", true},
		{"allow anchored", "User-agent: *\nDisallow: /files/\nAllow: /files/*.html$", "/files/a.html?download=1", false},
		{"allow anchored match", "User-agent: *\nDisallow: /files/\nAllow: /files/*.html$", "/files/a.html", true},
		{"root authority", "User-agent: *\nDisallow: /$", "https://example.com", false},
		{"root query", "User-agent: *\nDisallow: /?x", "https://example.com?x", false},
		{"escaped path", "User-agent: *\nDisallow: /a%2Fb", "https://example.com/a%2Fb", false},
		{"literal unicode", "User-agent: *\nDisallow: /café", "https://example.com/café", false},
		{"literal invalid byte", "User-agent: *\nDisallow: /a\xff", "/a\xff", false},
		{"literal regexp syntax", "User-agent: *\nDisallow: /a.b[0](x)+", "/a.b[0](x)+", false},
		{"literal regexp nonmatch", "User-agent: *\nDisallow: /a.b[0](x)+", "/axb0x", true},
		{"wildcard backtracking", "User-agent: *\nDisallow: /a**b*c$", "/aZZbYYc", false},
		{"invalid", "not robots", "/", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := robots.ParseTxt(tc.content).Allows(tc.path); got != tc.want {
				t.Fatalf("Allows(%q) = %v, want %v", tc.path, got, tc.want)
			}
		})
	}
}

func TestGroupsAndDelays(t *testing.T) {
	content := "User-agent: *\r\nDisallow: /global\r\nAllow: /shared\r\nCrawl-delay: 10\r\nUser-agent: Bot\r\n# comment\r\n\r\nUser-agent: Other\r\nDisallow: /shared\r\nDisallow: /private\r\nCrawl-delay: 1.5\r\n"
	txt := robots.ParseTxt(content)
	if txt.Content() != content {
		t.Fatal("source changed")
	}
	for _, agent := range []string{" Bot ", "OTHER"} {
		if txt.Allows("/private", agent) || !txt.Allows("/global", agent) || txt.Allows("/shared", agent) {
			t.Fatal("exact group selection with crawl-delay literal allow entries")
		}
		if delay, ok := txt.CrawlDelay(agent); !ok || delay != "1.5" {
			t.Fatalf("delay = %q, %v", delay, ok)
		}
	}
	fallback := robots.ParseTxt("User-agent: *\nAllow: /shared\nUser-agent: bot\nDisallow: /shared")
	if fallback.Allows("/shared", "bot") || !fallback.Allows("/shared", "unknown") {
		t.Fatal("only unmatched agents inherit global allow rules")
	}
	partial := txt.WithPartialMatches()
	if partial.Allows("/private", "Mozilla Bot/1") || partial.Allows("/global", "Mozilla Bot/1") {
		t.Fatal("partial groups must combine")
	}
	if !partial.IgnoreGlobalGroup().Allows("/global", "Mozilla Bot/1") {
		t.Fatal("ignored global")
	}
	if partial.IgnoreGlobalGroup().IncludeGlobalGroup().Allows("/global", "Mozilla Bot/1") {
		t.Fatal("restored global")
	}
	if !partial.ExactMatchesOnly().Allows("/private", "Mozilla Bot/1") {
		t.Fatal("restored exact")
	}
	if !txt.Allows("/private", "Mozilla Bot/1") {
		t.Fatal("configuration mutated original")
	}
	if delay, ok := txt.CrawlDelay("unknown"); !ok || delay != "10" {
		t.Fatal("global delay")
	}
	if _, ok := txt.IgnoreGlobalGroup().CrawlDelay("unknown"); ok {
		t.Fatal("ignored global delay")
	}
	repeated := robots.ParseTxt("User-agent: bot\nDisallow: /old\nUser-agent: bot\nDisallow: /new")
	if repeated.Allows("/old", "bot") || repeated.Allows("/new", "bot") {
		t.Fatal("repeated groups combine rules")
	}
	var zero robots.Txt
	if !zero.Allows("/") {
		t.Fatal("zero value")
	}
}

func TestLineParsing(t *testing.T) {
	for _, tc := range []struct {
		name, content, denied, allowed, delay string
	}{
		{"trailing comments", "# full-line comment\nUser-agent: foobot # our crawler\nDisallow: /private # keep out\nAllow: /private/public#ok\nCrawl-delay: 2.5 # seconds\n", "/private", "/private/public", "2.5"},
		{"tabs", "User-agent:\t foobot\t\nDisallow: \t/private\t\nAllow:\t/private/public\t\nCrawl-delay:\t5\t\n", "/private", "/private/public", "5"},
		{"encoded hashes", "User-agent: foobot\nDisallow: /private%23part#comment\nAllow: /private%23part/public#comment\nCrawl-delay: 3\n", "/private%23part", "/private%23part/public", "3"},
		{"mixed line endings", "User-agent: foobot\rDisallow: /private\r\nAllow: /private/public\nCrawl-delay: 3\r", "/private", "/private/public", "3"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			txt := robots.ParseTxt(tc.content)
			if txt.Allows(tc.denied, "foobot") || !txt.Allows(tc.allowed, "foobot") || !txt.Allows("/other", "foobot") {
				t.Fatal("parsed rules did not match")
			}
			if delay, ok := txt.CrawlDelay("foobot"); !ok || delay != tc.delay {
				t.Fatalf("delay = %q, %v", delay, ok)
			}
			want := []robots.Disallow{{"foobot", tc.denied}}
			if got := txt.WhyDisallows(tc.denied+"/page", "foobot"); !reflect.DeepEqual(got, want) {
				t.Fatalf("reasons = %#v, want %#v", got, want)
			}
			if tc.name == "encoded hashes" && !txt.Allows("/private", "foobot") {
				t.Fatal("encoded hash was stripped")
			}
		})
	}
	for _, eol := range []string{"\n", "\r\n", "\r"} {
		t.Run(fmt.Sprintf("line ending %q", eol), func(t *testing.T) {
			txt := robots.ParseTxt(strings.Join([]string{"User-agent: foobot", "Disallow: /private", "Allow: /private/public", "Crawl-delay: 2.5", "User-agent: barbot", "Disallow: /", "Crawl-delay: 7"}, eol))
			if txt.Allows("/private", "foobot") || !txt.Allows("/private/public", "foobot") || !txt.Allows("/other", "foobot") || txt.Allows("/other", "barbot") {
				t.Fatal("line endings changed rule selection")
			}
			for agent, want := range map[string]string{"foobot": "2.5", "barbot": "7"} {
				if delay, ok := txt.CrawlDelay(agent); !ok || delay != want {
					t.Fatalf("CrawlDelay(%q) = %q, %v", agent, delay, ok)
				}
			}
		})
	}
	txt := robots.ParseTxt("User-agent: foobot\n \t# comment\n\nUser-agent: barbot\nDisallow: # empty rule\nAllow: # empty rule\nCrawl-delay: 1.5\n")
	for _, agent := range []string{"foobot", "barbot"} {
		if !txt.Allows("/anything", agent) {
			t.Fatal("comment created a rule")
		}
		if delay, ok := txt.CrawlDelay(agent); !ok || delay != "1.5" {
			t.Fatal("comment separated user agents")
		}
	}
}

func TestProductTokenGroups(t *testing.T) {
	for _, group := range []string{"MyBot", "MyBot/1.0"} {
		txt := robots.ParseTxt("User-agent: *\nDisallow: /admin/\nCrawl-delay: 20\n\nUser-agent: " + group + "\nDisallow: /private/\nCrawl-delay: 10\n")
		for _, agent := range []string{"MyBot", " MyBot/2.0 (+https://example.com/bot) "} {
			if txt.Allows("/private/page", agent) || !txt.Allows("/admin/page", agent) {
				t.Fatalf("group %q did not match %q", group, agent)
			}
			if delay, ok := txt.CrawlDelay(agent); !ok || delay != "10" {
				t.Fatalf("CrawlDelay(%q) = %q, %v", agent, delay, ok)
			}
			want := []robots.Disallow{{"mybot", "/private/"}}
			for _, configured := range []*robots.Txt{txt, txt.WithPartialMatches()} {
				if got := configured.WhyDisallows("/private/page", agent); !reflect.DeepEqual(got, want) {
					t.Fatalf("reasons = %#v, want %#v", got, want)
				}
			}
		}
	}
	txt := robots.ParseTxt("User-agent: Bot.One\nDisallow: /one/\nCrawl-delay: 3\n\nUser-agent: Bot.Two\nDisallow: /two/\nCrawl-delay: 7\n")
	for _, agent := range []string{"Bot.One", "BOT.ONE/1.0 (+https://example.com)"} {
		if txt.Allows("/one/page", agent) || !txt.Allows("/two/page", agent) {
			t.Fatal("distinct product tokens were combined")
		}
		if delay, ok := txt.CrawlDelay(agent); !ok || delay != "3" {
			t.Fatalf("delay = %q, %v", delay, ok)
		}
		if got := txt.WhyDisallows("/one/page", agent); !reflect.DeepEqual(got, []robots.Disallow{{"bot.one", "/one/"}}) {
			t.Fatalf("reasons = %#v", got)
		}
	}
	if !txt.WithPartialMatches().Allows("/two/page", "Bot.One") || txt.Allows("/two/page", "Bot.Two") {
		t.Fatal("punctuated agents must remain distinct in both modes")
	}
}

func TestSelectedAndRepeatedGroups(t *testing.T) {
	txt := robots.ParseTxt("User-agent: *\nDisallow: /\nAllow: /public/products/\n\nUser-agent: mybot\nDisallow: /public/\n")
	if txt.Allows("/public/products/shoes", "mybot") || !txt.Allows("/public/products/shoes") {
		t.Fatal("named group inherited global allows")
	}
	txt = robots.ParseTxt("User-agent: *\nDisallow: /\n\nUser-agent: MyBot\n")
	if !txt.Allows("/private", "mybot") || txt.WhyDisallows("/private", "MyBot/1.0") != nil || txt.Allows("/private", "OtherBot") || !txt.IgnoreGlobalGroup().Allows("/private", "OtherBot") {
		t.Fatal("empty named group must override global rules")
	}
	txt = robots.ParseTxt("User-agent: MyBot\nUser-agent: OtherBot\nDisallow: /private/\n\nUser-agent: *\nDisallow: /global/\n\nUser-agent: MYBOT/1.0\nAllow: /private/public/\n\nUser-agent: *\nDisallow: /other/\n")
	if txt.Allows("/private/page", "MyBot") || !txt.Allows("/private/public/page", "MyBot") || txt.Allows("/private/public/page", "OtherBot") {
		t.Fatal("repeated groups lost shared rules or combined distinct agents")
	}
	for _, path := range []string{"/global/page", "/other/page"} {
		if txt.Allows(path, "UnknownBot") || !txt.Allows(path, "MyBot") {
			t.Fatal("repeated global groups did not combine")
		}
	}
	txt = robots.ParseTxt("User-agent: mybot\nDisallow: /a/\nAllow: /a/public\n\nUser-agent: *\nDisallow: /private/\n\nUser-agent: mybot\nDisallow: /b/\n")
	if txt.Allows("/a/page", "mybot") || !txt.Allows("/a/public", "mybot") || txt.Allows("/b/page", "mybot") || !txt.Allows("/private/page", "mybot") {
		t.Fatal("repeated groups lost allows or disallows")
	}
}

func TestReasons(t *testing.T) {
	txt := robots.ParseTxt("User-agent: *\nDisallow: /hello\nDisallow: /hello-world\nUser-agent: google\nDisallow: /hello\nDisallow: /hello-world\nDisallow: /hello\nDisallow: /*secret\n")
	want := []robots.Disallow{{"google", "/hello"}, {"google", "/hello-world"}, {"*", "/hello"}, {"*", "/hello-world"}}
	if got := txt.WhyDisallows("/hello-world", "google"); !reflect.DeepEqual(got, want) {
		t.Fatalf("reasons = %#v", got)
	}
	if got := txt.WhyDisallows("/allowed", "google"); got != nil {
		t.Fatalf("allowed = %#v", got)
	}
	if got := txt.WhyDisallows("/a-secret", "google"); got == nil || len(got) != 0 {
		t.Fatalf("wildcard diagnostics = %#v", got)
	}
}

func TestMetaAndHeaders(t *testing.T) {
	for _, tc := range []struct {
		html          string
		index, follow bool
	}{
		{`<meta name="robots" content="noindex, nofollow">`, false, false},
		{"<META NAME='ROBOTS'\n CONTENT='NOFOLLOW'>", true, false},
		{`<meta name="robots" content="noindex">`, false, true},
		{`<meta name="robots" content="none">`, true, true},
		{`<meta content="noindex" name="robots">`, true, true},
		{`<meta name="robots" content="index"><meta name="robots" content="noindex">`, true, true},
		{"", true, true},
	} {
		m := robots.ParseMeta(tc.html)
		if m.MayIndex() != tc.index || m.MayFollow() != tc.follow || m.Noindex() == tc.index || m.Nofollow() == tc.follow {
			t.Fatalf("meta %q = %#v", tc.html, m)
		}
	}
	h := robots.ParseHeaders(http.Header{"x-robots-tag": {"nofollow", "google: none", "bing: noindex", "bing: follow"}, "X-Other": {"noindex"}})
	if !h.MayIndex() || h.MayFollow() || !h.Nofollow() || h.Noindex() || h.None() {
		t.Fatal("global headers")
	}
	if h.MayIndex("google") || h.MayFollow("google") || !h.None("google") {
		t.Fatal("none")
	}
	if !h.MayIndex("bing") || !h.MayFollow("bing") {
		t.Fatal("last agent header replaces previous and global")
	}
	if h.MayFollow("Google") {
		t.Fatal("agent keys must be case sensitive")
	}
	var zero robots.Headers
	if !zero.MayIndex() || !zero.MayFollow() {
		t.Fatal("zero headers")
	}
}

type denyPolicy struct{}

func (denyPolicy) Allows(string, ...string) bool { return false }

func TestHTTPAndCustomization(t *testing.T) {
	var mu sync.Mutex
	var requests []string
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests = append(requests, r.URL.Path+" "+r.UserAgent())
		mu.Unlock()
		switch r.URL.Path {
		case "/robots.txt":
			fmt.Fprint(w, "User-agent: *\nDisallow: /denied\nUser-agent: google\nDisallow: /agent")
		case "/meta":
			fmt.Fprint(w, `<meta name="robots" content="noindex, nofollow">`)
		case "/headers":
			w.Header().Add("X-Robots-Tag", "noindex")
			w.Header().Add("X-Robots-Tag", "nofollow")
		case "/none":
			w.Header().Set("X-Robots-Tag", "none")
		case "/agent-header":
			w.Header().Set("X-Robots-Tag", "google: none")
		case "/redirect":
			http.Redirect(w, r, "/none", http.StatusFound)
		case "/missing":
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	ctx := context.Background()
	r := robots.Robots{Client: srv.Client(), UserAgent: "custom-http"}
	for _, tc := range []struct {
		path          string
		index, follow bool
	}{
		{"/ok", true, true}, {"/denied", false, true}, {"/meta", false, false}, {"/headers", true, false}, {"/none", false, false}, {"/redirect", false, false}, {"/agent-header", true, true},
	} {
		index, err := r.MayIndex(ctx, srv.URL+tc.path)
		if err != nil || index != tc.index {
			t.Fatalf("index %s = %v, %v", tc.path, index, err)
		}
		follow, err := r.MayFollowOn(ctx, srv.URL+tc.path)
		if err != nil || follow != tc.follow {
			t.Fatalf("follow %s = %v, %v", tc.path, follow, err)
		}
	}
	for _, agent := range []string{"google", "Google/1.0 (+https://example.com/bot)"} {
		if allowed, err := r.MayIndex(ctx, srv.URL+"/agent", agent); err != nil || allowed {
			t.Fatalf("override %q = %v, %v", agent, allowed, err)
		}
	}
	if _, err := r.MayIndex(ctx, srv.URL+"/missing"); err == nil {
		t.Fatal("page status must error")
	}
	if _, err := r.MayIndex(ctx, ":invalid"); err == nil {
		t.Fatal("invalid discovery URL")
	}
	h, err := r.ReadHeaders(ctx, srv.URL+"/agent-header")
	if err != nil || h.MayIndex("google") {
		t.Fatal("direct header reader")
	}
	m, err := r.ReadMeta(ctx, srv.URL+"/meta")
	if err != nil || m.MayIndex() {
		t.Fatal("direct meta reader")
	}
	txt, err := r.ReadTxt(ctx, srv.URL+"/robots.txt")
	if err != nil || txt.Allows("/denied") {
		t.Fatal("direct txt reader")
	}
	mu.Lock()
	for _, req := range requests {
		if req == "/denied custom-http" {
			continue
		} // MayFollowOn fetches it.
		if strings.HasPrefix(req, "/agent ") {
			t.Fatal("denied page fetched")
		}
		if strings.HasPrefix(req, "/robots.txt ") && req != "/robots.txt spatie/robots-txt" {
			t.Fatalf("discovery agent = %q", req)
		}
		if strings.HasPrefix(req, "/ok ") && req != "/ok custom-http" {
			t.Fatalf("page agent = %q", req)
		}
	}
	before := len(requests)
	mu.Unlock()
	r.Txt = denyPolicy{}
	if allowed, err := r.MayIndex(ctx, srv.URL+"/ok"); err != nil || allowed {
		t.Fatal("custom policy ignored")
	}
	mu.Lock()
	after := len(requests)
	mu.Unlock()
	if before != after {
		t.Fatal("custom denial must avoid I/O")
	}
	ctx, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := r.MayIndex(ctx, srv.URL); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation = %v", err)
	}
	if _, err := r.ReadTxt(ctx, srv.URL); !errors.Is(err, context.Canceled) {
		t.Fatalf("read cancellation = %v", err)
	}
}

func TestFilesAndSourceErrors(t *testing.T) {
	r := robots.Robots{}
	ctx := context.Background()
	file := filepath.Join(t.TempDir(), "robots.txt")
	if err := os.WriteFile(file, []byte("User-agent: *\nDisallow: /private"), 0600); err != nil {
		t.Fatal(err)
	}
	txt, err := r.ReadTxt(ctx, file)
	if err != nil || txt.Allows("/private") {
		t.Fatalf("file = %v, %v", txt, err)
	}
	missing := filepath.Join(t.TempDir(), "missing")
	if _, err := r.ReadTxt(ctx, missing); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("error wrapping = %v", err)
	}
	if _, err := r.ReadMeta(ctx, missing); err == nil {
		t.Fatal("missing meta")
	}
	if _, err := r.ReadHeaders(ctx, missing); err == nil {
		t.Fatal("missing headers")
	}
	h, err := r.ReadHeaders(ctx, file)
	if err != nil || !h.MayIndex() {
		t.Fatal("file has no headers")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/robots.txt" {
			http.NotFound(w, req)
			return
		}
		fmt.Fprint(w, "<html></html>")
	}))
	defer srv.Close()
	if allowed, err := r.MayIndex(ctx, srv.URL); err != nil || !allowed {
		t.Fatalf("discovery must fail open = %v, %v", allowed, err)
	}
	if _, err := r.ReadTxt(ctx, srv.URL+"/robots.txt"); err == nil {
		t.Fatal("explicit read must return error")
	}
}

func TestDiscoveryCancellation(t *testing.T) {
	started := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/robots.txt" {
			t.Error("canceled discovery fetched page")
			return
		}
		close(started)
		<-r.Context().Done()
	}))
	defer srv.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan error, 1)
	go func() { _, err := (robots.Robots{}).MayIndex(ctx, srv.URL); result <- err }()
	<-started
	cancel()
	if err := <-result; !errors.Is(err, context.Canceled) {
		t.Fatalf("discovery cancellation = %v", err)
	}
}
