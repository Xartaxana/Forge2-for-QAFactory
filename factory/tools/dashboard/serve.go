// card: L-430PKP (task t-10689LOQ, node N5 SERVE of the dashboard free cut)
// Access rule: the token travels in the printed address's fragment, sessionStorage per origin and one request header; no cookie,
// no query (review t-10695LOQ N1: a cookie on 127.0.0.1 reaches every port of the host).

package dashboard

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"html"
	"io"
	"io/fs"
	"net"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"factory/tools/local"
)

// serveForm is the serve row of the verb table.
const serveForm = "serve [--port N]"

const (
	// tokenHeader is the one carrier a request presents the token in: a custom header forces a preflight on a cross-site fetch,
	// and a no-cors request cannot carry it.
	tokenHeader = "X-Dashboard-Token"
	// refusedToken is the one text of both token refusals; its door is the printed address (a reload alone no longer helps).
	refusedToken = "refused: token; open the address dashboard serve printed (a restarted server prints a new one)"
	// fixedPort follows the address line for a fixed --port: whoever holds the port between runs can keep origin state (an HTTP
	// cache entry, a service worker) that reads the next run's address (plan review t-10699LOQ P1, Lead's ruling Q3 (a)).
	fixedPort = "serve: a fixed port reused on a host others share can be taken between runs; use --port 0 there"
)

var portMask = regexp.MustCompile(`^[0-9]{1,5}$`)

// cspMeta is the page's own policy: the shell would adopt it with the swapped document and its default-src would block the refresh fetch.
var cspMeta = regexp.MustCompile(`<meta http-equiv="Content-Security-Policy"[^>]*>\n?`)

// servePort reads `[--port N]`: N is digits, 0 (a free port, the default) to 65535; a word, a sign or 65536 is refused.
func servePort(args []string) (int, error) {
	if len(args) == 0 {
		return 0, nil
	}
	form := "dashboard " + serveForm
	if len(args) != 2 || args[0] != "--port" {
		return 0, local.Usage("expected --port N alone after serve", form)
	}
	n, err := strconv.Atoi(args[1])
	if !portMask.MatchString(args[1]) || err != nil || n > 65535 {
		return 0, local.Usage(fmt.Sprintf("--port %q is not a number from 0 to 65535", args[1]), form)
	}
	return n, nil
}

// Serve is a person's command: a server must never block an agent's shell, and the one launch refusal is cmd/factory's operatorProject
// (review t-10692LOQ F10). It listens on 127.0.0.1 alone and returns after serve_idle_s with no request.
func Serve(s local.Store, args []string, out io.Writer) error {
	port, err := servePort(args)
	if err != nil {
		return err
	}
	c, err := loadConfig(s.Package)
	if err != nil {
		return fmt.Errorf("package data dashboard.yaml: %w", err)
	}
	idle := c.Limits["serve_idle_s"]
	if idle <= 0 {
		return errors.New("package data dashboard.yaml: limit serve_idle_s is missing or not positive")
	}
	ln, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(port))
	if errors.Is(err, syscall.EADDRINUSE) {
		return fmt.Errorf("serve: port %d taken; use --port 0 for a free one", port)
	}
	if err != nil {
		return fmt.Errorf("serve: %s", local.Cause(err))
	}
	return serveOn(s, ln, time.Duration(idle)*time.Second, text(c.Labels["en"]).offLine(s), port != 0, out)
}

// offLine is the static refresh line of the page and of the shell, one helper for both (page.go::Build moves onto it at landing:
// page.go is held by another task this round).
func (t text) offLine(s local.Store) string { return t.f("refresh_off", s.RedactText(shownPlace(s))) }

// refresher is one server's state: the per-run token and the one build at a time.
type refresher struct {
	s     local.Store
	token string
	off   string          // the shell's static line: what a tab shows while no page stands in it (scripts off, a failed fetch)
	hosts map[string]bool // Host values and Origin hosts that pass
	run   sync.Mutex
	build func() error
	alive func()     // the idle clock restarts here, only after a request passes every check (N2); nil in a test of the handler alone
	errs  chan error // the first failure of a shutdown or of a write to a client, joined into the verb's result
}

