// card: L-430PKP (task t-10689LOQ, node N5 SERVE)

package dashboard

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"net"
	"net/http"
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

const tk = "q9z7k3" // a handler test's run token: a word neither the shell nor the page holds

// stood is a handler over the world s; its builds and idle restarts are counted, and a build signals started, waits for hold,
// then makes the page when none stands.
func stood(s local.Store, hold, started chan struct{}) (r *refresher, builds, alive *int) {
	r = &refresher{s: s, token: tk, off: "OFF<&", hosts: map[string]bool{"127.0.0.1:7": true, "localhost:7": true}}
	var n, a int
	var mu sync.Mutex
	r.alive = func() { mu.Lock(); a++; mu.Unlock() }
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
	return r, &n, &a
}

func hit(r *refresher, method, target, host string, hdr http.Header) *httptest.ResponseRecorder {
	q := httptest.NewRequest(method, "http://"+host+"/", nil)
	q.URL.Path, q.URL.RawQuery, _ = strings.Cut(target, "?")
	q.Host = host
	if hdr != nil {
		q.Header = hdr.Clone()
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, q)
	return w
}

// head is a request's Origin (none when empty) and its token header values (none when nil).
func head(origin string, tok ...string) http.Header {
	h := http.Header{}
	if origin != "" {
		h.Set("Origin", origin)
	}
	if tok != nil {
		h[tokenHeader] = tok
	}
	return h
}

// TestServeRefusals: each threat row of draft t-10696LOQ section 3 answers its code and body, builds nothing it should not, never
// sets a cookie or a Location, never echoes a token, and restarts the idle clock only for a request past every check.
func TestServeRefusals(t *testing.T) {
	s := pageWorld(t)
	buildPage(t, s)
	const o7, evil, host, origin = "http://127.0.0.1:7", "http://evil.test", "refused: host", "refused: origin"
	rows := []struct {
		name, method, path, host string
		hdr                      http.Header
		code, builds             int
		body                     string // "" unchecked
	}{
		{"refresh passes", "POST", "/refresh", "127.0.0.1:7", head(o7, tk), 200, 1, "built"},
		{"localhost host and origin pass", "POST", "/refresh", "localhost:7", head("http://localhost:7", tk), 200, 1, "built"},
		{"page passes", "GET", "/page", "127.0.0.1:7", head("", tk), 200, 0, ""},
		{"other host", "POST", "/refresh", "evil.test:7", head(o7, tk), 403, 0, host},
		{"other port", "POST", "/refresh", "127.0.0.1:8", head(o7, tk), 403, 0, host},
		{"no port", "POST", "/refresh", "127.0.0.1", head(o7, tk), 403, 0, host},
		{"https origin", "POST", "/refresh", "127.0.0.1:7", head("https://127.0.0.1:7", tk), 403, 0, origin},
		{"GET refresh", "GET", "/refresh", "127.0.0.1:7", head(o7, tk), 404, 0, ""},
		{"dotdot", "GET", "/../x", "127.0.0.1:7", nil, 404, 0, ""},
		{"double slash", "GET", "//x", "127.0.0.1:7", nil, 404, 0, ""},
		{"POST root", "POST", "/", "127.0.0.1:7", head(o7, tk), 404, 0, ""},
		{"T1 round 2 cookie replayed on the shell", "GET", "/", "127.0.0.1:7", http.Header{"Cookie": {"dashboard_7=" + tk}}, 200, 0, ""},
		{"T2 query token on the shell", "GET", "/?token=" + tk, "127.0.0.1:7", nil, 404, 0, ""},
		{"T2 query token on the page", "GET", "/page?token=" + tk, "127.0.0.1:7", nil, 404, 0, ""},
		{"T4 cross-site refresh", "POST", "/refresh", "127.0.0.1:7", head(evil, tk), 403, 0, origin},
		{"T4 cross-site image of the shell", "GET", "/", "127.0.0.1:7", nil, 200, 0, ""},
		{"T4 cross-site preflight", "OPTIONS", "/page", "127.0.0.1:7", head(evil), 403, 0, origin},
		{"T4 refresh without origin", "POST", "/refresh", "127.0.0.1:7", head("", tk), 403, 0, origin},
		{"T5 old run's token, page", "GET", "/page", "127.0.0.1:7", head("", "old"), 403, 0, refusedToken},
		{"T5 old run's token, refresh", "POST", "/refresh", "127.0.0.1:7", head(o7, "old"), 403, 0, refusedToken},
		{"T7 a presented word is not echoed", "GET", "/page", "127.0.0.1:7", head("", "zz-presented-zz"), 403, 0, refusedToken},
		{"T9 header absent", "GET", "/page", "127.0.0.1:7", head(""), 403, 0, refusedToken},
		{"T9 header empty", "GET", "/page", "127.0.0.1:7", head("", ""), 403, 0, refusedToken},
		{"T9 one byte off", "GET", "/page", "127.0.0.1:7", head("", "q9z7k4"), 403, 0, refusedToken},
		{"T9 last byte cut", "GET", "/page", "127.0.0.1:7", head("", "q9z7k"), 403, 0, refusedToken},
		{"T9 one byte more", "GET", "/page", "127.0.0.1:7", head("", tk+"0"), 403, 0, refusedToken},
		{"T9 upper-cased", "GET", "/page", "127.0.0.1:7", head("", "Q9Z7K3"), 403, 0, refusedToken},
		{"T9 two values, both right", "GET", "/page", "127.0.0.1:7", head("", tk, tk), 403, 0, refusedToken},
		{"T9 65536 bytes", "GET", "/page", "127.0.0.1:7", head("", strings.Repeat("a", 65536)), 403, 0, refusedToken},
		{"T10 rebinding name", "GET", "/page", "evil.test:7", head("", tk), 403, 0, host},
		{"T10 upper-case loopback name", "GET", "/page", "LOCALHOST:7", head("", tk), 403, 0, host},
		{"T10 trailing dot", "GET", "/page", "localhost.:7", head("", tk), 403, 0, host},
	}
	for _, c := range rows {
		t.Run(c.name, func(t *testing.T) {
			r, builds, alive := stood(s, nil, nil)
			w := hit(r, c.method, c.path, c.host, c.hdr)
			got, passed := w.Body.String(), c.code == 200 && c.path != "/"
			if w.Code != c.code || *builds != c.builds || *alive != map[bool]int{true: 1}[passed] || c.body != "" && got != c.body+"\n" {
				t.Fatalf("%d, %d builds, %d idle restarts; want %d, %d, passed %v: %q", w.Code, *builds, *alive, c.code, c.builds, passed, got)
			}
			leak := strings.Contains(got, tk) || c.code == 403 && strings.Contains(got, "<") || c.path == "/" && strings.Contains(got, "<section")
			for _, v := range c.hdr[tokenHeader] {
				leak = leak || v != "" && strings.Contains(got, v)
			}
			if leak || w.Header().Get("Set-Cookie") != "" || w.Header().Get("Location") != "" {
				t.Fatalf("a token, a page byte, a cookie or a Location: %v %q", w.Header(), got)
			}
		})
	}
}

