// card: L-430PKP (task t-10689LOQ, node N5 SERVE)

package dashboard

import (
	"bytes"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"factory/tools/local"
)

// stood is a handler over the world s; its build is counted, signals started, waits for hold, then makes the page when none stands.
func stood(s local.Store, hold, started chan struct{}) (r *refresher, builds *int) {
	r = &refresher{s: s, token: "tok", cookie: "dashboard_7", hosts: map[string]bool{"127.0.0.1:7": true, "localhost:7": true}}
	n := 0
	var mu sync.Mutex
	r.build = func() error {
		mu.Lock()
		n++
		mu.Unlock()
		if started != nil {
			started <- struct{}{}
		}
		if hold != nil {
			<-hold
		}
		if _, err := os.Stat(filepath.Join(s.Work, folder, "index.html")); err != nil {
			return page(s, built, io.Discard)
		}
		return nil
	}
	return r, &n
}

func hit(r *refresher, method, target, host string, hdr map[string]string) *httptest.ResponseRecorder {
	q := httptest.NewRequest(method, "http://"+host+"/", nil)
	q.URL.Path, q.URL.RawQuery, q.Host = strings.SplitN(target+"?", "?", 3)[0], strings.TrimSuffix(strings.SplitN(target+"?", "?", 3)[1], "?"), host
	for k, v := range hdr {
		q.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, q)
	return w
}

// TestServeRefusals is the 1b N5 list with the token door (review t-10692LOQ F2): each refusal answers its code and builds nothing.
func TestServeRefusals(t *testing.T) {
	s := pageWorld(t)
	buildPage(t, s)
	const jar = "dashboard_7=tok"
	good := map[string]string{"Origin": "http://127.0.0.1:7", "Cookie": jar}
	with := func(k, v string) map[string]string {
		m := map[string]string{}
		for a, b := range good {
			m[a] = b
		}
		if v == "" {
			delete(m, k)
		} else {
			m[k] = v
		}
		return m
	}
	rows := []struct {
		name, method, path, host string
		hdr                      map[string]string
		code, builds             int
	}{
		{"refresh passes", "POST", "/refresh", "127.0.0.1:7", good, 200, 1},
		{"localhost host passes, localhost origin", "POST", "/refresh", "localhost:7", with("Origin", "http://localhost:7"), 200, 1},
		{"other host", "POST", "/refresh", "evil.test:7", good, 403, 0},
		{"other port", "POST", "/refresh", "127.0.0.1:8", good, 403, 0},
		{"no port", "POST", "/refresh", "127.0.0.1", good, 403, 0},
		{"foreign origin", "POST", "/refresh", "127.0.0.1:7", with("Origin", "http://evil.test"), 403, 0},
		{"https origin", "POST", "/refresh", "127.0.0.1:7", with("Origin", "https://127.0.0.1:7"), 403, 0},
		{"post without origin", "POST", "/refresh", "127.0.0.1:7", with("Origin", ""), 403, 0},
		{"no cookie", "POST", "/refresh", "127.0.0.1:7", with("Cookie", ""), 403, 0},
		{"cookie one byte off", "POST", "/refresh", "127.0.0.1:7", with("Cookie", "dashboard_7=toc"), 403, 0},
		{"cookie longer", "POST", "/refresh", "127.0.0.1:7", with("Cookie", "dashboard_7=tok0"), 403, 0},
		{"cookie of another port", "POST", "/refresh", "127.0.0.1:7", with("Cookie", "dashboard_8=tok"), 403, 0},
		{"the old token header alone", "POST", "/refresh", "127.0.0.1:7", map[string]string{"Origin": "http://127.0.0.1:7", "X-Refresh-Token": "tok"}, 403, 0},
		{"GET refresh", "GET", "/refresh", "127.0.0.1:7", good, 404, 0},
		{"dotdot", "GET", "/../x", "127.0.0.1:7", nil, 404, 0},
		{"double slash", "GET", "//x", "127.0.0.1:7", nil, 404, 0},
		{"POST root", "POST", "/", "127.0.0.1:7", good, 404, 0},
		{"GET root with cookie", "GET", "/", "127.0.0.1:7", map[string]string{"Cookie": jar}, 200, 0},
		{"GET root, cookie and a wrong query token: the cookie decides", "GET", "/?token=nope", "127.0.0.1:7", map[string]string{"Cookie": jar}, 200, 0},
		{"GET root with neither", "GET", "/", "127.0.0.1:7", nil, 403, 0},
		{"GET root, cookie of another port", "GET", "/", "127.0.0.1:7", map[string]string{"Cookie": "dashboard_8=tok"}, 403, 0},
		{"GET root, cookie wrong", "GET", "/", "127.0.0.1:7", map[string]string{"Cookie": "dashboard_7=toc"}, 403, 0},
		{"query token wrong", "GET", "/?token=toc", "127.0.0.1:7", nil, 403, 0},
		{"query token empty", "GET", "/?token=", "127.0.0.1:7", nil, 403, 0},
		{"query token longer", "GET", "/?token=tok0", "127.0.0.1:7", nil, 403, 0},
		{"query token doubled, wrong first", "GET", "/?token=a&token=tok", "127.0.0.1:7", nil, 403, 0},
		{"query token doubled, both right", "GET", "/?token=tok&token=tok", "127.0.0.1:7", nil, 403, 0},
		{"query token right", "GET", "/?token=tok", "127.0.0.1:7", nil, 303, 0},
		{"GET root foreign origin", "GET", "/", "127.0.0.1:7", with("Origin", "http://evil.test"), 403, 0},
		{"GET root bad host", "GET", "/", "evil.test", good, 403, 0},
	}
	for _, c := range rows {
		t.Run(c.name, func(t *testing.T) {
			r, builds := stood(s, nil, nil)
			w := hit(r, c.method, c.path, c.host, c.hdr)
			if w.Code != c.code || *builds != c.builds {
				t.Fatalf("%d, %d builds; want %d, %d: %s", w.Code, *builds, c.code, c.builds, w.Body)
			}
			if c.code == 403 && strings.Contains(w.Body.String(), "<") { // a refusal carries no page byte
				t.Fatalf("page bytes on a refusal: %s", w.Body)
			}
		})
	}
}

