// card: C4-11

package secretrows

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"factory/tools/local"
	"factory/tools/testpkg"
)

func percent(text string) string {
	var out strings.Builder
	for i := range len(text) {
		fmt.Fprintf(&out, "%%%02X", text[i])
	}
	return out.String()
}

func TestRedact(t *testing.T) {
	pkg, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	token := "gh" + "p_" + strings.Repeat("q", 36)
	value := strings.Repeat("z", 20)
	block := "-----BE" + "GIN ENCRYPTED PRIVATE KEY-----\n" + value + "\n-----END ENCRYPTED PRIVATE KEY-----"
	wire := "ey" + "J" + strings.Repeat("a", 12) + ".ey" + "J" + strings.Repeat("b", 12) + "." + value
	project := "fixture-" + strings.Repeat("c", 12)
	longWord := strings.Repeat("%FF", (1<<20)/3+1)
	// expected from: spec factory-defects-b, B9 edges 1, 3 and 4: at most 40 characters apart, a value of 40 or more.
	aws, key, far := "aws_secret_access_ke"+"y", strings.Repeat("a1", 20), strings.Repeat(".", 40)
	redact, err := LoadWithPatterns(pkg, []string{`fixture-c{12}`, `\b`})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, input, want string }{
		{"token", "before " + token + " after", "before <secret> after"},
		{"authorization", "Author" + "ization: Basic " + value, marker},
		{"cookie", "Cookie" + ": a=" + value, marker},
		{"bearer", "saw Bear" + "er " + value + " today", "saw <secret> today"},
		{"URL", "https://someone:" + value + "@test.invalid/w", "<secret>test.invalid/w"},
		{"nested URL", "before " + percent("https://someone:"+value+"%20end@test.invalid/w") + " after", "before <secret> after"},
		{"assignment", "api_" + "key='" + value + "'", marker},
		{"JSON", `{"pass` + `word":"short value","note":"ok"}`, `{"pass` + `word":"<secret>","note":"ok"}`},
		{"JSON header", `{"headers":{"Author` + `ization":"Basic ` + value + `","other":"ok"}}`, `{"headers":{"Author` + `ization":"<secret>","other":"ok"}}`},
		{"JSON escaped", `{"pass` + `word":"short\"` + value + `","note":"ok"}`, marker},
		{"JWT overlap", wire, marker},
		{"block", "before\n" + block + "\nafter", "before\n<secret>\nafter"},
		{"unclosed", strings.Split(block, "\n-----END")[0], marker},
		{"encoded block", "before " + percent(block) + " after", "before <secret> after"},
		{"encoded token", "before " + percent(percent(token)) + "% after", "before <secret> after"},
		{"encoded middle line", "first\nbefore " + percent(token) + " after", "first\nbefore <secret> after"},
		{"encoded header", percent("Author"+"ization: Basic "+value) + "\nafter", "<secret>\nafter"},
		{"unicode escape", `before \u0067` + token[1:] + `\U after`, "before <secret> after"},
		{"mixed encoding", `before %5Cu0067` + token[1:] + ` after`, "before <secret> after"},
		{"encoded JSON key", `before {"pass\u0077ord":"` + value + `"} after`, "before <secret> after"},
		{"unicode words", "left\u2003" + percent(token) + "\u2003right", "left\u2003<secret>\u2003right"},
		{"percent limit", percent(percent(percent(percent(token)))), percent(percent(percent(percent(token))))},
		{"not a credential", "before ssh://someone@test.invalid/w .env.sample 50% \xe3 %FF", "before ssh://someone@test.invalid/w .env.sample 50% \xe3 %FF"},
		{"invalid and valid escapes", `\ %FF \u` + percent(token), `\ %FF <secret>`},
		{"long encoded word", longWord, longWord},
		{"unicode supplementary", `before \uD83D\uDE00` + percent(token) + ` after`, "before <secret> after"},
		{"byte preservation", "\xff " + token + " \xfe", "\xff <secret> \xfe"},
		{"project", "safe " + project, "safe <secret>"},
		{"marker", `<secret>`, marker},
		{"AWS value after a blank", aws + " " + key, "<secret> <secret>"},
		{"AWS value after is", aws + " is " + key, "<secret> is <secret>"},
		{"AWS value 40 away, a second after it", aws + far + key + ", new " + key, "<secret>" + far + "<secret>"},
		{"AWS value 41 away", aws + far + "." + key, "<secret>" + far + "." + key},
		{"AWS value of 39", aws + " " + key[1:], "<secret> " + key[1:]},
		// F7 witnesses: a variable reference and prose are not secrets.
		{"ref braces", "pass" + "word: ${DB_PASSWORD}", "pass" + "word: ${DB_PASSWORD}"},
		{"ref dollar", "pass" + "word=$DB_PASSWORD", "pass" + "word=$DB_PASSWORD"},
		{"ref percent", "pass" + "word: %DB_PASSWORD%", "pass" + "word: %DB_PASSWORD%"},
		{"ref percent, 3 characters", "pass" + "word: %ABC%", "pass" + "word: %ABC%"},
		{"ref environ", `api_` + `key = os.environ["API_KEY"]`, `api_` + `key = os.environ["API_KEY"]`},
		{"ref getenv", `api_` + `key = os.getenv("API_KEY")`, `api_` + `key = os.getenv("API_KEY")`},
		{"ref JSON", `{"pass` + `word":"${DB_PASSWORD}"}`, `{"pass` + `word":"${DB_PASSWORD}"}`},
		{"ref header", "Author" + "ization: Bearer ${TOKEN}", "Author" + "ization: Bearer ${TOKEN}"},
		// expected from: the old forge scanner passed doc placeholders (t-10490LOQ F5); a real-looking token after one is still masked.
		{"ref placeholder angle", "Author" + "ization: Bearer <token>", "Author" + "ization: Bearer <token>"},
		{"ref placeholder brace", "Author" + "ization: Bearer {token}", "Author" + "ization: Bearer {token}"},
		{"ref placeholder cookie", "Cookie" + ": session=<value>", "Cookie" + ": session=<value>"},
		{"placeholder then value", "Author" + "ization: Bearer <token>" + value, marker},
		// expected from: the F8 verdict, a placeholder is a word without a digit; a token in brackets is masked.
		{"token in angles", "Author" + "ization: Bearer <" + strings.Repeat("a1b2", 6) + ">", marker},
		{"token in braces", "Author" + "ization: Bearer {" + strings.Repeat("a1b2", 6) + "}", marker},
		{"ref plus value", "pass" + "word: ${A}" + value, marker},
		{"ref then more", "api_" + "key = $HOME" + value + " x", marker + " x"},
		{"prose authorization", "Author" + "ization: only admins may delete users", "Author" + "ization: only admins may delete users"},
		{"prose cookie", "Cookie" + ": consent banner shows twice", "Cookie" + ": consent banner shows twice"},
		{"header one token", "Author" + "ization: " + value, marker},
		{"header k=v pairs", "Cookie" + ": a=1; b=" + value, marker},
		// expected from: decode.go percentRef comment (t-10295PGG F4).
		{"gap: non-ASCII escape then name", "before %A9s" + percent(token) + " after", "before %A9s" + percent(token) + " after"},
		{"two-character name is an escape", "before %A9" + percent(token) + " after", "before <secret> after"},
		{"first digit 7 is an escape", "before %7Fs" + percent(token) + " after", "before <secret> after"},
		{"underscore start is a reference", "before %_ab" + percent(token) + " after", "before %_ab" + percent(token) + " after"},
		{"header scheme k=v", "Author" + `ization: Digest username="u", response="` + value + `"`, marker},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := redact(tc.input); got != tc.want {
				t.Errorf("unexpected redaction (got length %d, want %d)", len(got), len(tc.want))
			}
		})
	}
}

