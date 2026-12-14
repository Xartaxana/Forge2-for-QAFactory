// card: C3-1, C4-3, A27
package record

import (
	"maps"
	"slices"
)

// Story is one checked record/1 snapshot. It is not a pilot record, a proof of
// identity, or a grant. Reading a snapshot never starts a stage or a host.
type Story struct {
	Schema           string                `json:"schema"`
	Story            string                `json:"story"`
	Route            string                `json:"route"`
	Follows          string                `json:"follows,omitempty"`
	Mode             string                `json:"mode"`
	PackageSHA256    string                `json:"package_sha256"`
	Seq              int                   `json:"seq"`
	ApprovedPlanSeq  *int                  `json:"approved_plan_seq"`
	LocalCheckpoints *int                  `json:"local_checkpoints,omitempty"`
	Stages           map[string]StageState `json:"stages"`
	Rows             []Item                `json:"rows"`
	rules            *contract
	// Candidate only: move these new rows to a local plan repair rather
	// than discarding the finding batch. Never read from or saved to disk.
	repairFrom int
}

type StageState struct {
	State          string          `json:"state"`
	Since          string          `json:"since"`
	Reason         string          `json:"reason,omitempty"`
	LocalQuestions []LocalQuestion `json:"local_questions,omitempty"`
}

// LocalQuestion is an operator note, never a trusted answer, approval or
// permission. Only the live local copy supports this manual handoff.
type LocalQuestion struct {
	ID     string `json:"id"`
	Text   string `json:"text"`
	Answer string `json:"answer,omitempty"`
}

// Draft is the entire performer input. No ID, provenance, authority, launch
// group, trusted outcome or lifecycle metadata can come from an add packet.
type Draft struct {
	Section string         `json:"section"`
	Empty   string         `json:"empty,omitempty"`
	From    []string       `json:"from,omitempty"`
	Fields  map[string]any `json:"fields,omitempty"`
}

type Item struct {
	ID         string `json:"id"`
	Seq        int    `json:"seq"`
	Stage      string `json:"stage"`
	By         string `json:"by"`
	Group      string `json:"group"`
	State      string `json:"state"`
	ObtainedBy string `json:"obtained_by"`
	Supersedes string `json:"supersedes,omitempty"`
	Why        string `json:"why,omitempty"`
	Draft
}

// Text and List read validated fields; a missing field is not a gate success.
func (row Item) Text(name string) string {
	s, _ := row.Fields[name].(string)
	return s
}

func (row Item) List(name string) []string {
	switch values := row.Fields[name].(type) {
	case []string:
		return slices.Clone(values)
	case []any:
		out := make([]string, len(values))
		for i, v := range values {
			s, ok := v.(string)
			if !ok {
				return nil
			}
			out[i] = s
		}
		return out
	}
	return nil
}

// Live excludes the entire previous chain even when its tip later went stale.
// A controlled empty outcome is a row, not an absent section.
func (d Story) Live(section string) []Item {
	replaced := map[string]bool{}
	for _, row := range d.Rows {
		if row.Supersedes != "" {
			replaced[row.Supersedes] = true
		}
	}
	out := []Item{}
	for _, row := range d.Rows {
		if row.State == "live" && !replaced[row.ID] && (section == "" || section == row.Section) {
			out = append(out, row)
		}
	}
	return out
}

// Knows distinguishes an unbuilt section from a built one with no live rows.
func (d Story) Knows(section string) bool {
	return d.rules != nil && d.rules.Sections[section].Prefix != ""
}

func (d Story) EmptyAllowed(section, kind string) bool {
	return d.EmptyWords(section, kind) != ""
}

func (d Story) EmptyWords(section, kind string) string {
	if d.rules == nil {
		return ""
	}
	return d.rules.empty[section][kind]
}

func (d Story) Sections() []string {
	if d.rules == nil {
		return nil
	}
	return slices.Sorted(maps.Keys(d.rules.Sections))
}

// Required reads the stage definition used to admit this very snapshot.
func (d Story) Required(stage string) []string {
	if d.rules == nil {
		return nil
	}
	return slices.Clone(d.rules.stages[stage].Required)
}
