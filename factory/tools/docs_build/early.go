// card: C3-5, A27

package docsbuild

import (
	"strings"

	"factory/tools/record"
)

// Early documents supply author references, never report or approval fields.
type brief struct {
	Schema      string     `json:"schema"`
	Story       string     `json:"story"`
	Seq         int        `json:"record_seq"`
	Sections    sections   `json:"sections"`
	Unconfirmed []string   `json:"unconfirmed"`
	Gaps        []string   `json:"gaps"`
	Notes       []note     `json:"local_questions"`
	Placement   *placement `json:"placement,omitempty"`
	Plan        *plan      `json:"plan,omitempty"`
}

type note struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

// These are manual operator notes, not answers from a trusted question
// writer. A later stage cannot add its notes to an earlier document.
func notes(story record.Story, doc string) []note {
	out := []note{}
	stages := []string{"sources"}
	if doc == "test_plan" {
		stages = append(stages, "product", "plan")
	}
	for _, stage := range stages {
		for _, q := range story.Stages[stage].LocalQuestions {
			status := "pending"
			if q.Answer != "" {
				status = "answered locally"
			}
			out = append(out, note{q.ID, status})
		}
	}
	return out
}

type placement struct {
	Checking []string          `json:"checking"`
	Unplaced []string          `json:"unplaced"`
	Sources  map[string]string `json:"sources,omitempty"`
}

type plan struct {
	Checks             []plannedCheck `json:"checks"`
	WithoutObligations []string       `json:"requirements_without_obligations"`
}

type plannedCheck struct {
	Check       string   `json:"check"`
	Requirement string   `json:"requirement,omitempty"`
	Obligations []string `json:"obligations"`
}

func earlyFacts(story record.Story, items []record.Item, doc string) brief {
	b := brief{Schema: strings.ReplaceAll(doc, "_", "-") + "-facts/1", Story: story.Story, Seq: story.Seq, Unconfirmed: []string{}, Gaps: []string{}}
	names := []string{"understanding", "requirements", "questions", "assumptions", "findings"}
	if doc == "understanding" {
		names = append(names, "sources")
		b.Placement = &placement{Checking: []string{}, Unplaced: []string{}, Sources: map[string]string{}}
	} else {
		names = append(names, "checks", "critic_findings")
		b.Plan = &plan{Checks: []plannedCheck{}, WithoutObligations: []string{}}
	}
	b.Notes = notes(story, doc)
	b.Sections = blankSections(names)
	for _, name := range names {
		if !story.Knows(name) {
			b.Sections[name] = section{Status: "not built: " + name}
		}
	}
	for _, row := range items {
		if b.inScope(row) {
			b.Sections.include(row)
		}
	}
	b.link(indexRows(items, nil, story.LocalLateRequirements()...))
	return b
}

func (b brief) inScope(row record.Item) bool {
	if _, ok := b.Sections[row.Section]; !ok {
		return false
	}
	switch row.Section {
	case "findings":
		forPlan := strings.HasPrefix(row.Text("about"), "plan:")
		if b.Plan != nil {
			return forPlan && row.Stage == "plan"
		}
		return row.Stage == "sources" && !forPlan
	case "assumptions":
		if b.Plan != nil {
			return row.Stage == "product" || row.Stage == "plan"
		}
		return row.Stage == "sources"
	}
	return true
}

// Only the explicit checking references have a structured placement on the
// pilot record. Never infer an exclusion from absence or arbitrary prose.
func (b *brief) link(idx index) {
	checking := map[string]bool{}
	for _, id := range b.Sections["understanding"].IDs {
		for _, req := range idx.byID[id].List("checking") {
			checking[req] = true
		}
	}
	for _, id := range b.Sections["requirements"].IDs {
		source := idx.byID[id].Text("source")
		live := idx.has(source, "sources")
		if !live || idx.unconfirmed[id] {
			b.Unconfirmed = append(b.Unconfirmed, id)
		}
		if live && b.Placement != nil {
			b.Placement.Sources[id] = source
		}
		b.place(id, checking[id], idx.planned[id])
	}
	for _, name := range []string{"questions", "assumptions"} {
		b.Unconfirmed = append(b.Unconfirmed, b.Sections[name].IDs...)
	}
	for _, id := range b.Sections["checks"].IDs {
		b.addCheck(idx, id)
	}
}

func (b *brief) place(id string, checking, planned bool) {
	switch {
	case b.Plan != nil:
		if !planned {
			b.Plan.WithoutObligations = append(b.Plan.WithoutObligations, id)
			b.Gaps = append(b.Gaps, "no obligations for requirement: "+id)
		}
	case checking:
		b.Placement.Checking = append(b.Placement.Checking, id)
	default:
		b.Placement.Unplaced = append(b.Placement.Unplaced, id)
		b.Gaps = append(b.Gaps, "placement not established: "+id)
	}
}

func (b *brief) addCheck(idx index, id string) {
	row := idx.byID[id]
	c := plannedCheck{Check: id, Obligations: []string{}}
	if req := row.Text("requirement"); idx.has(req, "requirements") {
		c.Requirement = req
	} else {
		b.Gaps = append(b.Gaps, "check without live requirement: "+id)
	}
	for i := range row.List("then") {
		c.Obligations = append(c.Obligations, key(id, i))
	}
	if len(c.Obligations) == 0 {
		b.Gaps = append(b.Gaps, "no obligations recorded: "+id)
	}
	b.Plan.Checks = append(b.Plan.Checks, c)
}