// TestServeDoor: the 303 carries no token in Location and sets the port's own cookie; the page is framed by no one and kept by no cache.
func TestServeDoor(t *testing.T) {
	s := pageWorld(t)
	buildPage(t, s)
	r, _ := stood(s, nil, nil)
	w := hit(r, "GET", "/?token=tok", "127.0.0.1:7", nil)
	if c := w.Header().Get("Set-Cookie"); w.Header().Get("Location") != "/" || !strings.HasPrefix(c, "dashboard_7=tok;") || !strings.Contains(c, "HttpOnly") || !strings.Contains(c, "SameSite=Strict") || !strings.Contains(c, "Path=/") {
		t.Fatalf("Location %q, cookie %q", w.Header().Get("Location"), c)
	}
	w = hit(r, "GET", "/", "127.0.0.1:7", map[string]string{"Cookie": "dashboard_7=tok"})
	csp := w.Header().Get("Content-Security-Policy")
	for _, want := range []string{"frame-ancestors 'none'", "base-uri 'none'", "form-action 'none'", "connect-src 'self'"} {
		if !strings.Contains(csp, want) {
			t.Errorf("policy lacks %q: %s", want, csp)
		}
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("Cache-Control %q", w.Header().Get("Cache-Control"))
	}
}

// TestServePage: the served copy holds the page's off line once, the nonce script, no token and no meta policy.
func TestServePage(t *testing.T) {
	s := pageWorld(t)
	buildPage(t, s)
	r, _ := stood(s, nil, nil)
	r.token = "q9z7k3" // a word the page itself never holds
	w := hit(r, "GET", "/", "127.0.0.1:7", map[string]string{"Cookie": "dashboard_7=q9z7k3"})
	body, csp := w.Body.String(), w.Header().Get("Content-Security-Policy")
	nonce := regexp.MustCompile(`<script nonce="([^"]+)"`).FindStringSubmatch(body)
	if nonce == nil || !strings.Contains(csp, "'nonce-"+nonce[1]+"'") || strings.Count(body, "<script") != 1 || strings.Count(body, "Refresh is off here") != 1 ||
		strings.Contains(body, "q9z7k3") || strings.Contains(body, "http-equiv") {
		t.Fatalf("csp %q, body tail %q", csp, body[max(0, len(body)-900):])
	}
}

// TestServeBusy: two refreshes at once make one build and one busy; the second waits for the first's build to have started.
func TestServeBusy(t *testing.T) {
	s := pageWorld(t)
	buildPage(t, s)
	hold, started := make(chan struct{}), make(chan struct{}, 1)
	r, builds := stood(s, hold, started)
	hdr := map[string]string{"Origin": "http://127.0.0.1:7", "Cookie": "dashboard_7=tok"}
	first := make(chan int)
	go func() { first <- hit(r, "POST", "/refresh", "127.0.0.1:7", hdr).Code }()
	<-started
	second := hit(r, "POST", "/refresh", "127.0.0.1:7", hdr)
	close(hold)
	if c := <-first; c != 200 || second.Code != 409 || !strings.Contains(second.Body.String(), "busy") || *builds != 1 {
		t.Fatalf("first %d, second %d %q, %d builds", c, second.Code, second.Body, *builds)
	}
}

// TestServeFirst: with no page standing, one GET builds one, and two first GETs at once both get 200 from one build (F6).
func TestServeFirst(t *testing.T) {
	s := pageWorld(t) // no buildPage: no index.html
	r, builds := stood(s, nil, nil)
	hdr := map[string]string{"Cookie": "dashboard_7=tok"}
	codes := make(chan int, 2)
	for range 2 {
		go func() { codes <- hit(r, "GET", "/", "127.0.0.1:7", hdr).Code }()
	}
	if a, b := <-codes, <-codes; a != 200 || b != 200 || *builds != 1 {
		t.Fatalf("%d and %d, %d builds", a, b, *builds)
	}
}