// TestServeDoor (T6): the shell and the page each carry their own whole policy, no referrer, no cache and an html type; the shell's
// policy names its body's nonce and the body holds the off line escaped.
func TestServeDoor(t *testing.T) {
	s := pageWorld(t)
	buildPage(t, s)
	r, _, _ := stood(s, nil, nil)
	for path, policy := range map[string]string{
		"/":     "default-src 'none'; style-src 'unsafe-inline'; script-src 'nonce-<n>'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'",
		"/page": "default-src 'none'; frame-ancestors 'none'",
	} {
		w := hit(r, "GET", path, "127.0.0.1:7", head("", tk))
		if m := regexp.MustCompile(`<script nonce="([^"]+)">`).FindStringSubmatch(w.Body.String()); path == "/" && m != nil {
			policy = strings.Replace(policy, "<n>", m[1], 1)
		}
		h := w.Header()
		if h.Get("Content-Security-Policy") != policy || h.Get("Referrer-Policy") != "no-referrer" || h.Get("Cache-Control") != "no-store" ||
			h.Get("Content-Type") != "text/html; charset=utf-8" || path == "/" && !strings.Contains(w.Body.String(), "OFF&lt;&amp;") {
			t.Errorf("%s: %v; want policy %q", path, h, policy)
		}
	}
}

// TestServeShell (T12): the shell escapes its line and holds one script with its nonce and no table of the page.
func TestServeShell(t *testing.T) {
	b := shell("N", "a<b&c")
	if !strings.Contains(b, `<p id="refresh-note" class="note">a&lt;b&amp;c</p>`) || strings.Count(b, "<script") != 1 || !strings.Contains(b, `<script nonce="N">`) || strings.Contains(b, "<table") {
		t.Fatal(b)
	}
}

// TestServePage (T13): the served page holds its off line once, no script, no token and no meta policy, and builds nothing.
func TestServePage(t *testing.T) {
	s := pageWorld(t)
	buildPage(t, s)
	r, builds, _ := stood(s, nil, nil)
	w := hit(r, "GET", "/page", "127.0.0.1:7", head("", tk))
	body := w.Body.String()
	if w.Code != 200 || *builds != 0 || strings.Count(body, "Refresh is off here") != 1 || strings.Contains(body, "<script") || strings.Contains(body, tk) || strings.Contains(body, "http-equiv") {
		t.Fatalf("%d, %d builds, body tail %q", w.Code, *builds, body[max(0, len(body)-900):])
	}
}

// TestServeBusy: two refreshes at once make one build and one busy; the second waits for the first's build to have started.
func TestServeBusy(t *testing.T) {
	s := pageWorld(t)
	buildPage(t, s)
	hold, started := make(chan struct{}), make(chan struct{}, 1)
	r, builds, _ := stood(s, hold, started)
	hdr := head("http://127.0.0.1:7", tk)
	first := make(chan int)
	go func() { first <- hit(r, "POST", "/refresh", "127.0.0.1:7", hdr).Code }()
	<-started
	second := hit(r, "POST", "/refresh", "127.0.0.1:7", hdr)
	close(hold)
	if c := <-first; c != 200 || second.Code != 409 || !strings.Contains(second.Body.String(), "busy") || *builds != 1 {
		t.Fatalf("first %d, second %d %q, %d builds", c, second.Code, second.Body, *builds)
	}
}

