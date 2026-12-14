// card: C4-6

// Package dashboard renders only the operator's selected, sanitized exports.
// The import is not a launch journal and cannot attest to a run or its arm.
package dashboard

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"time"

	hostadapter "factory/tools/host_adapter"
	"factory/tools/local"
)

var armNames = []string{"free", "free+factory", "factory"}
var label = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,127}$`)

type manifest struct {
	Schema, Ticket string
	Runs           []pilotRun
}

type pilotRun struct {
	Run, Arm string
	Sessions []struct{ ID, Stage string }
}

type source struct {
	id, stage, run, arm string
	usage               hostadapter.UsageSource
	gap                 string
}

type capture struct {
	ticket    string
	sources   []*source
	copied    int
	remaining int64
	records   int
}

func readManifest(s local.Store, name string) (manifest, error) {
	var m manifest
	if !strings.HasSuffix(name, ".json") || !label.MatchString(name) || s.Check(name) != nil {
		return m, errors.New("use a local manifest name such as runs.json in dashboard/")
	}
	b, err := s.ReadBounded("dashboard/"+name, 1<<20)
	if err != nil {
		return m, errors.New("provide a regular manifest file (up to 1 MiB) in dashboard/")
	}
	if local.DecodeJSON(b, &m) != nil || m.Schema != "cost-pilot/1" || !label.MatchString(m.Ticket) ||
		len(m.Runs) == 0 || len(m.Runs) > 64 || s.Check(m.Ticket) != nil {
		return m, errors.New("provide a cost-pilot/1 manifest with one ticket and 1-64 runs")
	}
	return m, nil
}

func loadCapture(s local.Store, name string) (*capture, error) {
	c := &capture{remaining: 64 << 20}
	if name == "" {
		return c, nil
	}
	m, err := readManifest(s, name)
	if err != nil {
		return nil, err
	}
	c.ticket = m.Ticket
	runs := map[string]bool{}
	ids := map[string]bool{}
	for _, r := range m.Runs {
		if !slices.Contains(armNames, r.Arm) || !label.MatchString(r.Run) || runs[r.Run] || s.Check(r.Run) != nil {
			return nil, errors.New("use unique run IDs and arms free, free+factory or factory")
		}
		runs[r.Run] = true
		if len(r.Sessions) == 0 {
			return nil, errors.New("name at least one session per run")
		}
		for _, ref := range r.Sessions {
			entry := &source{id: ref.ID, stage: ref.Stage, run: r.Run, arm: r.Arm}
			if err = c.importSession(s, entry, ids); err != nil {
				return nil, err
			}
		}
	}
	c.deduplicate()
	return c, nil
}

func (c *capture) importSession(s local.Store, src *source, ids map[string]bool) error {
	key := strings.ToLower(src.id)
	if ids[key] || !label.MatchString(src.id) || s.Check(src.id) != nil || len(ids) >= 128 {
		return errors.New("list at most 128 distinct sessions using file-safe IDs")
	}
	if src.stage != "" && (src.arm != "factory" || !label.MatchString(src.stage) || s.Check(src.stage) != nil) {
		return errors.New("only a story flow can declare a stage; use its stage ID")
	}
	ids[key] = true
	c.sources = append(c.sources, src)
	return c.readSession(s, src)
}

func (c *capture) readSession(s local.Store, src *source) error {
	b, err := s.ReadBounded("dashboard/"+src.id+".jsonl", c.remaining)
	if errors.Is(err, fs.ErrNotExist) {
		src.gap = "missing export"
		return nil
	}
	if err != nil {
		return errors.New("use ordinary dashboard session files, at most 64 MiB combined")
	}
	c.remaining -= int64(len(b))
	src.usage, err = hostadapter.ReadUsage(bytes.NewReader(b))
	if err != nil {
		return err
	}
	c.records += len(src.usage.Requests)
	if c.records > 65536 {
		return errors.New("reduce the import to 65536 requests or fewer")
	}
	for _, u := range src.usage.Requests {
		if u.SessionID != src.id {
			return errors.New("session ID mismatch; use one matching sanitized file per session")
		}
	}
	c.copied += src.usage.Duplicates
	src.gap = strings.TrimPrefix(strings.TrimPrefix(src.usage.Incomplete, "incomplete: "), "unmeasured: ")
	return nil
}

func (s *source) first() time.Time {
	if len(s.usage.Requests) == 0 {
		return time.Time{}
	}
	return s.usage.Requests[0].At
}

// A key found in two runs cannot establish which arm spent it. Exclude
// every copy before considering streamed updates within the same run.
func (c *capture) overlaps() map[string]bool {
	owners := map[string]string{}
	conflicts := map[string]bool{}
	for _, src := range c.sources {
		for _, u := range src.usage.Requests {
			if prior := owners[u.RequestID]; prior != "" && prior != src.run {
				conflicts[u.RequestID] = true
			}
			owners[u.RequestID] = src.run
		}
	}
	return conflicts
}

func (s *source) exclude(conflicts map[string]bool) {
	requests := s.usage.Requests
	s.usage.Requests = slices.DeleteFunc(requests, func(u hostadapter.Usage) bool { return conflicts[u.RequestID] })
	if len(s.usage.Requests) != len(requests) {
		s.gap = strings.TrimPrefix(s.gap+"; overlapping runs: shared requests excluded", "; ")
	}
}

// Resumed sessions of one run keep one charge at the earliest source,
// with the largest streamed output. Equal output keeps the earlier record.
func (c *capture) deduplicate() {
	conflicts := c.overlaps()
	for _, src := range c.sources {
		src.exclude(conflicts)
		slices.SortStableFunc(src.usage.Requests, func(a, b hostadapter.Usage) int { return a.At.Compare(b.At) })
	}
	slices.SortStableFunc(c.sources, func(a, b *source) int { return a.first().Compare(b.first()) })
	type owner struct {
		src   *source
		index int
	}
	seen := map[string]owner{}
	for _, src := range c.sources {
		unique := src.usage.Requests[:0]
		for _, u := range src.usage.Requests {
			prev, found := seen[u.RequestID]
			if !found {
				seen[u.RequestID] = owner{src, len(unique)}
				unique = append(unique, u)
				continue
			}
			c.copied++
			held := &prev.src.usage.Requests[prev.index]
			old, known := held.Counts["out"]
			if n, ok := u.Counts["out"]; ok && (!known || n > old) {
				u.At, u.SessionID = held.At, held.SessionID
				*held = u
			}
		}
		src.usage.Requests = unique
	}
}

// Only adjacent observations from one session give an active interval.
// Parallel intervals are folded together before the row is displayed.
type span struct{ start, end time.Time }

func active(observed []span) string {
	if len(observed) == 0 {
		return "unmeasured"
	}
	slices.SortFunc(observed, func(a, b span) int { return a.start.Compare(b.start) })
	var total time.Duration
	var end time.Time
	for _, p := range observed {
		if p.start.After(end) {
			end = p.start
		}
		if p.end.After(end) {
			total += p.end.Sub(end)
			end = p.end
		}
	}
	if total == 0 {
		return "unmeasured"
	}
	if total < time.Second {
		return "<1s"
	}
	return total.Truncate(time.Second).String()
}

func (c *capture) warnings() []string {
	var result []string
	if c.copied > 0 {
		result = append(result, fmt.Sprintf("Copied history: %d duplicates counted once.", c.copied))
	}
	for _, src := range c.sources {
		if src.gap != "" {
			result = append(result, src.id+": "+src.gap)
		}
	}
	return result
}
