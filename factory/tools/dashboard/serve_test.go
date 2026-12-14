// card: C4-6

package dashboard

import (
	"errors"
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	hostadapter "factory/tools/host_adapter"
	"factory/tools/install"
	"factory/tools/local"
)

// expected from: dashboard-cost-capture N5, rule 13. No token, script
// or network access on disk. The command keeps the selected manifest.
func TestOfflineRefresh(t *testing.T) {
	s := dashboardWorld(t)
	text := snapshotText(t, s)
	if !strings.Contains(text, "Refresh is off here") || !strings.Contains(text, "factory dashboard serve --input runs.json") || strings.Contains(text, "<script nonce") || strings.Contains(text, "data-token=") {
		t.Fatal("missing offline door or live data in offline page")
	}
	for _, args := range [][]string{{"--port", "65536"}, {"--port", "-1"}, {"--port", "x"}, {"--port", "0", "--port", "0"}, {"--input", "../x.json"}, {"--input", ""}, {"--host", "localhost"}, {"--port"}} {
		if err := Run(s, append([]string{"serve"}, args...), io.Discard); err == nil {
			t.Fatal("invalid options accepted", args)
		}
	}
}

type serveOutput chan string

func (o serveOutput) Write(b []byte) (int, error) {
	o <- strings.TrimSpace(string(b))
	return len(b), nil
}

func waitServe[T any](t *testing.T, events <-chan T) (value T) {
	t.Helper()
	select {
	case value = <-events:
	case <-time.After(3 * time.Second):
		t.Fatal("dashboard response timed out")
	}
	return value
}

func attr(t *testing.T, html, key string) string {
	t.Helper()
	_, tail, ok := strings.Cut(html, key+`="`)
	value, _, end := strings.Cut(tail, `"`)
	if !ok || !end || len(value) < 20 {
		t.Fatal("missing or short", key)
	}
	return value
}

