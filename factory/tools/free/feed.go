// card: L-467LOQ (node N4a)

package free

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	hostadapter "factory/tools/host_adapter"
	"factory/tools/local"
	"factory/tools/rows"
)

// feed gives checker k its pages one per turn after the first launch (A 2, feed_first/feed_next): by resume
// when the profile has one, else each page a fresh launch with the first brief, the earlier replies and the next page.
// Each reply is written to checks/<k>.said.md as it comes, so a refused or stopped run still holds them.
func (r *runner) feed(st rows.FreeStage, k int, brief string, res hostadapter.Result) error {
	pages := r.plan.Checks[k-1].Pages
	for p := 1; p <= len(pages); p++ {
		if err := writeSaid(r.s, r.rec, r.table, r.plan, k, p, res.Reply); err != nil {
			return err
		}
		if p == len(pages) {
			return nil
		}
		var next string
		var err error
		if r.canResume && res.Session != "" {
			if next, err = r.pageText(st, k, "", p+1); err == nil {
				res, err = r.call(st, k, next, res.Session)
			}
		} else if next, err = r.pageText(st, k, brief, p+1); err == nil {
			res, err = r.call(st, k, next, "")
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// pageText is checker k's page p (p > 1) as a launch reads it, the one composition of feed and `next`'s handPage: the feed_next
// slots over the page file; with a brief (no resume) the first brief and the replies so far come before it.
func (r *runner) pageText(st rows.FreeStage, k int, brief string, p int) (string, error) {
	pg := r.plan.Checks[k-1].Pages[p-1]
	text, found, err := r.rec.read(r.s, "pages/"+pg+".md")
	if err != nil || !found {
		return "", fmt.Errorf("feed: page %s of %s: %v", pg, r.rec.Rel, cmpErr(err, "is missing"))
	}
	next, err := r.render("feed_next", st.ID, map[string]string{"n": strconv.Itoa(p), "of": strconv.Itoa(len(r.plan.Checks[k-1].Pages)), "pg": pg, "text": text, "task": r.rec.Rel, "id": strconv.Itoa(k)})
	if err != nil || brief == "" {
		return next, err
	}
	name := fmt.Sprintf("checks/%d.said.md", k)
	said, _, err := r.rec.read(r.s, name)
	if err != nil {
		return "", named(r.rec, name, err) // the replies so far are part of the page's text: an unreadable file is named, as the final's brief names it
	}
	return brief + "\n\n" + said + "\n" + next, nil
}

// saidPages is the one reader of checker n's said file: its page blocks by page name, found by the rendered header of each
// page of the plan: the header is data (part_said_header), so a reworded row still finds the blocks an earlier run wrote with the same row.
// Limit (N10): a row reworded between two pages of one request (a package update mid-run) no longer finds the earlier
// pages' blocks, and the next write drops them; the old regex lost them the same way.
func saidPages(s local.Store, rec Record, table []rows.FreeStage, plan *Plan, n int) (map[string]string, error) {
	items, err := rows.ReadAssignments(s.Package)
	if err != nil {
		return nil, err
	}
	old, _, err := rec.read(s, fmt.Sprintf("checks/%d.said.md", n))
	if err != nil {
		return nil, named(rec, fmt.Sprintf("checks/%d.said.md", n), err)
	}
	type at struct {
		pg  string
		pos int
	}
	var heads []at
	for _, pg := range plan.Checks[n-1].Pages {
		h, err := saidHeader(items, table, n, pg)
		if err != nil {
			return nil, err
		}
		if strings.Contains(old, h) {
			heads = append(heads, at{pg, strings.Index(old, h)})
		}
	}
	slices.SortFunc(heads, func(a, b at) int { return a.pos - b.pos })
	have := map[string]string{}
	for i, h := range heads {
		end := len(old)
		if i+1 < len(heads) {
			end = heads[i+1].pos
		}
		have[h.pg] = strings.TrimRight(old[h.pos:end], "\n")
	}
	return have, nil
}

func saidHeader(items []rows.Assignment, table []rows.FreeStage, n int, pg string) (string, error) {
	m := &maker{items: items}
	h := m.part("part_said_header", table[len(table)-1].ID, map[string]string{"id": strconv.Itoa(n), "pg": pg})
	return h, m.err
}

// writeSaid is the only writer of checks/<n>.said.md: one block per page, in page order, the whole file
// written by temporary file and rename (Store.Write), no lock. Two calls at one instant may lose a block,
// which is safe only because one writer is live per file (the runner's feed, or the person's session through said; M3).
// page is the 1-based page number in checker n's group; the block's header names the page. Page 0 is the file's one
// reset (retireSaid's call, which holds no plan): the file is emptied, so a restart from page 1 writes only the live attempt.
func writeSaid(s local.Store, rec Record, table []rows.FreeStage, plan *Plan, n, page int, reply string) error {
	if page == 0 {
		return s.Write(rec.name+"/"+fmt.Sprintf("checks/%d.said.md", n), nil)
	}
	if n < 1 || n > len(plan.Checks) || page < 1 || page > len(plan.Checks[n-1].Pages) {
		return fmt.Errorf("said: checker %d page %d is not in the plan", n, page)
	}
	pages := plan.Checks[n-1].Pages
	items, err := rows.ReadAssignments(s.Package)
	if err != nil {
		return err
	}
	m := &maker{items: items}
	body := reply
	if strings.TrimSpace(reply) == "" {
		body = m.part("part_no_reply", table[len(table)-1].ID, nil)
	}
	if m.err != nil {
		return m.err
	}
	head, err := saidHeader(items, table, n, pages[page-1])
	if err != nil {
		return err
	}
	have, err := saidPages(s, rec, table, plan, n)
	if err != nil {
		return err
	}
	have[pages[page-1]] = head + strings.TrimRight(body, "\n")
	var blocks []string
	for _, pg := range pages {
		if b, ok := have[pg]; ok && !slices.Contains(blocks, b) {
			blocks = append(blocks, b)
		}
	}
	text := strings.Join(blocks, "\n\n") + "\n"
	if len(text) > maxRecord { // re-review 2 S1: every reader takes the file whole through maxRecord, so the file is bounded, both roads
		return fmt.Errorf("free: %s/checks/%d.said.md would pass %d bytes in all; write the reply in fewer words", rec.Rel, n, maxRecord)
	}
	return s.Write(rec.name+"/"+fmt.Sprintf("checks/%d.said.md", n), []byte(text))
}

// retireSaid sets checker n's dead replies aside in checks/<n>.dead.said.md (its only writer) and empties checks/<n>.said.md,
// so the restart from page 1 writes a file only the live attempt is in.
func retireSaid(s local.Store, rec Record, n int) error {
	name := fmt.Sprintf("checks/%d.said.md", n)
	old, found, err := rec.read(s, name)
	if err != nil {
		return named(rec, name, err)
	} else if !found || old == "" {
		return nil
	}
	if err = s.Append(rec.name+"/"+fmt.Sprintf("checks/%d.dead.said.md", n), []byte(old)); err != nil {
		return err
	}
	return writeSaid(s, rec, nil, nil, n, 0, "")
}

var replyHead = regexp.MustCompile(`(?m)^### reply \d+$`)

// replyProblem is said's guard on her words, in one place so ask holds it on each offered option (spec r5 item 2, re-review 4
// F2: an option said back verbatim was refused): the N2 review F1, a head line in her words would forge reply boundaries.
func replyProblem(body string) error {
	if replyHead.MatchString(body) {
		return errors.New("free: a line of your words reads `### reply <n>`, the answer file's separator; reword that line and say it again")
	}
	return nil
}

// writeReply is the one writer of questions/<n>.answer.md: every reply in order as "### reply k" and her words, the whole
// file by temporary file and rename, no lock and no state row (ruling 3). Two replies in one instant: the later rename wins,
// and the person's session is the one writer, so it can only be her own second word.
func writeReply(s local.Store, rec Record, n int, reply string) error {
	name := fmt.Sprintf("questions/%d.answer.md", n)
	old, _, err := rec.read(s, name)
	if err != nil {
		return named(rec, name, err)
	}
	if old = strings.TrimRight(old, "\n"); old != "" {
		old += "\n\n"
	}
	head := fmt.Sprintf("### reply %d\n", len(replyHead.FindAllString(old, -1))+1)
	text := old + head + strings.TrimRight(reply, "\n") + "\n"
	if len(text) > maxRecord { // F8: the file is read whole by every reader of questions/, so the file is bounded, not each reply
		return fmt.Errorf("free: the replies to question %d would pass %d bytes in all; give the substance in fewer", n, maxRecord)
	}
	return s.Write(rec.name+"/"+name, []byte(text))
}
