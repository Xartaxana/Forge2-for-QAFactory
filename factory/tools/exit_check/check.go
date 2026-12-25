// card: C3-3, A27

package exitcheck

import (
	"errors"
	"slices"

	pagescheck "factory/tools/pages_check"
	"factory/tools/record"
)

// notCompared is what a caller that compared no change tells the predicates.
const notCompared = "not compared"

// Check judges one stage and group of a snapshot from record.Load by the gate
// rows the caller took with pagescheck.Family. Met means every row was judged,
// with no debt and no unknown: no rows, or a row no code judges, is unknown.
func Check(rules []pagescheck.GateRule, in Input) Result {
	r := result(in.Story.Request, in.Stage, in.Group)
	if in.Story.Required(in.Stage) == nil {
		r.unknown("stages", "Cannot resolve the stage and its leaves in this story.", "none")
		return r
	}
	in.Rows = slices.DeleteFunc(in.Story.Live(""), func(row record.Item) bool { return !sees(row, in.Group) })
	if in.Changed == nil && in.NoChange == "" {
		in.NoChange = notCompared
	}
	if in.Hash == nil {
		in.Hash = func(string) (string, error) { return "", errors.New(notCompared) }
	}
	if len(rules) == 0 {
		r.unknown("gate-rules", "No gate row for this stage.", "none")
	}
	for _, rule := range rules {
		r.apply(rule, in)
	}
	r.checkTrace(in.Story.Live(""), in.Story)
	if len(r.Debts)+len(r.Unknowns) == 0 {
		r.Verdict = "met"
	}
	return r
}

func (r *Result) apply(rule pagescheck.GateRule, in Input) {
	judge := predicates[rule.Predicate]
	if judge == nil {
		r.unknown(rule.ID, "No code judges this gate row on a story.", rule.OnUnknown)
		return
	}
	debts, unknown, provisional := judge(in)
	for _, gap := range debts {
		r.refuse(rule, gap)
	}
	if unknown != "" {
		r.unknown(rule.ID, unknown, rule.OnUnknown)
	}
	r.Provisional = append(r.Provisional, provisional...)
}