// Keep the real approved digest and the selected local probe for the
// refresh test. The usage imports remain outside the installed package.
func approvedDashboard(t *testing.T) local.Store {
	t.Helper()
	s := dashboardWorld(t)
	src := s.Package
	if err := os.CopyFS(filepath.Join(src, "data", "hosts"), os.DirFS("../../data/hosts")); err != nil {
		t.Fatal(err)
	}
	hosts, err := os.ReadDir(filepath.Join(src, "data", "hosts"))
	if err != nil || len(hosts) == 0 {
		t.Fatal("no shipped profile", err)
	}
	id := strings.TrimSuffix(hosts[0].Name(), ".yaml")
	t.Setenv("FACTORY_HOST_PROFILE", id)
	if err := os.Mkdir(filepath.Join(src, "bin"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"START.md", "bin/factory"} {
		if err := os.WriteFile(filepath.Join(src, name), []byte("fixture"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	var digest strings.Builder
	if err := install.Run(src, "sample", []string{"--digest"}, &digest); err != nil {
		t.Fatal(err)
	}
	s.Project, err = filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	s.ApprovedDigest = strings.TrimSpace(digest.String())
	if err := install.Run(src, "sample", []string{"--project", s.Project, "--trust-sha256", s.ApprovedDigest}, io.Discard); err != nil {
		t.Fatal(err)
	}
	old := s.Work
	s.Work = filepath.Join(s.Project, ".light-factory")
	s.Package = filepath.Join(s.Work, "factory")
	if err := os.CopyFS(filepath.Join(s.Work, "dashboard"), os.DirFS(filepath.Join(old, "dashboard"))); err != nil {
		t.Fatal(err)
	}
	if err := hostadapter.Run(s, []string{"probe", "--profile", id}, io.Discard); err != nil {
		t.Fatal(err)
	}
	return s
}

// expected from: dashboard-cost-capture N5. A local server reads again
// only after an authorized click. Every amount here uses fixtureRates.
func TestServeCost(t *testing.T) {
	s := approvedDashboard(t)
	out := make(serveOutput, 2)
	done := make(chan error, 1)
	before := snapshotText(t, s)
	go func() { done <- serve(s, []string{"--port", "0", "--input", "runs.json"}, out, time.Second) }()
	url := waitServe(t, out)
	const local = "http://127.0.0.1:"
	if !strings.HasPrefix(url, local) || !strings.HasSuffix(url, "/") {
		t.Fatal("not a loopback URL")
	}
	port := strings.TrimSuffix(strings.TrimPrefix(url, local), "/")
	if err := serve(s, []string{"--port", port}, io.Discard, time.Second); err == nil || !strings.Contains(err.Error(), "--port 0") {
		t.Fatal("missing port door")
	}
	client := http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}}
	var token string
	visit := func(method, path string, want int) string {
		t.Helper()
		req, err := http.NewRequest(method, url+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		if method == "POST" {
			req.Header.Set("Origin", strings.TrimSuffix(url, "/"))
			req.Header.Set("X-Factory-Refresh", token)
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(resp.Body)
		if err = errors.Join(err, resp.Body.Close()); err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != want || resp.Header.Get("Cache-Control") != "no-store" || resp.Header.Get("Referrer-Policy") != "same-origin" || resp.Header.Get("Access-Control-Allow-Origin") != "" {
			t.Fatal("bad response", resp.StatusCode)
		}
		if method == "GET" {
			csp := resp.Header.Get("Content-Security-Policy")
			nonce := attr(t, string(data), "nonce")
			if !strings.Contains(csp, "'nonce-"+nonce+"'") || !strings.Contains(csp, "connect-src 'self'") || !strings.Contains(csp, "frame-ancestors 'none'") {
				t.Fatal("weak content policy")
			}
		} else if strings.Contains(string(data), "USD") {
			t.Fatal("cost outside view")
		}
		return string(data)
	}
	first := visit("GET", "", 200)
	token = attr(t, first, "data-token")
	if !strings.Contains(first, "7.00 USD") || strings.Contains(first, s.Work) {
		t.Fatal("unexpected initial page")
	}
	put(t, s, "sa.jsonl", line("sa", "a", 0, 2000000))
	visit("POST", "refresh", 204)
	next := visit("GET", "", 200)
	if !strings.Contains(next, "8.00 USD") || attr(t, next, "nonce") == attr(t, first, "nonce") || attr(t, next, "data-token") != token {
		t.Fatal("refresh or nonce failed")
	}
	// Expected from A45 K2 and N5. A trusted page cannot switch to an
	// unapproved rate or read another session after losing the marker.
	changed := strings.Replace(fixtureRates, `"in":1`, `"in":3`, 1)
	rates := filepath.Join(s.Package, "data", "rates.yaml")
	if err := os.WriteFile(rates, []byte(changed), 0600); err != nil {
		t.Fatal(err)
	}
	visit("POST", "refresh", 500)
	if !strings.Contains(visit("GET", "", 200), "8.00 USD") {
		t.Fatal("unapproved tariff published")
	}
	if err := os.WriteFile(rates, []byte(fixtureRates), 0600); err != nil {
		t.Fatal(err)
	}
	visit("POST", "refresh", 204)
	if err := os.Remove(filepath.Join(s.Work, "host-probe.json")); err != nil {
		t.Fatal(err)
	}
	put(t, s, "sa.jsonl", line("sa", "a", 0, 0))
	visit("POST", "refresh", 500)
	if !strings.Contains(visit("GET", "", 200), "8.00 USD") {
		t.Fatal("page rebuilt without probe")
	}
	if err := hostadapter.Run(s, []string{"probe", "--profile", os.Getenv("FACTORY_HOST_PROFILE")}, io.Discard); err != nil {
		t.Fatal(err)
	}
	put(t, s, "runs.json", "invalid")
	visit("POST", "refresh", 500)
	if !strings.Contains(visit("GET", "", 200), "8.00 USD") {
		t.Fatal("lost last successful refresh")
	}
	data, err := s.Read("dashboard/index.html")
	if err != nil || html.UnescapeString(string(data)) != before || strings.Contains(string(data), token) {
		t.Fatal("changed the offline file")
	}
	if err = waitServe(t, done); err != nil || len(out) != 1 || !strings.Contains(<-out, "idle") {
		t.Fatal("idle stop", err)
	}
}

// expected from: N5 Host, Origin and token are independent. None of the
// rejected requests may start a build, even with an otherwise valid token.
func TestRefreshBoundary(t *testing.T) {
	const host = "localhost:9999"
	const origin = "http://" + host
	grant := func() *http.Request {
		req := httptest.NewRequest("POST", "/refresh", nil)
		req.Host = host
		req.Header.Set("Origin", origin)
		req.Header.Set("X-Factory-Refresh", "expected")
		return req
	}
	touched := 0
	h := &costServer{host: "127.0.0.1:9999", localHost: host, token: "expected", touch: func() { touched++ },
		build: func() (pageView, error) { t.Fatal("unauthorized build"); return pageView{}, nil }}
	for _, tc := range []struct {
		change func(*http.Request)
		status int
	}{
		{func(r *http.Request) { r.Host = "other:9999"; r.Header.Set("Origin", "http://other:9999") }, 403},
		{func(r *http.Request) { r.Host = "localhost:9998" }, 403},
		{func(r *http.Request) {
			r.Method = "GET"
			r.RequestURI = "/"
			r.Header.Del("Origin")
			r.Header.Set("Sec-Fetch-Site", "cross-site")
		}, 403},
		{func(r *http.Request) { r.Header.Set("Origin", "http://127.0.0.1:9999") }, 403},
		{func(r *http.Request) { r.Header.Set("Origin", "https://example.invalid") }, 403},
		{func(r *http.Request) { r.Header.Add("Origin", origin) }, 403},
		{func(r *http.Request) { r.Header.Del("Origin") }, 403},
		{func(r *http.Request) { r.Header.Set("Origin", "null") }, 403},
		{func(r *http.Request) { r.Header.Del("X-Factory-Refresh") }, 403},
		{func(r *http.Request) { r.Header.Set("X-Factory-Refresh", "mismatch") }, 403},
		{func(r *http.Request) { r.Header.Add("X-Factory-Refresh", "expected") }, 403},
		{func(r *http.Request) { r.ContentLength = 1 }, 403},
		{func(r *http.Request) { r.TransferEncoding = []string{"chunked"} }, 403},
		{func(r *http.Request) { r.Method = "GET" }, 404},
		{func(r *http.Request) { r.RequestURI = "/../x" }, 404},
		{func(r *http.Request) { r.RequestURI = "/refresh?input=x" }, 404},
		{func(r *http.Request) { r.Method = "OPTIONS" }, 404},
	} {
		r := grant()
		tc.change(r)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.status || w.Header().Get("Access-Control-Allow-Origin") != "" || strings.Contains(w.Body.String(), "expected") {
			t.Errorf("status %d, want %d", w.Code, tc.status)
		}
	}
	for _, tc := range []struct {
		err    error
		status int
	}{{local.ErrBusy, 409}, {errors.New("private input"), 500}} {
		h.build = func() (pageView, error) { return pageView{}, tc.err }
		w := httptest.NewRecorder()
		h.ServeHTTP(w, grant())
		if w.Code != tc.status || touched != 0 || strings.Contains(w.Body.String(), "private input") {
			t.Fatal("failed refresh leaked details or kept the server alive")
		}
	}
	entered, release, done := make(chan bool, 1), make(chan bool), make(chan bool, 1)
	h.build = func() (pageView, error) { entered <- true; <-release; return pageView{}, nil }
	a, b := httptest.NewRecorder(), httptest.NewRecorder()
	go func() { h.ServeHTTP(a, grant()); done <- true }()
	waitServe(t, entered)
	second := make(chan bool, 1)
	go func() { h.ServeHTTP(b, grant()); second <- true }()
	waitServe(t, second)
	close(release)
	waitServe(t, done)
	if b.Code != 409 || strings.TrimSpace(b.Body.String()) != "busy" || a.Code != 204 || len(entered) != 0 || touched != 1 {
		t.Fatal("concurrent build was not refused")
	}
}
