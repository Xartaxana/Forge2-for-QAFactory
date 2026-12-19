// card: C4-6

package dashboard

import (
	"errors"
	"factory/tools/local"
	"io"
	"strings"
)

// verbs is the dashboard verb table; N4 adds `page`, N5 `serve`, N6 `page --end` (each its own row). A verb is its words.
var verbs = []struct {
	words []string
	run   func(local.Store, []string, io.Writer) error
}{
	{[]string{"rate", "add"}, RateAdd},
}

// Run runs the verb whose words open args; no verb is a usage error naming the table.
func Run(s local.Store, args []string, out io.Writer) error {
	for _, v := range verbs {
		if len(args) >= len(v.words) && strings.Join(args[:len(v.words)], " ") == strings.Join(v.words, " ") {
			return v.run(s, args[len(v.words):], out)
		}
	}
	names := make([]string, len(verbs))
	for i, v := range verbs {
		names[i] = strings.Join(v.words, " ")
	}
	return errors.New("usage: factory dashboard <" + strings.Join(names, " | ") + ">")
}
