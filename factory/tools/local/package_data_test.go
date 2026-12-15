// card: C3-3

package local

import (
	"os"
	"path/filepath"
	"strings"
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
	// A name escaping the root fails Lstat on every platform; "ok.json/x" reads as absent on Windows.
	if _, err := PackageData(r, "../x.json", &v); err == nil || strings.Count(err.Error(), "../x.json") != 1 {
		t.Error("an Lstat failure names the file once (rereview5 F2b):", err)
	}
}
