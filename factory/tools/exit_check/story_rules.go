// card: C3-3

package exitcheck

import (
	"factory/tools/changes"
	"factory/tools/record"
)

// Gap is one thing owed: a row id or a section, and the words.
type Gap struct{ Row, What string }

// Input is what every story predicate reads.
type Input struct {
	Story    record.Story // the snapshot
	Stage    string
	Group    string                            // the group's word; "" on a stage with no groups
	Rows     []record.Item                     // the live rows this group sees; Check fills them
	Changed  []changes.Change                  // nil until a predicate reads the change
	NoChange string                            // why there is no list; with Changed nil and this empty, Check says "not compared"
	Package  string                            // the package root
	Hash     func(path string) (string, error) // nil: Check sets one that answers the error "not compared"
}

// predicates maps a gate row's checks word to its function; pages_check.StoryPredicates names the same words.
var predicates = map[string]func(in Input) (debts []Gap, unknown string, provisional []Provisional){"S2.1": leavesFilled}

// sees says whether a group reads a row: its own rows and those of no group; with no group, every row.
func sees(row record.Item, group string) bool {
	return group == "" || row.Group == "" || row.Group == group
}
