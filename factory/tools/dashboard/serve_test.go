// card: L-430PKP (task t-10689LOQ, node N5 SERVE)

package dashboard

import (
	"bytes"
	"io"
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
)

var tokenAttr = regexp.MustCompile(`data-token="([0-9a-z]+)"`)

// stood is a handler over a built page whose build is counted; hold, when set, blocks a build until released.
func stood(t *testing.T, hold chan struct{}) (r *refresher, builds *int) {
	t.Helper()
	s := pageWorld(t)
	buildPage(t, s)
	r = &refresher{s: s, token: "tok", hosts: map[string]bool{"127.0.0.1:7": true, "localhost:7": true}}
	n := 0
	var mu sync.Mutex
	r.build = func() error {
		mu.Lock()
		n++
		mu.Unlock()
		if hold != nil {
			<-hold
		}
		return nil
	}
	return r, &n
}

func hit(r *refresher, method, path, host string, hdr map[string]string) *httptest.ResponseRecorder {
	q := httptest.NewRequest(method, "http://"+host+"/", nil)
	q.URL.Path, q.Host = path, host
	for k, v := range hdr {
		q.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, q)
	return w
}

// TestServeRefusals is the 1b N5 list: each refusal answers its code and builds nothing; the pass rows build once.
func TestServeRefusals(t *testing.T) {
	good := map[string]string{"Origin": "http://127.0.0.1:7", "X-Refresh-Token": "tok"}
	with := func(k, v string) map[string]string {
		m := map[string]string{k: v}
		for a, b := range good {
			if a != k {
				m[a] = b
			}
		}
		return m
	}
	without := func(k string) map[string]string { m := with(k, ""); delete(m, k); return m }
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
		{"post without origin", "POST", "/refresh", "127.0.0.1:7", without("Origin"), 403, 0},
		{"no token", "POST", "/refresh", "127.0.0.1:7", without("X-Refresh-Token"), 403, 0},
		{"token one byte off", "POST", "/refresh", "127.0.0.1:7", with("X-Refresh-Token", "toc"), 403, 0},
		{"token longer", "POST", "/refresh", "127.0.0.1:7", with("X-Refresh-Token", "tok0"), 403, 0},
		{"GET refresh", "GET", "/refresh", "127.0.0.1:7", good, 404, 0},
		{"dotdot", "GET", "/../x", "127.0.0.1:7", nil, 404, 0},
		{"double slash", "GET", "//x", "127.0.0.1:7", nil, 404, 0},
		{"POST root", "POST", "/", "127.0.0.1:7", good, 404, 0},
		{"GET root without origin", "GET", "/", "127.0.0.1:7", nil, 200, 0},
		{"GET root foreign origin", "GET", "/", "127.0.0.1:7", map[string]string{"Origin": "http://evil.test"}, 403, 0},
		{"GET root bad host", "GET", "/", "evil.test", nil, 403, 0},
	}
	for _, c := range rows {
		t.Run(c.name, func(t *testing.T) {
			r, builds := stood(t, nil)
			w := hit(r, c.method, c.path, c.host, c.hdr)
			if w.Code != c.code || *builds != c.builds {
				t.Fatalf("%d, %d builds; want %d, %d: %s", w.Code, *builds, c.code, c.builds, w.Body)
			}
		})
	}
}

// TestServePage: the served page holds the per-run token in its button, the header's policy, the off line, and no meta policy.
func TestServePage(t *testing.T) {
	r, _ := stood(t, nil)
	w := hit(r, "GET", "/", "127.0.0.1:7", nil)
	body, csp := w.Body.String(), w.Header().Get("Content-Security-Policy")
	nonce := regexp.MustCompile(`nonce="([^"]+)"`).FindStringSubmatch(body)
	if m := tokenAttr.FindStringSubmatch(body); m == nil || m[1] != "tok" || nonce == nil || !strings.Contains(csp, "'nonce-"+nonce[1]+"'") ||
		!strings.Contains(csp, "connect-src 'self'") || strings.Contains(body, "http-equiv") || !strings.Contains(body, "Refresh is off here. On the computer holding") {
		t.Fatalf("csp %q, body tail %q", csp, body[max(0, len(body)-900):])
	}
}

