// card: C4-1, A27

package main

import (
	"errors"
	"io"
	"os"

	"factory/tools/local"
	runstage "factory/tools/run_stage"
)

func storyGuide(s local.Store, args []string, out io.Writer) error {
	if len(args) < 3 || args[1] != "--story" {
		return guideUsage()
	}
	switch args[0] {
	case "start":
		if len(args) == 5 && args[3] == "--goal" {
			return runstage.StartSaved(s, args[2], args[4], out)
		}
	case "resume":
		if len(args) == 3 {
			return runstage.ResumeSaved(s, args[2], out)
		}
	case "advance":
		if len(args) == 3 {
			return runstage.AdvanceSaved(s, args[2], os.Stdin, out)
		}
	}
	return guideUsage()
}

func guideUsage() error {
	return errors.New("usage: factory story guide start --story <id> --goal <words> | resume --story <id> | advance --story <id> < stage.json")
}