// TestServeFirst (T3, T14, T8): with no page standing, the shell and a header-less /page build nothing; two first /page requests
// with the token at once both get 200 from one build, and the token is not spent by the first.
func TestServeFirst(t *testing.T) {
	s := pageWorld(t) // no buildPage: no index.html
	r, builds, _ := stood(s, nil, nil)
	shellW, other := hit(r, "GET", "/", "127.0.0.1:7", nil), hit(r, "GET", "/page", "127.0.0.1:7", nil)
	_, err := os.Stat(filepath.Join(s.Work, folder, "index.html"))
	if shellW.Code != 200 || other.Code != 403 || other.Body.String() != refusedToken+"\n" || *builds != 0 || !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("shell %d, other user %d %q, %d builds, %v", shellW.Code, other.Code, other.Body, *builds, err)
	}
	codes := make(chan int, 2)
	for range 2 {
		go func() { codes <- hit(r, "GET", "/page", "127.0.0.1:7", head("", tk)).Code }()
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
	go func() { done <- serveOn(s, ln, idle, "OFF", false, out) }()
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(time.Millisecond) {
		if m := regexp.MustCompile(`serving (http://127\.0\.0\.1:[0-9]+)/#token=([0-9a-f]{64}) `).FindStringSubmatch(out.String()); m != nil {
			return m[1], m[2], done, out
		}
	}
	t.Fatal("no printed address:", out.String())
	return
}

// TestServeListen (T15, T7) is one real listen: the printed token opens the page, a refresh rebuilds it without a restart, stdout
// holds the token once, and the server exits idle, not before: the last request's start plus the idle time (F4).
func TestServeListen(t *testing.T) {
	s := pageWorld(t)
	dir := filepath.Join(s.Work, folder)
	if err := os.MkdirAll(dir, 0o700); err != nil || os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html><body>OLD</body></html>"), 0o600) != nil {
		t.Fatal("old page", err)
	}
	idle := 600 * time.Millisecond
	base, tok, done, out := listening(t, s, idle)
	do := func(method, path string) string {
		req, err := http.NewRequest(method, base+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header = head(base, tok)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(resp.Body)
		if err != nil || resp.Body.Close() != nil || resp.StatusCode != 200 {
			t.Fatal(resp.StatusCode, err, string(b))
		}
		return string(b)
	}
	if !strings.Contains(do("GET", "/page"), "OLD") || do("POST", "/refresh") != "built\n" {
		t.Fatal("no old page or no refresh")
	}
	last := time.Now()
	if strings.Contains(do("GET", "/page"), "OLD") {
		t.Fatal("the page was not rebuilt")
	}
	if err := <-done; err != nil || time.Since(last) < idle || !strings.Contains(out.String(), "serve stopped, idle for 600ms") || strings.Count(out.String(), tok) != 1 {
		t.Fatalf("exit %v, %s after the last request: %q", err, time.Since(last), out.String())
	}
}

// TestServeRefusedIdle (T4b): a cross-site page's refused refreshes, with the loopback Host, do not keep the server up (N2).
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
		req, err := http.NewRequest("POST", base+"/refresh", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Origin", "http://evil.test")
		if resp, err := c.Do(req); err == nil && resp.Body.Close() != nil {
			t.Fatal("close")
		}
	}
	t.Fatal("refused-only traffic kept the server alive for 3 s past an idle of 300ms")
}

// TestServeFixedPort (T16): a fixed --port prints the reused-port line right after the address; --port 0 and no --port do not.
func TestServeFixedPort(t *testing.T) {
	s := pageWorld(t)
	y, err := os.ReadFile(filepath.Join(s.Package, "data", "dashboard.yaml"))
	short := regexp.MustCompile(`"serve_idle_s": [0-9]+`).ReplaceAll(y, []byte(`"serve_idle_s": 1`))
	if err != nil || bytes.Equal(short, y) {
		t.Fatal("no serve_idle_s to shorten", err)
	}
	s.Package = t.TempDir()
	if err := os.Mkdir(filepath.Join(s.Package, "data"), 0o700); err != nil || os.WriteFile(filepath.Join(s.Package, "data", "dashboard.yaml"), short, 0o600) != nil {
		t.Fatal("package copy", err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
	if err := ln.Close(); err != nil {
		t.Fatal(err)
	}
	const line = "serve: a fixed port reused on a host others share can be taken between runs; use --port 0 there"
	var wg sync.WaitGroup
	for _, args := range [][]string{{"serve", "--port", port}, {"serve", "--port", "0"}, {"serve"}} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var out bytes.Buffer
			err := Run(s, args, &out)
			lines, fixed := strings.Split(out.String(), "\n"), len(args) == 3 && args[2] != "0"
			if err != nil || strings.Contains(out.String(), line) != fixed || fixed && lines[1] != line {
				t.Errorf("%v: %v %q", args, err, out.String())
			}
		}()
	}
	wg.Wait()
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