// TestServeBusy: two refreshes at once make one build and one busy.
func TestServeBusy(t *testing.T) {
	hold := make(chan struct{})
	r, builds := stood(t, hold)
	hdr := map[string]string{"Origin": "http://127.0.0.1:7", "X-Refresh-Token": "tok"}
	first := make(chan int)
	go func() { first <- hit(r, "POST", "/refresh", "127.0.0.1:7", hdr).Code }()
	for deadline := time.Now().Add(5 * time.Second); r.run.TryLock() && time.Now().Before(deadline); {
		r.run.Unlock() // the first call has not taken the lock yet
		time.Sleep(time.Millisecond)
	}
	second := hit(r, "POST", "/refresh", "127.0.0.1:7", hdr)
	close(hold)
	if c := <-first; c != 200 || second.Code != 409 || !strings.Contains(second.Body.String(), "busy") || *builds != 1 {
		t.Fatalf("first %d, second %d %q, %d builds", c, second.Code, second.Body, *builds)
	}
}

// TestServeListen is one real listen on port 0: a refresh rebuilds the page without a restart, then the server exits idle, not before.
func TestServeListen(t *testing.T) {
	s := pageWorld(t)
	dir := filepath.Join(s.Work, folder)
	if err := os.MkdirAll(dir, 0o700); err != nil || os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html><body>OLD</body></html>"), 0o600) != nil {
		t.Fatal("old page", err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	idle, out, done := 600*time.Millisecond, &bytes.Buffer{}, make(chan error, 1)
	start := time.Now()
	go func() { done <- serveOn(s, ln, idle, out) }()
	base := "http://" + ln.Addr().String()
	get := func() string {
		resp, err := http.Get(base + "/")
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(resp.Body)
		if err != nil || resp.Body.Close() != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	old := get()
	req, err := http.NewRequest("POST", base+"/refresh", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", base)
	req.Header.Set("X-Refresh-Token", tokenAttr.FindStringSubmatch(old)[1])
	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp.Body.Close() != nil || resp.StatusCode != 200 || !strings.Contains(old, "OLD") || strings.Contains(get(), "OLD") {
		t.Fatalf("refresh: %v %v", err, resp)
	}
	if err := <-done; err != nil || time.Since(start) < idle || !strings.Contains(out.String(), "serve stopped, idle for 600ms") {
		t.Fatalf("exit %v after %s: %q", err, time.Since(start), out)
	}
}

// TestServeVerb: the port edges, the launch refusal and a taken port, each refused with its door, none listening.
func TestServeVerb(t *testing.T) {
	for _, a := range [][]string{{"serve", "--port", "65536"}, {"serve", "--port", "-1"}, {"serve", "--port", "http"}, {"serve", "--port"}, {"serve", "x"}, {"serve", "--port", "+1"}, {"serve", "--port", "1", "2"}} {
		if CheckArgs(a) == nil {
			t.Errorf("%v accepted", a)
		}
	}
	for _, a := range [][]string{{"serve"}, {"serve", "--port", "0"}, {"serve", "--port", "65535"}} {
		if err := CheckArgs(a); err != nil {
			t.Errorf("%v: %v", a, err)
		}
	}
	s := pageWorld(t)
	t.Setenv("FACTORY_KIND", "")
	if err := Run(s, []string{"serve"}, io.Discard); err == nil || !strings.Contains(err.Error(), "run it in your terminal") {
		t.Errorf("launch: %v", err)
	}
	if err := os.Unsetenv("FACTORY_KIND"); err != nil {
		t.Fatal(err)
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
	if err := Run(s, []string{"serve", "--port", port}, io.Discard); err == nil || !strings.Contains(err.Error(), "serve: port "+port+" taken") || !strings.Contains(err.Error(), "--port 0") {
		t.Errorf("taken: %v", err)
	}
}
