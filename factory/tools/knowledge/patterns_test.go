// card: L-450PGG
package knowledge

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"factory/tools/local"
	"factory/tools/testpkg"
)

// Expected from the L-450PGG edges: rows answered by the person are read in key order, none and an absent file are no pattern, and a
// row of another scope or a found source never reaches the redactor.
func TestSecretPatterns(t *testing.T) {
	s := store(t)
	answered(t, 1)
	s.Request = "T1"
	refuseBadPatterns(t, s)
	// review t-10794IMT finding 6: a closing file's write (Set) never keeps a dotted secret pattern as plain text
	if _, _, err := Set(s, "secret_patterns.a", "aa[0-9]+", "answer:T1/1", "project"); err == nil {
		t.Fatal("a dotted secret pattern was stored as a note")
	}
	if got, err := SecretPatterns(s); err != nil || got != nil {
		t.Fatalf("absent file: %v %v", got, err)
	}
	// dotted keys are not writable by `set` (the table: secret_patterns takes no field), so the rows are written as the file holds them
	row := func(seq int, key, value, source, scope string) string {
		return fmt.Sprintf(`{"kind":"set","seq":%d,"key":%q,"value":%q,"source":%q,"by":"session","scope":%q}`, seq, key, value, source, scope)
	}
	write := func(rows ...string) {
		t.Helper()
		testpkg.Must(t, os.WriteFile(filepath.Join(s.Work, file), []byte(`{"version":1,"events":[`+strings.Join(rows, ",")+`]}`), 0o600))
	}
	write(row(1, "secret_patterns", "none", "answer:T1/1", ""))
	if got, err := SecretPatterns(s); err != nil || got != nil {
		t.Fatalf("none: %v %v", got, err)
	}
	// the shipped table gives secret_patterns no fields yet, so a dotted row makes the file unreadable (SecretPatterns errs, the caller
	// keeps the shipped table); the rows below run on a package copy whose row names them, the form of the keys change on w/dash-int
	write(row(1, "secret_patterns.a", "aa[0-9]+", "answer:T1/1", ""))
	if got, err := SecretPatterns(s); err == nil {
		t.Fatalf("dotted row on the shipped table read: %v", got)
	}
	write(row(1, "secret_patterns", "pp[0-9]+", "answer:T1/1", "")) // ruling 1: the plain row still gives its pattern
	if got, err := SecretPatterns(s); err != nil || !slices.Equal(got, []string{"pp[0-9]+"}) {
		t.Fatalf("plain row: %v %v", got, err)
	}
	s.Package = testpkg.Package(t)
	table := filepath.Join(s.Package, "data", "knowledge-keys.yaml")
	b, err := os.ReadFile(table)
	testpkg.Must(t, err)
	edited := strings.Replace(string(b), `"key":"secret_patterns",`, `"key":"secret_patterns","observed_fields":["*"],`, 1)
	if edited == string(b) {
		t.Fatal("the secret_patterns table row was not found")
	}
	testpkg.Must(t, os.WriteFile(table, []byte(edited), 0o600))
	write(row(1, "secret_patterns.b", "bb[0-9]+", "answer:T1/1", ""), row(2, "secret_patterns.a", "aa[0-9]+", "answer:T1/1", ""),
		row(3, "secret_patterns.c", "cc[0-9]+", "answer:T1/1", "stand:web"), row(4, "secret_patterns.n", "none", "answer:T1/1", ""))
	if got, err := SecretPatterns(s); err != nil || !slices.Equal(got, []string{"aa[0-9]+", "bb[0-9]+"}) {
		t.Fatalf("answered rows: %v %v", got, err)
	}
	// a found-source row is never used, whatever else the file holds
	write(row(1, "secret_patterns.f", "ff[0-9]+", "found:x", ""))
	if got, err := SecretPatterns(s); err == nil && got != nil {
		t.Fatalf("found source used: %v", got)
	}
}

// Expected from the Lead's ruling on L-450PGG: the write refuses a pattern the redactor would refuse and says which rule failed
// (F3); none and a valid pattern are stored. It runs in TestSecretPatterns' world, before that test writes its own rows.
func refuseBadPatterns(t *testing.T, s local.Store) {
	t.Helper()
	set := func(value string) error {
		_, err := runOut(t, s, "set", "secret_patterns", "--value", value, "--source", "answer:T1/1")
		return err
	}
	for bad, why := range map[string]string{"zzq-[": "does not compile", "a*": "matches the empty text"} {
		if err := set(bad); err == nil || !strings.Contains(err.Error(), "not a usable secret pattern") || !strings.Contains(err.Error(), why) {
			t.Errorf("%q stored or wrong reason: %v", bad, err)
		}
	}
	for _, ok := range []string{"zzq-[0-9]+", "none"} {
		if err := set(ok); err != nil {
			t.Errorf("%q refused: %v", ok, err)
		}
	}
	testpkg.Must(t, os.Remove(filepath.Join(s.Work, file)))
}
