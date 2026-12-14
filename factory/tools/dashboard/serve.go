// card: C4-6

package dashboard

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	hostadapter "factory/tools/host_adapter"
	"factory/tools/install"
	"factory/tools/local"
)

const Usage = "dashboard page [--input runs.json] | dashboard serve [--input runs.json] [--port N]"

func serveOptions(args []string) (string, string, error) {
	name, port := "", ""
	bad := errors.New("usage: factory " + Usage + " (port 0-65535)")
	for len(args) > 0 {
		if len(args) < 2 || args[1] == "" {
			return "", "", bad
		}
		switch {
		case args[0] == "--input" && name == "":
			name = args[1]
		case args[0] == "--port" && port == "":
			n, err := strconv.ParseUint(args[1], 10, 16)
			if err != nil {
				return "", "", bad
			}
			port = strconv.FormatUint(n, 10)
		default:
			return "", "", bad
		}
		args = args[2:]
	}
	return name, fallback(port, "0"), nil
}

type costServer struct {
	host, localHost, token string
	build                  func() (pageView, error)
	touch                  func()
	busy                   sync.Mutex
	current                atomic.Pointer[pageView]
}

// Retain the operator's approved digest for the life of the server.
// A package update or lost probe must not replace the last trusted view.
func verifySource(s local.Store) error {
	if err := install.Verify(s.Package, s.Work, s.ApprovedDigest); err != nil {
		return err
	}
	if err := hostadapter.Checked(s); err != nil {
		return err
	}
	return install.CheckWork(s.Work)
}

func livePage(s local.Store, name string) (pageView, error) {
	if err := verifySource(s); err != nil {
		return pageView{}, err
	}
	v, err := buildPage(s, name, false)
	if err != nil {
		return pageView{}, err
	}
	return v, verifySource(s)
}

// Nothing sent by the browser selects a file, command, rate or session.
// Keep only a trusted view in memory: index.html can have been replaced.
func serve(s local.Store, args []string, out io.Writer, idle time.Duration) error {
	name, port, err := serveOptions(args)
	if err != nil {
		return err
	}
	s.Wait = -1 // refuse another page builder, never queue a refresh
	h := &costServer{token: rand.Text(), build: func() (pageView, error) { return livePage(s, name) }}
	initial, err := h.build()
	if err != nil {
		return errors.New("serve: check the private dashboard folder and selected local inputs, then retry")
	}
	h.current.Store(&initial)
	ln, err := net.Listen("tcp4", "127.0.0.1:"+port)
	if err != nil {
		return fmt.Errorf("serve: port %s taken or unavailable; use --port 0", port)
	}
	h.host = ln.Addr().String()
	h.localHost = "localhost:" + strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
	if _, err = fmt.Fprintln(out, "http://"+h.host+"/"); err != nil {
		return errors.Join(err, ln.Close())
	}
	srv := &http.Server{Handler: h, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 5 * time.Second,
		WriteTimeout: 30 * time.Second, IdleTimeout: 15 * time.Second, MaxHeaderBytes: 4096,
		DisableGeneralOptionsHandler: true, ErrorLog: log.New(io.Discard, "", 0)}
	timer := time.NewTimer(idle)
	defer timer.Stop()
	h.touch = func() { timer.Reset(idle) }
	done := make(chan bool, 1)
	go func() { done <- errors.Is(srv.Serve(ln), http.ErrServerClosed) }()
	select {
	case <-done:
		return errors.New("serve: stopped unexpectedly; retry with --port 0")
	case <-timer.C:
		ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
		defer cancel()
		err = srv.Shutdown(ctx)
		closed := <-done
		if err != nil || !closed {
			return errors.New("serve: could not close the local listener")
		}
		_, err = fmt.Fprintln(out, "serve: stopped after being idle")
		return err
	}
}

func (h *costServer) sameOrigin(r *http.Request) bool {
	if r.Host != h.host && r.Host != h.localHost || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		return false
	}
	origins := r.Header.Values("Origin")
	if len(origins) == 0 {
		return r.Method != http.MethodPost || r.RequestURI != "/refresh"
	}
	return len(origins) == 1 && origins[0] == "http://"+r.Host
}

func (h *costServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// Preserve the exact Origin on a browser POST without leaking a
	// referrer cross-site. An absent or null refresh origin is refused.
	w.Header().Set("Referrer-Policy", "same-origin")
	w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
	w.Header().Set("Cross-Origin-Opener-Policy", "same-origin")
	if !h.sameOrigin(r) || r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		w.Header().Set("Connection", "close")
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	switch r.Method + " " + r.RequestURI {
	case "GET /":
		view := *h.current.Load()
		view.Token, view.Nonce = h.token, rand.Text()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'nonce-"+view.Nonce+"'; style-src 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		if err := page.Execute(w, view); err == nil {
			h.touch()
		}
	case "POST /refresh":
		h.refresh(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (h *costServer) refresh(w http.ResponseWriter, r *http.Request) {
	keys := r.Header.Values("X-Factory-Refresh")
	if len(keys) != 1 || subtle.ConstantTimeCompare([]byte(keys[0]), []byte(h.token)) != 1 {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if !h.busy.TryLock() {
		http.Error(w, "busy", http.StatusConflict)
		return
	}
	defer h.busy.Unlock()
	view, err := h.build()
	if errors.Is(err, local.ErrBusy) {
		http.Error(w, "busy", http.StatusConflict)
		return
	}
	if err != nil {
		http.Error(w, "refresh failed", http.StatusInternalServerError)
		return
	}
	h.current.Store(&view)
	h.touch()
	w.WriteHeader(http.StatusNoContent)
}
