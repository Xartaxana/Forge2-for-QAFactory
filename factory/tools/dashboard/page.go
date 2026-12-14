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

// Run never sends a price, usage, session identifier or file content to stdout.
func Run(s local.Store, args []string, out io.Writer) error {
	if _, set := os.LookupEnv("FACTORY_STORY"); set || s.Redact == nil {
		return errors.New("run the installed dashboard from a clean operator terminal")
	}
	var name string
	switch {
	case len(args) == 1 && args[0] == "page":
	case len(args) == 3 && args[0] == "page" && args[1] == "--input" && args[2] != "":
		name = args[2]
	default:
		return errors.New("usage: factory dashboard page [--input runs.json]")
	}
	if err := place(s); err != nil {
		return fmt.Errorf("dashboard not built: %w", err)
	}
	err := s.Locked("dashboard/page", func() error { return renderPage(s, name) })
	if err != nil {
		return fmt.Errorf("dashboard update failed; verify the snapshot timestamp before using it: %w", err)
	}
	_, err = fmt.Fprintln(out, "Local snapshot: dashboard/index.html in the work folder. Keep this folder private.")
	return err
}

func renderPage(s local.Store, name string) error {
	c, err := loadCapture(s, name)
	if err != nil {
		return err
	}
	var html bytes.Buffer
	if err = page.Execute(&html, build(s, c, name)); err != nil {
		return errors.New("cannot render this snapshot; check the installed package")
	}
	if err = place(s); err != nil {
		return err
	}
	if err = s.Write("dashboard/index.html", html.Bytes()); err != nil {
		return errors.New("cannot replace the local page; check the dashboard folder and retry")
	}
	return nil
}

var page = template.Must(template.New("cost").Parse(pageHTML))
