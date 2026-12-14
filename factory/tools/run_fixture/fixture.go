// card: C4-4, L-337JGZ

// Package runfixture observes only the factory's bundled arithmetic controls.
// Its private receipt is a local content witness, never a project result.
package runfixture

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"slices"

	"factory/tools/local"
	"factory/tools/record"
)

const Usage = "run_fixture --story <id> --obligation <check>.1"

type Result struct {
	Variant string `json:"variant"`
	Outcome string `json:"outcome"`
	Empty   int    `json:"empty"`
	One     int    `json:"one"`
}

// Observation names the exact private receipt bytes, not a record row.
type Observation struct {
	Scope      string   `json:"scope"`
	Fixture    string   `json:"fixture"`
	Obligation string   `json:"obligation"`
	Results    []Result `json:"results"`
	Bytes      int      `json:"bytes"`
	SHA256     string   `json:"sha256"`
}

type receipt struct {
	Scope         string   `json:"scope"`
	Fixture       string   `json:"fixture"`
	Story         string   `json:"story"`
	Obligation    string   `json:"obligation"`
	PackageSHA256 string   `json:"package_sha256"`
	ContextSHA256 string   `json:"context_sha256"`
	ExpectedEmpty int      `json:"expected_empty"`
	ExpectedOne   int      `json:"expected_one"`
	Results       []Result `json:"results"`
	ResultsBytes  int      `json:"results_bytes"`
	ResultsSHA256 string   `json:"results_sha256"`
}

func name(d record.Story) string {
	return "stories/" + d.Story + "/facts/basket-receipt.json"
}

// Only a completed local plan can anchor this rehearsal. A rewind invalidates
// it until rechecked. A stopped story cannot run controls.
func planned(d record.Story) bool {
	if d.LocalCheckpoints == nil || d.Stages["plan"].State != "open" {
		return false
	}
	if *d.LocalCheckpoints == len(d.Stages) {
		return true
	}
	p, stages, err := d.LocalPrefix("")
	if err != nil || p.Status != "ready" {
		return false
	}
	for _, stage := range stages[:p.Completed] {
		if stage.ID == "plan" {
			return true
		}
	}
	return false
}

// The exact four drafts are a fixture protocol, not a detector for project
// wording. References are resolved from the live rows, never from a result.
func basketSource(src, req record.Item) bool {
	return src.Section == "sources" && src.Stage == "sources" && len(src.From) == 0 &&
		len(src.Fields) == 1 && src.Text("text") == "The basket total is five times the item count." &&
		req.Section == "requirements" && req.Stage == "sources" && len(req.Fields) == 2 && req.Text("text") == "Empty costs zero; two cost ten." &&
		slices.Equal(req.From, []string{src.ID})
}

func basketPlan(src, req, exp, check record.Item) bool {
	return basketSource(src, req) && exp.Stage == "plan" && exp.Section == "expectations" &&
		exp.Text("requirement") == req.ID && exp.Text("kind") == "source" && len(exp.Fields) == 2 &&
		slices.Equal(exp.From, []string{req.ID}) && len(check.Fields) == 2 &&
		slices.Equal(check.List("then"), []string{"zero", "ten"})
}

var errPlan = errors.New("use factory story local resume and complete the bundled basket plan; select its live empty-basket obligation")

func bind(d record.Story, obligation string) (receipt, error) {
	if !planned(d) {
		return receipt{}, errPlan
	}
	byID := map[string]record.Item{}
	var check record.Item
	for _, row := range d.Live("") {
		byID[row.ID] = row
		if row.Section == "checks" && record.ObligationID(row.ID, 0) == obligation {
			check = row
		}
	}
	if check.Stage != "plan" || len(check.From) != 1 {
		return receipt{}, errPlan
	}
	exp, req := byID[check.From[0]], byID[check.Text("requirement")]
	src := byID[req.Text("source")]
	if !basketPlan(src, req, exp, check) {
		return receipt{}, errPlan
	}
	context, err := json.Marshal([]any{d.Stages["plan"].Since, src, req, exp, check})
	if err != nil {
		return receipt{}, err
	}
	return receipt{Scope: "bundled synthetic only; not a project result", Fixture: "basket-price/1",
		Story: d.Story, Obligation: record.ObligationID(check.ID, 0),
		PackageSHA256: d.PackageSHA256, ContextSHA256: record.Digest(context), ExpectedEmpty: 0, ExpectedOne: 5}, nil
}

// The assertion is independent of the implementation under test. The seed
// imposes a minimum charge; one item is the adjacent positive control.
func (r receipt) observe(variant string, minimum int) Result {
	total := func(quantity int) int { return max(minimum, quantity) * 5 }
	got := Result{Variant: variant, Empty: total(0), One: total(1), Outcome: "failed"}
	if got.Empty == r.ExpectedEmpty && got.One == r.ExpectedOne {
		got.Outcome = "passed"
	}
	return got
}

func (r receipt) encode() ([]byte, error) {
	results, err := json.Marshal(r.Results)
	if err != nil {
		return nil, err
	}
	r.ResultsBytes, r.ResultsSHA256 = len(results), record.Digest(results)
	return json.Marshal(r)
}

func (r receipt) view(data []byte) *Observation {
	return &Observation{r.Scope, r.Fixture, r.Obligation, r.Results, len(data), record.Digest(data)}
}

// Run accepts no command, external source, output path or reported verdict.
// Success means both observations were saved, not that both controls passed.
func Run(s local.Store, args []string, out io.Writer) error {
	if local.InLaunch() || s.Redact == nil {
		return errors.New("use the approved operator session with secret masking")
	}
	if len(args) != 4 || args[0] != "--story" || args[2] != "--obligation" {
		return errors.New("usage: factory " + Usage)
	}
	var observation *Observation
	err := record.WithLive(s, args[1], func(d record.Story) error {
		r, err := bind(d, args[3])
		if err != nil {
			return err
		}
		r.Results = []Result{r.observe("clean", 0), r.observe("seeded-minimum", 1)}
		data, err := r.encode()
		if err != nil {
			return err
		}
		if err := s.Check(string(data)); err != nil {
			return err
		}
		if err := s.Write(name(d), data); err != nil {
			return errors.New("cannot save the fixture receipt; check the local facts folder and retry")
		}
		observation = r.view(data)
		return nil
	})
	if err != nil {
		return err
	}
	return json.NewEncoder(out).Encode(observation)
}

// Current runs under the report writer's WithLive lock. Compare canonical
// bytes against the fixed control key without running a test during a read.
// Even an exact match is not authentication or evidence about the project.
func Current(s local.Store, d record.Story) *Observation {
	if local.InLaunch() || s.Redact == nil || d.LocalCheckpoints == nil {
		return nil
	}
	data, err := s.ReadBounded(name(d), 2048)
	var saved receipt
	if err != nil || local.DecodeJSON(data, &saved) != nil {
		return nil
	}
	r, err := bind(d, saved.Obligation)
	if err != nil {
		return nil
	}
	r.Results = []Result{{"clean", "passed", 0, 5}, {"seeded-minimum", "failed", 5, 5}}
	want, err := r.encode()
	if err != nil || !bytes.Equal(data, want) || s.Check(string(data)) != nil {
		return nil
	}
	return saved.view(data)
}
