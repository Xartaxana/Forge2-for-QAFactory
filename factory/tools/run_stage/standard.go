// card: C4-1, A27

package runstage

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strings"
	"time"

	"factory/tools/knowledge"
	"factory/tools/local"
	"factory/tools/record"
)

// StageHost is a trusted integration, not a program selected by the project.
// It must independently verify a fresh, isolated launch for the exact binding,
// and recheck that binding at dispatch. No project receipt implements it.
// The host receives one scoped JSON handoff, not a transcript. It must start
// a new isolated performer and honor cancellation and the response byte cap.
type StageHost interface {
	Verify(context.Context, LaunchBinding) error
	Launch(context.Context, LaunchBinding, []byte, int) ([]byte, error)
}

type LaunchBinding struct {
	Package, PackageSHA256, Project, Story, Mode, Stage string
}

var errLaunchUnproven = errors.New("no_move: host_launch; standard story launch requires an independently verified host; for a local live review use factory story guide")

// Standard performs at most one move. The shipped profiles do not yet have
// a StageHost. Only the comparison pilot enters this path; guided progress is separate.
func Standard(s local.Store, host StageHost, args []string, out io.Writer) error {
	c, err := parseStandard(args)
	if err != nil {
		return err
	}
	if host == nil {
		return errLaunchUnproven
	}
	if err := record.CheckAccess(s, c.id); err != nil {
		return err
	}
	if c.action == "resume" {
		return resumeStandard(s, c.id, out)
	}
	var v savedView
	if err := s.Locked(record.StoryLock(c.id), func() error {
		q, err := standardStory(s, c.id)
		if err != nil {
			return err
		}
		d, err := q.prepareMove(c)
		if err != nil {
			return err
		}
		v, err = q.launch(host, d, c.action == "start")
		return err
	}); err != nil {
		return err
	}
	if err := json.NewEncoder(out).Encode(v); err != nil {
		return fmt.Errorf("story progress saved; use factory story resume before choosing the next move: %w", err)
	}
	return nil
}

type standardCall struct{ action, id, goal, stage string }

// prepareMove runs under the story lock, before any host interaction.
func (q storySession) prepareMove(c standardCall) (savedStory, error) {
	if c.action == "start" {
		if _, err := q.store.ReadBounded(q.path, 1); !errors.Is(err, fs.ErrNotExist) {
			return savedStory{}, errors.New("story already exists or is inaccessible; choose a fresh story ID")
		}
		if err := q.store.Check(c.goal); err != nil {
			return savedStory{}, err
		}
		return savedStory{storyBinding: q.binding, Goal: c.goal, Steps: []stageOutput{}}, nil
	}
	d, err := q.read()
	if err != nil {
		return savedStory{}, err
	}
	if d.Pending != "" {
		return savedStory{}, errors.New("story stopped: previous launch is unresolved; resume to inspect without retrying")
	}
	if len(d.Steps) >= len(q.stages) || q.stages[len(d.Steps)].ID != c.stage {
		return savedStory{}, errors.New("expected stage is not open; use factory story resume before choosing the next move")
	}
	return d, nil
}

// Require the exact ordered flags and a single trailing value.
func standardValue(options []string, flags ...string) string {
	n := len(flags)
	if len(options) != n+1 || !slices.Equal(options[:n], flags) {
		return ""
	}
	return options[n]
}

func parseStandard(args []string) (standardCall, error) {
	var c standardCall
	if len(args) < 3 || args[1] != "--story" {
		return c, standardUsage()
	}
	c.action, c.id = args[0], args[2]
	options := args[3:]
	switch c.action {
	case "start":
		c.goal = standardValue(options, "--route", "story", "--mode", "comparison", "--goal")
		if strings.TrimSpace(c.goal) == "" || len(c.goal) > fixtureLimit {
			return c, standardUsage()
		}
	case "next":
		c.stage = standardValue(options, "--mode", "comparison", "--stage")
		if c.stage == "" {
			return c, standardUsage()
		}
	case "resume":
		if !slices.Equal(options, []string{"--mode", "comparison"}) {
			return c, standardUsage()
		}
	default:
		return c, standardUsage()
	}
	return c, nil
}