// note keeps the first failure that has no response to carry it.
func (r *refresher) note(err error) {
	if err != nil {
		select {
		case r.errs <- err:
		default:
		}
	}
}

func serveOn(s local.Store, ln net.Listener, idle time.Duration, off string, fixed bool, out io.Writer) error {
	tok := make([]byte, 32)
	if _, err := rand.Read(tok); err != nil {
		return errors.Join(err, ln.Close())
	}
	port := strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
	r := &refresher{s: s, token: hex.EncodeToString(tok), off: off, hosts: map[string]bool{"127.0.0.1:" + port: true, "localhost:" + port: true}, errs: make(chan error, 1)}
	r.build = func() error { return page(s, time.Now(), io.Discard) }
	return r.listen(ln, idle, fixed, out)
}

func (r *refresher) listen(ln net.Listener, idle time.Duration, fixed bool, out io.Writer) error {
	srv := &http.Server{Handler: r, ReadHeaderTimeout: 5 * time.Second}
	down := make(chan struct{}) // closed when the timer's Shutdown has returned: its error is read after that, not before (F12)
	timer := time.AfterFunc(idle, func() {
		r.note(srv.Shutdown(context.Background()))
		close(down)
	})
	r.alive = func() { timer.Reset(idle) } // the clock runs from the start of the last request that passed every check
	// The token is in the printed address's fragment and nowhere else: a browser never sends a fragment to a server or in a Referer.
	lines := fmt.Sprintf("dashboard: serving http://%s/#token=%s (stops after %s with no request; Ctrl-C ends it sooner)\n", ln.Addr(), r.token, idle)
	if fixed {
		lines += fixedPort + "\n"
	}
	if _, err := io.WriteString(out, lines); err != nil {
		timer.Stop()
		return errors.Join(err, srv.Close())
	}
	err := srv.Serve(ln)
	timer.Stop()
	if !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve: %s", local.Cause(err))
	}
	<-down // Serve returns the moment Shutdown starts; only the timer calls it
	_, err = fmt.Fprintf(out, "dashboard: serve stopped, idle for %s\n", idle)
	select {
	case first := <-r.errs:
		err = errors.Join(err, first)
	default:
	}
	return err
}

// ServeHTTP checks Host, then Origin, then refuses any query (no carrier reads one: a token there stays in history and logs, N4),
// then routes; a refusal builds nothing and leaves the idle clock alone.
func (r *refresher) ServeHTTP(w http.ResponseWriter, q *http.Request) {
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "no-store")
	h.Set("Referrer-Policy", "no-referrer")
	if !r.hosts[q.Host] { // a name that is not the loopback pair is a DNS rebinding
		http.Error(w, "refused: host", http.StatusForbidden)
		return
	}
	if o := q.Header.Get("Origin"); o != "" && !(strings.HasPrefix(o, "http://") && r.hosts[strings.TrimPrefix(o, "http://")]) {
		http.Error(w, "refused: origin", http.StatusForbidden)
		return
	}
	switch {
	case q.URL.RawQuery != "":
		http.NotFound(w, q)
	case q.Method == http.MethodGet && q.URL.Path == "/":
		r.shell(w)
	case q.Method == http.MethodGet && q.URL.Path == "/page":
		if r.passed(w, q) {
			r.pageBody(w)
		}
	case q.Method == http.MethodPost && q.URL.Path == "/refresh":
		r.refresh(w, q)
	default:
		http.NotFound(w, q)
	}
}

// same is the one constant-time comparison of a presented value with the run's token.
func (r *refresher) same(v string) bool {
	return subtle.ConstantTimeCompare([]byte(v), []byte(r.token)) == 1
}

// passed is the token door of /page and /refresh: exactly one header value equal to the run's token, else refusedToken, which never
// echoes what was presented; only a request that passes restarts the idle clock (review t-10695LOQ N2).
func (r *refresher) passed(w http.ResponseWriter, q *http.Request) bool {
	if v := q.Header.Values(tokenHeader); len(v) != 1 || !r.same(v[0]) {
		http.Error(w, refusedToken, http.StatusForbidden)
		return false
	}
	if r.alive != nil {
		r.alive()
	}
	return true
}

