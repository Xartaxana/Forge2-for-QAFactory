// card: C3-2, A27

package rows

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

// Named brief literals of the free stages: the craft pages advised per
// checker (the owner's word W-594LOQ) and the minutes told (W-599LOQ) to
// free_onboard, free_execute, free_final, story_sources, story_plan,
// story_plan_check and story_report; story_test and its two checkers are told
// no limit, since a stated 30 minutes left targets unwalked. Never the launch's
// wall_s.
const (
	MAX_PAGES     = 3
	STAGE_MINUTES = 30
)

var slotRef = regexp.MustCompile(`%\((\w+)\)[sd]`)

// RenderBrief fills each %(name)s / %(name)d once; a filled value is never
// scanned again. An unfilled slot or an unused one is an error, an empty
// value renders empty.
//
// Fragment conventions the caller applies before it fills a slot (the rows
// carry no flag for them): part_exec_pages is used with only its first line
// (text up to the first newline, the bare form) when the plan names no
// executor_pages; part_unmade likewise with only its first line when there are
// no said blocks. The results slot has a trailing "," trimmed before filling
// (the mock's results.rstrip(",")).
func RenderBrief(text string, slots map[string]string) (string, error) {
	used, missing := map[string]bool{}, map[string]bool{}
	out := slotRef.ReplaceAllStringFunc(text, func(m string) string {
		name := m[2:strings.IndexByte(m, ')')]
		value, ok := slots[name]
		if !ok {
			missing[name] = true
			return m
		}
		used[name] = true
		return value
	})
	var extra []string
	for name := range slots {
		if !used[name] {
			extra = append(extra, name)
		}
	}
	if len(missing)+len(extra) != 0 {
		slices.Sort(extra)
		return "", fmt.Errorf("brief: unfilled slots %v, unused slots %v", slices.Sorted(maps.Keys(missing)), extra)
	}
	return out, nil
}