// lockedBuf is the verb's stdout read while the server still writes it.
type lockedBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuf) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}
func (l *lockedBuf) String() string { l.mu.Lock(); defer l.mu.Unlock(); return l.b.String() }

// listening starts one real server on port 0 and returns its base address, the token its printed address carries, its result and its stdout.
func listening(t *testing.T, s local.Store, idle time.Duration) (base, token string, done chan error, out *lockedBuf) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	out, done = &lockedBuf{}, make(chan error, 1)
	go func() { done <- serveOn(s, ln, idle, out) }()
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(time.Millisecond) {
		if m := regexp.MustCompile(`serving (http://[0-9.:]+)/\?token=([0-9a-f]{64}) `).FindStringSubmatch(out.String()); m != nil {
			return m[1], m[2], done, out
		}
	}
	t.Fatal("no printed address:", out.String())
	return
}

// TestServeListen is one real listen: the printed address opens the page, a refresh rebuilds it without a restart, and the server
// exits idle, not before: the last request's start plus the idle time (F4: a missing timer reset exits early).
func TestServeListen(t *testing.T) {
	s := pageWorld(t)
	dir := filepath.Join(s.Work, folder)
	if err := os.MkdirAll(dir, 0o700); err != nil || os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html><body>OLD</body></html>"), 0o600) != nil {
		t.Fatal("old page", err)
	}
	idle := 600 * time.Millisecond
	base, tok, done, out := listening(t, s, idle)
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	c := &http.Client{Jar: jar}
	get := func(u string) string {
		resp, err := c.Get(u)
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(resp.Body)
		if err != nil || resp.Body.Close() != nil || resp.StatusCode != 200 {
			t.Fatal(resp.StatusCode, err)
		}
		return string(b)
	}
	old := get(base + "/?token=" + tok)
	req, err := http.NewRequest("POST", base+"/refresh", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", base)
	resp, err := c.Do(req)
	if err != nil || resp.Body.Close() != nil || resp.StatusCode != 200 || !strings.Contains(old, "OLD") {
		t.Fatalf("refresh: %v %v", err, resp)
	}
	last := time.Now()
	if strings.Contains(get(base+"/"), "OLD") {
		t.Fatal("the page was not rebuilt")
	}
	if err := <-done; err != nil || time.Since(last) < idle || !strings.Contains(out.String(), "serve stopped, idle for 600ms") {
		t.Fatalf("exit %v, %s after the last request: %q", err, time.Since(last), out.String())
	}
}

// TestServeRefusedIdle: traffic that is only refused (a rebinding page that retries) does not keep the server up (F3).
func TestServeRefusedIdle(t *testing.T) {
	s := pageWorld(t)
	base, _, done, _ := listening(t, s, 300*time.Millisecond)
	c := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
	for end := time.Now().Add(3 * time.Second); time.Now().Before(end); time.Sleep(40 * time.Millisecond) {
		select {
		case err := <-done:
			if err != nil {
				t.Fatal(err)
			}
			return
		default:
		}
		req, err := http.NewRequest("GET", base+"/", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Host = "evil.test"
		if resp, err := c.Do(req); err == nil && resp.Body.Close() != nil {
			t.Fatal("close")
		}
	}
	t.Fatal("refused-only traffic kept the server alive for 3 s past an idle of 300ms")
}

// TestServeVerb: the port edges, each with its answer, and a taken port, none listening. The launch refusal is cmd/factory's (dashboard_cli_test.go).
func TestServeVerb(t *testing.T) {
	rows := []struct {
		args []string
		want string // "" accepted
	}{
		{[]string{"serve", "--port", "65536"}, "not a number"}, {[]string{"serve", "--port", "-1"}, "not a number"}, {[]string{"serve", "--port", "http"}, "not a number"},
		{[]string{"serve", "--port"}, "expected --port N"}, {[]string{"serve", "x"}, "expected --port N"}, {[]string{"serve", "--port", "+1"}, "not a number"},
		{[]string{"serve", "--port", "1", "2"}, "expected --port N"}, {[]string{"serve"}, ""}, {[]string{"serve", "--port", "0"}, ""}, {[]string{"serve", "--port", "65535"}, ""},
	}
	for _, c := range rows {
		if err := CheckArgs(c.args); (err == nil) != (c.want == "") || err != nil && !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v: %v, want %q", c.args, err, c.want)
		}
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := ln.Close(); err != nil {
			t.Error(err)
		}
	}()
	port := strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
	if err := Run(pageWorld(t), []string{"serve", "--port", port}, io.Discard); err == nil || !strings.Contains(err.Error(), "serve: port "+port+" taken") || !strings.Contains(err.Error(), "--port 0") {
		t.Errorf("taken: %v", err)
	}
}