func resumeStandard(s local.Store, id string, out io.Writer) error {
	q, err := standardStory(s, id)
	if err != nil {
		return err
	}
	d, err := q.read()
	if err != nil {
		return err
	}
	v, err := q.view(d)
	if err != nil {
		return err
	}
	return json.NewEncoder(out).Encode(v)
}

// This local pilot binding is not full C4-1/A27. Before supplying a
// production host the integration needs the full gate table/loader and the
// host authorization, budget, approval and evidence contracts.
func standardStory(s local.Store, id string) (storySession, error) {
	q, err := openStory(s, id)
	if err != nil {
		return q, err
	}
	q.binding.Schema = "story-standard-pilot/1"
	q.binding.ProjectSHA256 = fmt.Sprintf("%x", sha256.Sum256([]byte(s.Project)))
	q.binding.storyRoute = storyRoute{Route: "story", Mode: "comparison", Decision: "standard_pilot", HostLaunch: "pilot integration only; not scored"}
	return q, nil
}

func (q storySession) launch(host StageHost, d savedStory, starting bool) (savedView, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	binding := LaunchBinding{q.store.Package, q.store.ApprovedDigest, q.store.Project, d.Story, d.Mode, q.stages[len(d.Steps)].ID}
	if host.Verify(ctx, binding) != nil || ctx.Err() != nil {
		return savedView{}, errLaunchUnproven
	}
	if starting {
		k, ids, err := knowledge.ContextWithIDs(q.store)
		if err != nil {
			return savedView{}, err
		}
		d.UntrustedKnowledge, d.KnowledgeGiven = k, ids
	}
	b, err := q.handoff(d)
	if err != nil {
		return savedView{}, err
	}
	d.Pending = binding.Stage
	if ctx.Err() != nil {
		return savedView{}, errLaunchUnproven
	}
	if err = q.save(d); err != nil {
		return savedView{}, err
	}
	packet, err := host.Launch(ctx, binding, b, fixtureLimit)
	if err != nil || ctx.Err() != nil || len(packet) > fixtureLimit {
		return savedView{}, fmt.Errorf("story stopped at %s: launch failed or exceeded its limit; attempt retained", d.Pending)
	}
	return q.acceptResponse(d, packet)
}

func (q storySession) handoff(d savedStory) ([]byte, error) {
	v, err := q.view(d)
	if err != nil {
		return nil, err
	}
	// Only the next scoped handoff crosses the trust boundary.
	b, err := json.Marshal(struct {
		savedView
		Response string `json:"response_contract"`
	}{v, responseContract})
	if err != nil {
		return nil, err
	}
	if len(b) > fixtureLimit {
		return nil, errors.New("story handoff exceeds the 1 MiB pilot limit")
	}
	return b, q.store.Check(string(b))
}

// An invalid response must leave the saved pending attempt intact.
func (q storySession) acceptResponse(d savedStory, packet []byte) (savedView, error) {
	if err := q.store.Check(string(packet)); err != nil {
		return savedView{}, err
	}
	var step stageOutput
	if local.DecodeJSON(packet, &step) != nil {
		return savedView{}, fmt.Errorf("story stopped at %s: invalid stage response; attempt retained", d.Pending)
	}
	d.Pending = ""
	d.Steps = append(d.Steps, step)
	result, err := q.view(d)
	if err != nil {
		return savedView{}, err
	}
	return result, q.save(d)
}

const responseContract = "Return one JSON object with stage (the stage ID), rows (objects with section and exactly one of text or empty_reason), knowledge_given (copy the issued IDs in order), and knowledge_outcome (one object per ID). An outcome object carries id and outcome: done, not_applicable with why, asked with question, or unavailable with nonempty attempts. Do not copy example verdicts or invent evidence."

func standardUsage() error {
	return errors.New("usage: factory story start --story <id> --route story --mode comparison --goal <words> | next --story <id> --mode comparison --stage <expected> | resume --story <id> --mode comparison")
}
