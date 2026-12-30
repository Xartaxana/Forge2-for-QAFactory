// card: L-467LOQ (node N4a)

package free

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"factory/tools/local"
	"factory/tools/rows"
)

// pageText is part p (p > 1) of a step or of checker k as `next` hands it: the first brief, the replies so far, then the
// part itself: for a flow the row of its moment over its pages, else the feed_next slots over the page file.
func (r *runner) pageText(st rows.FreeStage, k int, brief string, p int) (string, error) {
	next, err := r.partText(st, k, p)
	if err != nil {
		return next, err
	}
	name := r.turns(st, k).file
	said, _, err := r.rec.read(r.s, name)
	if err != nil {
		return "", named(r.rec, name, err) // the replies so far are part of the page's text: an unreadable file is named, as the final's brief names it
	}
	return brief + "\n\n" + said + "\n" + next, nil
}

func (r *runner) partText(st rows.FreeStage, k, p int) (string, error) {
	parts := r.parts(st, k)
	slots := map[string]string{"n": strconv.Itoa(p), "of": strconv.Itoa(len(parts)), "task": r.rec.Rel, "id": strconv.Itoa(k)}
	part := parts[p-1]
	if st.Flow != "" {
		f := &fill{s: r.s, rec: r.rec}
		blocks, err := f.pageBlocks(part.Pages)
		if err != nil {
			return "", err
		}
		slots["pages"], slots["task_id"] = strings.Join(blocks, "\n\n"), r.rec.ID
		row, _ := rows.FindAssignment(r.items, "moment", part.Moment)
		return r.render("moment", part.Moment, onlyNamed(row.Text, slots))
	}
	text, found, err := r.rec.read(r.s, "pages/"+part.Moment+".md")
	if err != nil || !found {
		return "", fmt.Errorf("feed: page %s of %s: %v", part.Moment, r.rec.Rel, cmpErr(err, "is missing"))
	}
	slots["pg"], slots["text"] = part.Moment, text
	return r.render("feed_next", st.ID, slots)
}

// saidPages is the one reader of a said file: its blocks by part name, found by the rendered header of each
// part: the header is data (part_said_header), so a reworded row still finds the blocks an earlier run wrote with the same row.
// Limit (N10): a row reworded between two pages of one request (a package update mid-run) no longer finds the earlier
// pages' blocks, and the next write drops them; the old regex lost them the same way.
func saidPages(s local.Store, rec Record, table []rows.FreeStage, of turns) (map[string]string, error) {
	items, err := rows.ReadAssignments(s.Package)
	if err != nil {
		return nil, err
	}
	old, _, err := rec.read(s, of.file)
	if err != nil {
		return nil, named(rec, of.file, err)
	}
	type at struct {
		pg  string
		pos int
	}
	var heads []at
	for _, pg := range of.names {
		h, err := saidHeader(items, table, of.k, pg)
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

// saidFile is checker n's said file, relative to the request's record.
func saidFile(n int) string { return fmt.Sprintf("checks/%d.said.md", n) }

// writeSaid writes the replies of checks/<n>.said.md: one block per page, in page order, the whole file
// written by temporary file and rename (Store.Write), no lock. Two calls at one instant may lose a block,
// which is safe only because one writer is live per file (the person's session through said; M3).
// page is the 1-based page number in checker n's group; the block's header names the page.
func writeSaid(s local.Store, rec Record, table []rows.FreeStage, plan *Plan, n, page int, reply string) error {
	if !plan.holds(n, page) {
		return fmt.Errorf("said: checker %d page %d is not in the plan; factory free next --task %s names the checker and the page whose reply is missing", n, page, rec.ID)
	}
	return replyIn(s, rec, table, turns{saidFile(n), n, plan.Checks[n-1].Pages}, page, reply)
}

// replyIn puts the reply to part `page` in its place in the said file; the caller has checked that the part is one of of's.
func replyIn(s local.Store, rec Record, table []rows.FreeStage, of turns, page int, reply string) error {
	n, pages := of.k, of.names
	items, err := rows.ReadAssignments(s.Package)
	if err != nil {
		return err
	}
	head, err := saidHeader(items, table, n, pages[page-1])
	if err != nil {
		return err
	}
	have, err := saidPages(s, rec, table, of)
	if err != nil {
		return err
	}
	if err = quotedPage(items, table, n, page, pages, have, reply); err != nil {
		return err
	}
	have[pages[page-1]] = head + strings.TrimRight(reply, "\n")
	var blocks []string
	for _, pg := range pages {
		if b, ok := have[pg]; ok {
			blocks = append(blocks, b)
		}
	}
	text := strings.Join(blocks, "\n\n") + "\n"
	if len(text) > maxRecord { // re-review 2 S1: every reader takes the file whole through maxRecord, so the file is bounded
		return fmt.Errorf("free: %s/%s would pass %d bytes in all; write the reply in fewer words", rec.Rel, of.file, maxRecord)
	}
	return s.Write(rec.name+"/"+of.file, []byte(text))
}

// quotedPage refuses a reply that holds the heading of a later page, or of an earlier one with no reply yet: saidPages
// would read the words after it as that page's own reply, and its real reply would replace them (L-675GFU). An earlier
// page's reply stands above, so its heading is found there first and may be quoted. The reply is matched as the file will
// hold it, with the blank line that joins the next block.
func quotedPage(items []rows.Assignment, table []rows.FreeStage, n, page int, pages []string, have map[string]string, reply string) error {
	held := strings.TrimRight(reply, "\n") + "\n\n"
	for i, pg := range pages {
		if _, got := have[pg]; i == page-1 || got && i < page-1 {
			continue
		}
		h, err := saidHeader(items, table, n, pg)
		if err != nil {
			return err
		}
		if strings.Contains(held, h) {
			return fmt.Errorf("free: the reply holds the line %q, the heading of checker %d page %s, which would be read as that page's reply; reword that line and say it again", strings.TrimSpace(h), n, pg)
		}
	}
	return nil
}

var replyHead = regexp.MustCompile(`(?m)^### reply \d+$`)

// replyProblem is said's guard on their words: a `### reply <n>` line in them would forge reply boundaries (N2 review F1);
// read on the model view, because a redacted print folds a CR and drops U+200E.
func replyProblem(body string) error {
	if replyHead.MatchString(local.ModelView(body)) {
		return errors.New("free: a line of your words reads `### reply <n>`, the answer file's separator; reword that line and say it again")
	}
	return nil
}

// writeReply is the one writer of questions/<n>.answer.md: every reply in order as "### reply k" and their words, the whole
// file by temporary file and rename, no lock and no state row (ruling 3). Two replies in one instant: the later rename wins,
// and the person's session is the one writer, so it can only be their own second word.
// before runs once the file is known to fit, ahead of the write.
func writeReply(s local.Store, rec Record, n int, reply string, before func() error) error {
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
	if err = before(); err != nil {
		return err
	}
	return s.Write(rec.name+"/"+name, []byte(text))
}
