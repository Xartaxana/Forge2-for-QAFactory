// card: C4-8

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	caseids "factory/tools/case_ids"
	"factory/tools/local"
)

const caseIDUsage = "case_ids preview --story <id> < preview.json"

func checkCaseIDs(root string, args []string, out io.Writer) int {
	if len(args) != 3 || args[0] != "preview" || args[1] != "--story" || args[2] == "" {
		report(out, fmt.Errorf("usage: factory %s", caseIDUsage), nil)
		return 2
	}
	code := 2
	check := operatorProject(func(s local.Store, args []string, out io.Writer) error {
		result, err := caseids.Preview(s, args[2], os.Stdin)
		if err != nil {
			return err
		}
		if err := json.NewEncoder(out).Encode(result); err != nil {
			return err
		}
		code = result.ExitCode()
		return nil
	})
	if check(root, args, out) != 0 {
		return 2
	}
	return code
}
