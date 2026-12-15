// card: C3-3

package local

import (
	"os"
	"path/filepath"
	"testing"
)

// Expected from g2-F7: absent is (false, nil); a link, a directory, a
// repeated key and a wrong-case key are errors, never a silent default.
func TestPackageData(t *testing.T) {
	dir := t.TempDir()
	put := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	put("ok.json", `{"a":1}`)
	put("dup.json", `{"a":1,"a":2}`)
	put("case.json", `{"A":1}`)
	if err := os.Mkdir(filepath.Join(dir, "dir.json"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("ok.json", filepath.Join(dir, "link.json")); err != nil {
		t.Skip(err)
	}
	r, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := r.Close(); err != nil {
			t.Error(err)
		}
	})
	var v struct {
		A int `json:"a"`
	}
	if found, err := PackageData(r, "ok.json", &v); !found || err != nil || v.A != 1 {
		t.Fatal("valid file:", found, err, v)
	}
	if found, err := PackageData(r, "absent.json", &v); found || err != nil {
		t.Fatal("absent must be (false, nil):", found, err)
	}
	for _, name := range []string{"link.json", "dir.json", "dup.json", "case.json"} {
		if found, err := PackageData(r, name, &v); found || err == nil {
			t.Errorf("%s accepted: %v %v", name, found, err)
		}
	}
}

// Expected from N2: a directory is refused, an absent name is (nil, false, nil).
func TestPackageBytes(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "d"), 0700); err != nil {
		t.Fatal(err)
	}
	linked := os.WriteFile(filepath.Join(dir, "t"), []byte("x"), 0600) == nil &&
		os.Symlink("t", filepath.Join(dir, "l")) == nil
	r, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := r.Close(); err != nil {
			t.Error(err)
		}
	})
	// A directory fails at ReadFile anyway; only a link reaches the regular-file check.
	if _, found, err := PackageBytes(r, "l"); linked && (found || err == nil) {
		t.Error("link accepted:", found, err)
	}
	if _, found, err := PackageBytes(r, "d"); found || err == nil {
		t.Error("directory accepted:", found, err)
	}
	if data, found, err := PackageBytes(r, "absent"); found || err != nil || data != nil {
		t.Error("absent must be (nil, false, nil):", found, err)
	}
}
