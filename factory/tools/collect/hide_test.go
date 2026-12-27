// card: L-379JGZ

package collect

import (
	"strings"
	"testing"

	"factory/tools/local"
)

// Expected from spec collect-skill 3.3 and its edges E13, E14; every expected string is written by hand.
func TestHideNames(t *testing.T) {
	s := local.Store{Project: "/srv/Work Trees/project", Redact: func(v string) string {
		if strings.Contains(v, "unsettled") || strings.Contains(v, "<user>!") {
			return v + "x"
		}
		return v
	}}
	p := identity([]string{`C:\Users\Anna Smith`, "/var/people/zed", "/", `C:\`},
		[]string{`CORP\user`, "al", "bob", "carl", "maria", "2026", "李雷", "Άννα", "o.lane"}, "Petrov, Ivan")
	h := newHider(s, p, []string{"carl"})
	long := strings.Repeat("e ", 32) + "e" // 65 characters
	rows := map[string]struct{ in, want string }{
		"project slash":       {"/srv/Work Trees/project/a.go", "<project>/a.go"},
		"project backslash":   {`\SRV\work trees\Project\a`, `<project>\a`},
		"project doubled":     {`\\srv\\Work Trees\\project`, "<project>"},
		"project percent":     {"%2Fsrv%2fWork%20Trees%2Fproject", "<project>"},
		"home with a space":   {`C:\Users\Anna Smith\x`, `<home>\x`},
		"home as /c":          {"/c/users/anna%20smith/x", "<home>/x"},
		"home percent letter": {"/var/people/%7aed", "<home>"},
		"another home":        {"see /home/eve/notes", "see <home>/notes"},
		"another, at the end": {"at /Users/eve now", "at <home> now"},
		"owner of 64":         {"/home/" + long[:64] + "/f", "<home>/f"},
		"owner of 65":         {"/home/" + long + "/f", "<home>" + long[1:] + "/f"},
		"name of 2":           {`al /al \al ~al /al/al /alx`, `al /<user> \<user> ~<user> /<user>/<user> /alx`},
		"3 and 4 neighbours":  {"bob bob,bobby carl carl xcarl %20bob", "<user> <user>,bobby <user> <user> xcarl %20<user>"},
		"name of 5":           {"maria mariam MARIA", "<user> <user>m <user>"},
		"Han of 2":            {"问李雷们", "问<user>们"},
		"inflected":           {"Άννας", "<user>ς"},
		"another, quoted":     {`"C:\Users\Eve Brown" C:\Users\O'Neil`, `"<home>" <home>`},
		"longer than a home":  {`/var/people/zed-marie/x C:\Users\Anna Smith Lee\x`, `<home>/x <home>\x`},
		"home, then a word":   {`at C:\Users\Anna Smith now`, `at <home> now`},
		"four homes":          {"/home/e1 /home/e2 /home/e3 /home/e4", "<home><home><home>"},
		"name as a folder":    {"-home-o-lane-x", "-home-<user>-x"},
		"second word of Name": {"ask Petrov", "ask <user>"},
		"labels stepped over": {"user <user> project <project> [masked] <secret> <home>", "<user> <user> <project> <project> [masked] <secret> <home>"},
		"split and CRLF":      {"b" + string(rune(0x200B)) + "ob\r\nbob", "<user>\n<user>"},
		"keep word":           {"carl", "carl"},
		"stamp":               {"2026-12-26T10:15:00Z", "2026-12-26T10:15:00Z"},
		"clean refuses":       {"an unsettled text", "<secret>"},
		"last check refuses":  {"bob!", "<secret>"},
		"empty":               {"", ""},
	}
	for name, r := range rows {
		if got := h.text(r.in); got != r.want {
			t.Errorf("%s: %q, want %q", name, got, r.want)
		}
	}
	root := newHider(local.Store{Project: "/"}, person{}, nil)
	if got := root.text("a/b"); got != "a/b" || !root.noName || root.shortName || h.noName || !h.shortName {
		t.Errorf("root project %q, facts %v %v %v %v", got, root.noName, root.shortName, h.noName, h.shortName)
	}
	// The writer of a kind joins white space of any sort and length into one space before the pack reads it.
	spaced := newHider(local.Store{Project: "/srv/Wumble" + string(rune(0x3000)) + " Shop"}, person{}, nil)
	if got := spaced.text("in /srv/Wumble Shop/a, Wumble Shop, Wumble\nShop"); got != "in <project>/a, <project>, <project>" {
		t.Errorf("a folder with other spaces: %q", got)
	}
	// A place's second form is what Plain, the first cleaning and the trim leave of it (3.3); the text holds that form.
	for _, folder := range []string{"Wum" + string(rune(0x200B)) + "ble Shop", "Wumble Shop ", "Wumble anna" + "@" + "acme.io", "Wumble sensitive-" + "value"} {
		redact := func(v string) string { return strings.ReplaceAll(v, "sensitive-value", "<secret>") }
		if got := newHider(local.Store{Project: "/srv/" + folder, Redact: redact}, person{}, nil).text(strings.TrimSpace("/srv/" + folder)); got != "<project>" {
			t.Errorf("a folder %q: %q", folder, got)
		}
	}
	// A second form of a name is what our own cleaning leaves of it; one that is empty builds no rule (3.3).
	split := newHider(s, person{names: []string{"qz" + string(rune(0x200B)) + "elda", string(rune(0xAD))}}, nil)
	if got := split.text("ask qzelda: a / b ~ c"); got != "ask <user>: a / b ~ c" {
		t.Errorf("a split and an empty name: %q", got)
	}
	// A second form that holds a label builds no name rule: it could only hide look-alike plain words.
	addr := "dora" + "@" + "acme.io"
	mail := newHider(s, person{names: []string{addr}}, nil)
	if got := mail.text("ask " + addr + " if masked now"); got != "ask [masked] if masked now" {
		t.Errorf("a user name that is a mail address: %q", got)
	}
	if me := whoami(); len(me.names) == 0 || len(me.homes) == 0 {
		t.Errorf("this machine gives %d names and %d homes", len(me.names), len(me.homes))
	}
}
