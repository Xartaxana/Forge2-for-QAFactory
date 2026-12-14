// card: C4-8, A8

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	caseids "factory/tools/case_ids"
	"factory/tools/grounding"
	"factory/tools/local"
)

const caseIDUsage = "case_ids preview --story <id> < preview.json"
const groundingUsage = "grounding preview --story <id> < change.json"

func checkCaseIDs(root string, args []string, out io.Writer) int {
	return runPreview(root, args, out, caseIDUsage, caseids.Preview)
}

func checkGrounding(root string, args []string, out io.Writer) int {
	return runPreview(root, args, out, groundingUsage, grounding.Preview)
}

func runPreview[T interface{ ExitCode() int }](root string, args []string, out io.Writer, syntax string, preview func(local.Store, string, io.Reader) (T, error)) int {
	if len(args) != 3 || args[0] != "preview" || args[1] != "--story" || args[2] == "" {
		report(out, fmt.Errorf("usage: factory %s", syntax), nil)
		return 2
	}
	code := 2
	check := operatorProject(func(s local.Store, args []string, out io.Writer) error {
		result, err := preview(s, args[2], os.Stdin)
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
