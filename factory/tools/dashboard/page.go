// card: C4-6

package dashboard

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"factory/tools/local"
)

// Create a self-ignoring directory once. Do not repair a removed ignore
// or put a page containing prices in a folder whose protection changed.
func place(s local.Store) error {
	const ignore = "dashboard/.gitignore"
	_, err := os.Lstat(filepath.Join(s.Work, "dashboard"))
	if errors.Is(err, fs.ErrNotExist) {
		return s.Create(ignore, []byte("*\n"))
	}
	b, err := s.ReadBounded(ignore, 128)
	if err != nil || (string(b) != "*" && string(b) != "*\n" && string(b) != "*\r\n") {
		return errors.New("restore a private dashboard folder with only * in its .gitignore")
	}
	return nil
}

// CheckOperator gives dashboard callers a way out before the common
// project guard. It does not substitute for the installed-copy checks.
func CheckOperator() error {
	for _, key := range []string{"FACTORY_KIND", "FACTORY_STAGE", "FACTORY_GROUP", "FACTORY_STORY", "FACTORY_AGENT", "FACTORY_ATTEMPT"} {
		if _, ok := os.LookupEnv(key); ok {
			return errors.New("dashboard is for the operator: run it in your terminal outside a factory launch")
		}
	}
	return nil
}

// Run never sends a price, usage, session identifier or file content to stdout.
func Run(s local.Store, args []string, out io.Writer) error {
	if err := CheckOperator(); err != nil {
		return err
	}
	if s.Redact == nil {
		return errors.New("run the installed dashboard from a clean operator terminal")
	}
	if len(args) > 0 && args[0] == "serve" {
		return serve(s, args[1:], out, time.Hour)
	}
	var name string
	switch {
	case len(args) == 1 && args[0] == "page":
	case len(args) == 3 && args[0] == "page" && args[1] == "--input" && args[2] != "":
		name = args[2]
	default:
		return errors.New("usage: factory " + Usage)
	}
	if _, err := buildPage(s, name, true); err != nil {
		return fmt.Errorf("dashboard update failed; verify the snapshot timestamp before using it: %w", err)
	}
	_, err := fmt.Fprintln(out, "Local snapshot: dashboard/index.html in the work folder. Keep this folder private.")
	return err
}

type pageView struct {
	snapshot
	Serve, Token, Nonce string
}

// Both modes use the same private directory, lock, bounded imports and
// template. Only the explicit page command writes the offline snapshot.
func buildPage(s local.Store, name string, offline bool) (v pageView, err error) {
	if err = place(s); err != nil {
		return v, err
	}
	err = s.Locked("dashboard/page", func() error {
		c, e := loadCapture(s, name)
		if e != nil {
			return e
		}
		v.snapshot = build(s, c, name)
		v.Serve = "factory dashboard serve"
		if name != "" {
			v.Serve += " --input " + name
		}
		if e = place(s); e != nil || !offline {
			return e
		}
		var html bytes.Buffer
		if e = page.Execute(&html, v); e != nil {
			return errors.New("cannot render this snapshot; check the installed package")
		}
		if e = s.Write("dashboard/index.html", html.Bytes()); e != nil {
			return errors.New("cannot replace the local page; check the dashboard folder and retry")
		}
		return nil
	})
	return v, err
}

var page = template.Must(template.New("cost").Parse(pageHTML))
