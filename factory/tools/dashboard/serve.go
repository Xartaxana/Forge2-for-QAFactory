// card: L-430PKP (task t-10689LOQ, node N5 SERVE of the dashboard free cut)

package dashboard

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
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

var portMask = regexp.MustCompile(`^[0-9]{1,5}$`)

// cspMeta is the page's own policy: the served copy drops it for the header's, which also lets the nonce script run.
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
	return serveOn(s, ln, time.Duration(idle)*time.Second, out)
}

// refresher is one server's state: the per-run token and the one build at a time.
type refresher struct {
	s      local.Store
	token  string
	cookie string          // dashboard_<port>: a cookie is not scoped by port, so each server names its own
	hosts  map[string]bool // Host values and Origin hosts that pass
	run    sync.Mutex
	build  func() error
	alive  func()     // the idle clock restarts here, after the Host check only (F3); nil in a test of the handler alone
	errs   chan error // the first failure of a shutdown or of a write to a client, joined into the verb's result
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

func serveOn(s local.Store, ln net.Listener, idle time.Duration, out io.Writer) error {
	tok := make([]byte, 32)
	if _, err := rand.Read(tok); err != nil {
		return errors.Join(err, ln.Close())
	}
	port := strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
	r := &refresher{s: s, token: hex.EncodeToString(tok), cookie: "dashboard_" + port, hosts: map[string]bool{"127.0.0.1:" + port: true, "localhost:" + port: true}, errs: make(chan error, 1)}
	r.build = func() error { return page(s, time.Now(), io.Discard) }
	return r.listen(ln, idle, out)
}

func (r *refresher) listen(ln net.Listener, idle time.Duration, out io.Writer) error {
	srv := &http.Server{Handler: r, ReadHeaderTimeout: 5 * time.Second}
	down := make(chan struct{}) // closed when the timer's Shutdown has returned: its error is read after that, not before (F12)
	timer := time.AfterFunc(idle, func() {
		r.note(srv.Shutdown(context.Background()))
		close(down)
	})
	r.alive = func() { timer.Reset(idle) } // the clock runs from the start of the last request that passed the Host check
	// The token is in the printed address and nowhere else: the browser takes it into a cookie at the first GET.
	if _, err := fmt.Fprintf(out, "dashboard: serving http://%s/?token=%s (stops after %s with no request; Ctrl-C ends it sooner)\n", ln.Addr(), r.token, idle); err != nil {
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

// ServeHTTP checks Host, then Origin, then routes; a refusal builds nothing.
func (r *refresher) ServeHTTP(w http.ResponseWriter, q *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	if !r.hosts[q.Host] { // a name that is not the loopback pair is a DNS rebinding
		http.Error(w, "refused: host", http.StatusForbidden)
		return
	}
	if r.alive != nil {
		r.alive()
	}
	if o := q.Header.Get("Origin"); o != "" && !(strings.HasPrefix(o, "http://") && r.hosts[strings.TrimPrefix(o, "http://")]) {
		http.Error(w, "refused: origin", http.StatusForbidden)
		return
	}
	switch {
	case q.Method == http.MethodGet && q.URL.Path == "/":
		r.root(w, q)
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

// root is the page's door (127.0.0.1 is not per-user, review t-10692LOQ F2): the cookie decides; a lone query token equal to the run's
// sets the cookie and sends her to a bare `/` (the token never stays in a Location or a history entry); anything else gets no page byte.
func (r *refresher) root(w http.ResponseWriter, q *http.Request) {
	if c, err := q.Cookie(r.cookie); err == nil && r.same(c.Value) {
		r.page(w)
		return
	}
	if v := q.URL.Query()["token"]; len(v) == 1 && r.same(v[0]) {
		http.SetCookie(w, &http.Cookie{Name: r.cookie, Value: r.token, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
		http.Redirect(w, q, "/", http.StatusSeeOther)
		return
	}
	http.Error(w, "refused: open the address dashboard serve printed", http.StatusForbidden)
}

func (r *refresher) refresh(w http.ResponseWriter, q *http.Request) {
	if q.Header.Get("Origin") == "" { // only the page's own fetch is a browser's POST: no Origin is not a page
		http.Error(w, "refused: origin", http.StatusForbidden)
		return
	}
	if c, err := q.Cookie(r.cookie); err != nil || !r.same(c.Value) {
		http.Error(w, "refused: token; reload through the address the server printed (the server restarted)", http.StatusForbidden)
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
	html, err := r.s.Read(folder + "/index.html")
	if errors.Is(err, fs.ErrNotExist) {
		if err = r.build(); err == nil {
			html, err = r.s.Read(folder + "/index.html")
		}
	}
	return html, err
}

// page serves the last page built (one is built when none stands) with the refresh script and the header's policy.
func (r *refresher) page(w http.ResponseWriter) {
	html, err := r.s.Read(folder + "/index.html")
	if errors.Is(err, fs.ErrNotExist) {
		html, err = r.first()
	}
	if err != nil {
		http.Error(w, r.s.RedactText(local.Cause(err)), http.StatusInternalServerError)
		return
	}
	nb := make([]byte, 16)
	if _, err := rand.Read(nb); err != nil {
		http.Error(w, "no nonce", http.StatusInternalServerError)
		return
	}
	nonce := base64.RawURLEncoding.EncodeToString(nb)
	body := cspMeta.ReplaceAllString(string(html), "")
	snippet := script(nonce)
	if i := strings.LastIndex(body, "</body>"); i >= 0 {
		body = body[:i] + snippet + body[i:]
	} else {
		body += snippet
	}
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; script-src 'nonce-"+nonce+"'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, err = io.WriteString(w, body)
	r.note(err)
}

// script is the served copy's only addition. The page already holds the off line and a disabled button (page.go); the script, which
// runs only here, clears the line and enables the button, and puts the line back when a fetch fails. The cookie rides the fetch.
func script(nonce string) string {
	return `<script nonce="` + nonce + `">var b=document.getElementById("refresh"),n=document.getElementById("refresh-note"),off=n.textContent;
n.textContent="";b.disabled=false;
b.onclick=function(){fetch("/refresh",{method:"POST"}).then(function(x){if(x.ok){location.reload()}else{x.text().then(function(t){n.textContent=t})}}).catch(function(){n.textContent=off})};</script>
`
}
