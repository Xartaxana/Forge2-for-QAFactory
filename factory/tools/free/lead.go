// card: C4-1

package free

import (
	"slices"

	"factory/tools/local"
	"factory/tools/rows"
)

// leadStage is the one stage the leader leads, a free request's or a story's (W-785CWD, one road): what both tables say of a
// stage, and the row it came from. ofFree and ofStory are its only makers.
type leadStage struct {
	ID, Label, Gate string // Gate: the row's exit
	Critic, Stop    string // "none" on every free row
	GroupsMax       int
	Free            *rows.FreeStage // nil on a story
	Story           *rows.Stage     // nil on a free request
}

func ofFree(st rows.FreeStage) leadStage {
	return leadStage{ID: st.ID, Label: st.Label, Gate: st.Exit, Critic: "none", Stop: "none", GroupsMax: st.GroupsMax, Free: &st}
}

func ofStory(st rows.Stage) leadStage {
	return leadStage{ID: st.ID, Label: st.Label, Gate: st.Exit, Critic: st.Critic, Stop: st.Stop, GroupsMax: st.GroupsMax, Story: &st}
}

func ofFrees(table []rows.FreeStage) (out []leadStage) {
	for _, st := range table {
		out = append(out, ofFree(st))
	}
	return out
}

// freeRow is the stage as the helpers of ceiling.go take it: the free row itself, else the story stage's id and name, which
// is all the stop at a ceiling and a dead end read.
func (st leadStage) freeRow() rows.FreeStage {
	if st.Free != nil {
		return *st.Free
	}
	return rows.FreeStage{ID: st.ID, Label: st.Label}
}

// flowOf is the flow the start row names; "" is a free request.
func flowOf(rs []Row) string {
	if i := lastKind(rs, "start"); i >= 0 {
		return str(rs[i]["flow"])
	}
	return ""
}

// ledTable alone chooses the table a request is led by: the free rows, or the rows of the start row's flow.
func ledTable(s local.Store, rs []Row) ([]leadStage, error) {
	flow := flowOf(rs)
	if flow == "" {
		table, err := freeTable(s)
		return ofFrees(table), err
	}
	routes, err := rows.Routes(s.Package)
	if err != nil {
		return nil, err
	}
	if len(routes[flow]) == 0 {
		return nil, local.PackageDefect("stages.yaml names no route " + flow + ", the flow this request was started with")
	}
	var out []leadStage
	for _, st := range routes[flow] {
		out = append(out, ofStory(st))
	}
	return out, nil
}

// ledLabel is the stage's name for a person with its group's name, or the id when the table does not name it.
func ledLabel(led []leadStage, id, group string) string {
	label := id
	if i := slices.IndexFunc(led, func(st leadStage) bool { return st.ID == id }); i >= 0 {
		label = led[i].Label
	}
	if group != "" {
		label += " " + group
	}
	return label
}