func (r *refresher) refresh(w http.ResponseWriter, q *http.Request) {
	if q.Header.Get("Origin") == "" { // only the page's own fetch is a browser's POST: no Origin is not a page
		http.Error(w, "refused: origin", http.StatusForbidden)
		return
	}
	if !r.passed(w, q) {
		return
	}
	if err := r.built(); err != nil {
		code := http.StatusInternalServerError
		if errors.Is(err, errBusy) {
			code = http.StatusConflict
		}
		http.Error(w, r.s.RedactText(err.Error()), code)
		return
	}
	_, err := io.WriteString(w, "built\n")
	r.note(err)
}

var errBusy = errors.New("busy: a refresh is running")

// built runs one build; a second caller while one runs gets busy and builds nothing.
func (r *refresher) built() error {
	if !r.run.TryLock() {
		return errBusy
	}
	defer r.run.Unlock()
	return r.build()
}

// first reads the page, building it when none stands, under the lock: two first visits make one build and both read it (F6).
func (r *refresher) first() ([]byte, error) {
	r.run.Lock()
	defer r.run.Unlock()
	b, err := r.s.Read(folder + "/index.html")
	if errors.Is(err, fs.ErrNotExist) {
		if err = r.build(); err == nil {
			b, err = r.s.Read(folder + "/index.html")
		}
	}
	return b, err
}

// shell is GET /, open to anyone who reaches the port: no money byte and no token, only the static off line and the script that
// fetches /page with the stored token. It builds nothing, so a page in another party's hands cannot make the server work.
func (r *refresher) shell(w http.ResponseWriter) {
	nb := make([]byte, 16)
	if _, err := rand.Read(nb); err != nil {
		http.Error(w, "no nonce", http.StatusInternalServerError)
		return
	}
	nonce := base64.RawURLEncoding.EncodeToString(nb)
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; script-src 'nonce-"+nonce+"'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, err := io.WriteString(w, shell(nonce, r.off))
	r.note(err)
}

// pageBody is GET /page past the token: the last page built (one is built when none stands) without its meta policy.
func (r *refresher) pageBody(w http.ResponseWriter) {
	b, err := r.s.Read(folder + "/index.html")
	if errors.Is(err, fs.ErrNotExist) {
		b, err = r.first()
	}
	if err != nil {
		http.Error(w, r.s.RedactText(local.Cause(err)), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, err = io.WriteString(w, cspMeta.ReplaceAllString(string(b), ""))
	r.note(err)
}

// shell is the page a tab opens at the printed address. Its script (a) moves a `#token=` fragment into sessionStorage, which is per
// origin, and strips it from the address and history; (b) keeps the static line; (c) reloads on a pasted new address; (d) fetches
// /page with the token header and swaps the whole document for it, then binds the page's own note and button (read by id, page.go);
// (e) a failed fetch puts the static line back. A refusal's text goes into the note.
func shell(nonce, off string) string {
	return `<!doctype html><html lang="en"><head><meta charset="utf-8"></head><body><p id="refresh-note" class="note">` + html.EscapeString(off) +
		`</p><script nonce="` + nonce + `">var n=document.getElementById("refresh-note"),off=n.textContent,h=location.hash;
if(h.indexOf("#token=")===0){sessionStorage.setItem("token",h.slice(7));history.replaceState(null,"","/")}
var hd={"X-Dashboard-Token":sessionStorage.getItem("token")||""};
onhashchange=function(){if(location.hash.indexOf("#token=")===0){location.reload()}};
fetch("/page",{headers:hd}).then(function(x){return x.text().then(function(s){if(!x.ok){n.textContent=s;return}
var d=new DOMParser().parseFromString(s,"text/html");document.replaceChild(document.adoptNode(d.documentElement),document.documentElement);
var m=document.getElementById("refresh-note"),b=document.getElementById("refresh"),o=m.textContent;m.textContent="";b.disabled=false;
b.onclick=function(){fetch("/refresh",{method:"POST",headers:hd}).then(function(y){if(y.ok){location.reload()}else{y.text().then(function(e){m.textContent=e})}}).catch(function(){m.textContent=o})}})}).catch(function(){n.textContent=off})</script></body></html>`
}
