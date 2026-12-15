// card: C3-3

package main

import (
	"encoding/json"
	"flag"
	"io"

	exitcheck "factory/tools/exit_check"
	"factory/tools/local"
	"factory/tools/record"
)

const exitSyntax = "exit_check --story <id> --stage <stage> --when exit"

// checkExitArgs is the arguments' own parser, run before any project opens.
func checkExitArgs(args []string) error {
	if _, _, ok := exitArguments(args); !ok {
		return local.Usage("expected --story, --stage and --when exit", exitSyntax)
	}
	return nil
}

func checkExit(root string, args []string, out io.Writer) int {
	story, stage, _ := exitArguments(args)
	result := exitcheck.Unreadable("", "")
	if !local.InLaunch() {
		s, err := approvedStore(root)
		if err == nil {
			err = prepare(&s, false, stderr)
		}
		if err == nil {
			result = readExit(s, story, stage)
		}
	}
	if err := json.NewEncoder(out).Encode(result); err != nil {
		report(err, nil)
		return 2
	}
	return result.ExitCode()
}

func exitArguments(args []string) (story, stage string, ok bool) {
	flags := flag.NewFlagSet("exit_check", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&story, "story", "", "")
	flags.StringVar(&stage, "stage", "", "")
	when := flags.String("when", "", "")
	err := flags.Parse(args)
	ok = err == nil && flags.NArg() == 0 && story != "" && stage != "" && *when == "exit"
	return story, stage, ok
}

func readExit(s local.Store, story, stage string) exitcheck.Result {
	if err := s.Check(story); err != nil {
		return exitcheck.Unreadable("", "")
	}
	if err := s.Check(stage); err != nil {
		return exitcheck.Unreadable("", "")
	}
	d, err := record.Load(s, story)
	if err != nil {
		return exitcheck.Unreadable(story, stage)
	}
	// The operator's invocation is not a trusted launch handoff.
	// An absent list of issued knowledge must not be interpreted as [].
	return exitcheck.Check(s.Package, stage, d, nil)
}
