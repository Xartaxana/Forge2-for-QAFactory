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

// Neither shipped profile currently provides a verified integration.
func story(root string, args []string, out io.Writer) int {
	return storyWithHost(nil, root, args, out)
}

func storyWithHost(host runstage.StageHost, root string, args []string, out io.Writer) int {
	if len(args) > 0 {
		standard := func() int {
			if host == nil {
				return report(out, runstage.Standard(local.Store{}, nil, args, out), nil)
			}
			return project(func(s local.Store, args []string, out io.Writer) error {
				return runstage.Standard(s, host, args, out)
			}, true)(root, args, out)
		}
		switch args[0] {
		case "guide":
			return project(storyGuide, true)(root, args[1:], out)
		case "local":
			return operatorProject(storyLocal)(root, args[1:], out)
		case "start", "resume":
			return standard()
		case "next":
			if len(args) > 1 {
				return standard()
			}
		}
	}
	return report(out, runstage.Run(root, args, os.Stdin, out), nil)
}