// W3 of rereview6: a link or a folder at the table path is not an invalid table.
func TestLoadNotRegular(t *testing.T) {
	pkg := t.TempDir()
	if err := os.Mkdir(filepath.Join(pkg, "data"), 0o700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(pkg, "data", "secret-patterns.yaml")
	if !testpkg.Symlink(t, "elsewhere", file) {
		t.Skip("no link")
	}
	if _, err := Load(pkg); err == nil || !strings.Contains(err.Error(), "ordinary file") || !strings.Contains(err.Error(), "restore the installed package") {
		t.Fatalf("link: %v", err)
	}
}

func TestLoad(t *testing.T) {
	pkg := t.TempDir()
	data := filepath.Join(pkg, "data")
	if err := os.Mkdir(data, 0o700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(data, "secret-patterns.yaml")
	private := "private-" + strings.Repeat("z", 24)
	valid := `{"schema":"secret-patterns/2","rows":[{"id":"key","kind":"token_regex","pattern":"matchthis","what":"w"}]}`
	for _, tc := range []struct{ name, content, errword string }{
		{"missing", "", "cannot read"},
		{"valid", valid, ""},
		{"malformed", private, "invalid table"},
		{"unsupported schema", strings.Replace(valid, "/2", "/1", 1), "invalid table"},
		{"invalid ref", strings.Replace(valid, `"id":"key"`, `"id":"key","ref":"["`, 1), "row 1"},
		// expected from: forge/hooks/secret_scan.py check_row, which refuses each of these three (t-10490LOQ F2): one answer.
		{"ref on a path glob", strings.Replace(strings.Replace(valid, "token_regex", "path_glob", 1), `"id":"key"`, `"id":"key","ref":"x"`, 1), "row 1"},
		{"empty ref", strings.Replace(valid, `"id":"key"`, `"id":"key","ref":""`, 1), "row 1"},
		{"ref beside a secret group", strings.Replace(strings.Replace(valid, "matchthis", "(?P<secret>matchthis)", 1), `"id":"key"`, `"id":"key","ref":"x"`, 1), "row 1"},
		// expected from: secret_scan.py check_row and load_table refuse these too (t-10490LOQ F2, F9, F12): one answer.
		{"null ref", strings.Replace(valid, `"id":"key"`, `"id":"key","ref":null`, 1), "row 1"},
		{"ref on a block regex", strings.Replace(strings.Replace(valid, "token_regex", "block_regex", 1), `"id":"key"`, `"id":"key","ref":"x"`, 1), "row 1"},
		{"null what", strings.Replace(valid, `"w"`, `null`, 1), "row 1"},
		{"top-level extra key", valid[:len(valid)-1] + `,"extra":1}`, "invalid table"},
		{"empty", `{"schema":"secret-patterns/2","rows":[]}`, "invalid table"},
		{"unknown kind", strings.Replace(valid, "token_regex", private, 1), "row 1"},
		{"empty match", strings.Replace(valid, "matchthis", "z*", 1), "row 1"},
		{"invalid regex", strings.Replace(valid, "matchthis", "["+private, 1), "row 1"},
		{"invalid glob", strings.Replace(strings.Replace(valid, "token_regex", "path_glob", 1), "matchthis", "[", 1), "row 1"},
		{"missing id", strings.Replace(valid, `"key"`, `""`, 1), "row 1"},
		{"duplicate key", strings.Replace(valid, `"id":"key"`, `"id":"key","id":"other"`, 1), "invalid table"},
		{"unknown field", strings.Replace(valid, `"id":"key"`, `"id":"key","extra":1`, 1), "invalid table"},
		{"decode bounds", valid[:len(valid)-1] + `,"decode":{"percent_rounds":4}}`, "decode limits"},
		// C4-11 Delivers reads block_regex: accepted without a ref (F14).
		{"block regex", strings.Replace(valid, "token_regex", "block_regex", 1), ""},
		{"decode disabled", valid[:len(valid)-1] + `,"decode":{"percent_rounds":0,"unescape_rounds":0}}`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.content != "" {
				if err := os.WriteFile(file, []byte(tc.content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			redact, err := Load(pkg)
			if tc.errword != "" {
				if err == nil || !strings.Contains(err.Error(), tc.errword) || strings.Contains(err.Error(), private) {
					t.Fatal("expected a safe load error")
				}
				return
			}
			if err != nil || redact("before matchthis") != "before <secret>" {
				t.Fatal("installed table rule did not apply")
			}
			if tc.name == "decode disabled" && redact(percent("matchthis")) != percent("matchthis") {
				t.Fatal("decoding ignored installed limits")
			}
		})
	}
	// A package whose file cannot be read keeps the read message, not the table one.
	// F4: the cause, not the path. The words come from the OS (N1: Windows words differ from Linux ones).
	missing := filepath.Join(t.TempDir(), "gone")
	_, osErr := os.Open(missing)
	var osPath *fs.PathError
	if !errors.As(osErr, &osPath) {
		t.Fatal("the OS gave no PathError for a missing folder")
	}
	if _, err := Load(missing); err == nil || !strings.Contains(err.Error(), "cannot read the file ("+osPath.Err.Error()+")") || strings.Contains(err.Error(), "gone") {
		t.Fatalf("missing package: %v", err)
	}
	// N2: `data` as a regular file reaches readTable's PathError branch (not-a-directory, not ErrNotExist); Windows reports not-exist.
	if runtime.GOOS != "windows" {
		blocked := t.TempDir()
		if err := os.WriteFile(filepath.Join(blocked, "data"), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(blocked); err == nil || !strings.Contains(err.Error(), "cannot read the file (not a directory)") || strings.Contains(err.Error(), "data/") {
			t.Fatalf("data as a file: %v", err)
		}
	}
	if _, err := Load("relative"); err == nil {
		t.Fatal("relative package path accepted")
	}
	if _, err := LoadWithPatterns(pkg, []string{"[" + private}); err == nil || strings.Contains(err.Error(), private) {
		t.Fatal("expected a safe pattern error")
	}
}

// The code rules' varRef and the table's auth-header ref are two copies of one form list (AR-15); they must not drift.
func TestRefFormsInTable(t *testing.T) {
	value, err := readTable("../..")
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range value.Rows {
		if ref, err := row.ref(); row.ID == "auth-header" && err == nil && strings.Contains(ref, varRef) {
			return
		}
	}
	t.Fatal("the table's auth-header ref does not hold varRef")
}

func TestJSONOutput(t *testing.T) {
	pkg, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	redact, err := Load(pkg)
	if err != nil {
		t.Fatal(err)
	}
	text := `{"aws_secret_access_ke` + `y":"` + strings.Repeat("r", 16) + `"}`
	got := redact(text)
	if !json.Valid([]byte(got)) || !strings.Contains(got, `"<secret>":"<secret>"`) {
		t.Fatal("expected masked key and value in valid JSON")
	}
}

// Expected from L-450PGG: Pattern is the one acceptance LoadWithPatterns applies, with the cause named; the two refusals differ.
func TestPattern(t *testing.T) {
	for pattern, want := range map[string]string{"zzq-[0-9]+": "", "zzq-[": "does not compile", "a*": "matches the empty text", "": "matches the empty text"} {
		err := Pattern(pattern)
		if (want == "") != (err == nil) || err != nil && !strings.Contains(err.Error(), want) {
			t.Errorf("Pattern(%q) = %v, want %q", pattern, err, want)
		}
	}
}

// expected from: brief 20261225-mask-doors, section A3, with the shipped table; an empty want is "as the table alone reads it".
func TestRedactTextPairs(t *testing.T) {
	pkg, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	redact, err := Load(pkg)
	if err != nil {
		t.Fatal(err)
	}
	const T, H, D, M = "dXNlcjpwYXNz" + "dXNlcjpwYXNz", "hunter2" + "hunter2", "dXNlcjpwYXNz" + "MTIzNDU2Nzg5", "<secret>"
	Q, pw := `"`+T+`"`, "pass"+"word:\n"
	for _, c := range [][2]string{
		{pw + H + "\nok", pw + M + "\nok"},
		{"pass" + "word:\r\n" + H + "\r\nok", "pass" + "word:\r\n" + M + "\r\nok"},
		{"Bearer\u2028" + T, "Bearer\u2028" + M},
		{pw + H + "\nx\nsecret:\n" + H, pw + M + "\nx\nsecret:\n" + M},
		{H + "\npass" + "word:", ""},
		{pw + "\n" + H, pw + "\n" + M},
		{pw + "    " + H, pw + "    " + M},
		{"credentials:\n  - " + H, "credentials:\n  - " + M},
		{"Bearer\n" + T, "Bearer\n" + M},
		{"Authorization: Bearer\n" + T + "\nnext", M + "\n" + M + "\nnext"},
		{"Authorization:\nBasic " + T, "Authorization:\n" + M},
		{"Authorization:\n" + D, "Authorization:\n" + M},
		{"TEST_SECRET=\n" + Q + ",", "TEST_SECRET=\n" + M},
		{"secret:\n" + D[:22] + "==", "secret:\n" + M},
		{pw + "MY_SECRET_API_KEY=\n" + Q, ""}, // F1: the table alone hides T here
		{"the header is Bearer", ""},
		{pw + M, ""},
		{pw + "  description: the login password\n  minLength: 8", ""},
		{pw + "https://test.invalid/v2/login", ""},
		{"", ""},
		{"DB_PASSWORD=\nSTRIPE_CLIENT_SECRET=\nAUTH0_SECRET=\nAUTH0_CLIENT_ID=", ""},
		{"Set-Cookie: a=b; Path=/\n\n42\nAuthorization: none\nstep2", ""},
		{"Authorization:\nRFC 7235", ""},
		{"Authorization:\n- OAuth2\n- Basic", ""},
		{pw + "  oauth2AccessToken,\nconst accessToken =\n  defaultAccessTokenValue", ""},
		{pw + "  process.env.E2E_PASSWORD\n2026-12-25\nsecret:\n  ./config/db1.json", ""},
		{"DB1PASSWORD=\nDB2PASSWORD=\nDB3PASSWORD=\nDB_PASSWORD=\nAUTH0DOMAIN=", ""},
		{"Authorization:\nSee docs/security/authentication.md", ""},
		{"Authorization:\nOAuth2 client-credentials-flow", ""},
		{"Authorization:\nRequires admin-level2", ""},
		{"type: Bearer\ndocs/security/authentication.md\n- Bearer\n- client-credentials-flow", ""},
		{"\"outside\": [\n\"/TEST_SECRET=\",\n\"/account/forgot-password\",", ""},
		{"Authorization:none\nrole-based-access-control-v2\nx-api-key:demo\n\ntests/Fixtures/orders.json", ""},
		{"files:\n  exports/2026/AKIA" + strings.Repeat("Q7", 8) + "\n\"keys\": [\n\"AKIA" + strings.Repeat("Q7", 8) + "\",", ""},
		{"Authorization:Bearer\n" + T, M + "\n" + M},
		{"aws_secret_access_ke" + "y\n/" + strings.Repeat("a1", 20), M + "\n" + M}, // B9 edge 2, a value that looks like a path
		// the named limits of A3, all in one text
		{"Authorization:\n" + T + "\nx\npass" + "word:\n" + T + "\nx\nBearer\nabc123\nx\n" + pw + "> " + H + "\nx\nAuthorization: Basic\n" + T +
			"\nx\nCookie:\nname=" + T + "\nx\n" + pw + "a1@" + H + "\nx\n" + pw + H + ",\nx\npass" + "word: |\n" + H + "\nx\n" + pw + "`" + H + "`" +
			"\nx\n" + pw + "ab12\nx\n" + pw + `"correcthorse"` + "\nx\nsecret:\n" + D[:10] + "-" + D[10:22] + "=\nx\ncredentials:\n- x\n- " + H + "\n# " + pw + "# " + H +
			"\nx\n" + pw + "+ " + H + "\nx\n" + pw + "* " + H + "\nx\n" + pw + "1. " + H + "\nx\n" + pw + "| " + H + "\nx\nBearer\n" + strings.Repeat("abcd", 6) +
			"\nx\n" + pw + "```\n" + H + "\nx\npass" + "word\n:\n" + H, ""},
	} {
		in, want := c[0], cmp.Or(c[1], redact(c[0]))
		if got := (local.Store{Redact: redact}).RedactText(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
	// a project pattern that hides the value alone but not on its line in the text: the word still hides it
	if redact, err = LoadWithPatterns(pkg, []string{`^acct[0-9]{6,}$`}); err != nil {
		t.Fatal(err)
	}
	if got := (local.Store{Redact: redact}).RedactText(pw + "acct1234567"); got != pw+M {
		t.Errorf("an anchored pattern: %q", got)
	}
	if got := (local.Store{}).RedactText(pw + H); got != pw+H {
		t.Errorf("no redactor: %q", got)
	}
}
