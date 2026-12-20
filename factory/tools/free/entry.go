// card: L-490LOQ (node N3 of the entry command spec)

package free

import (
	"cmp"
	"fmt"
	"strconv"
	"strings"
	"time"

	"factory/tools/journal"
	"factory/tools/local"
)

// maxOpenLines caps the "still open" lines `start` prints; the rest is one count line (spec N3).
const maxOpenLines = 3

// openOthers reads every other request of the project, newest first, before this one is recorded (W-627LOQ, n7-5e: a
// second command while a request is open must not put two workers on one stand). A request running on `launched` with a
// fresh beat, or waiting for the person's answer, refuses with the door that ends or follows it; what the code cannot read (no state
// row, an unknown road, unreadable rows) never blocks: it is said and the request starts. The caller holds `free-start`.
func openOthers(s local.Store, m *maker) (said string, err error) {
	ids, err := journal.Requests(s)
	if err != nil {
		return "", err
	}
	var lines []string
	for _, id := range ids {
		line, refuse := otherState(s, m, id)
		if refuse != nil {
			return "", refuse
		}
		if line != "" {
			lines = append(lines, line)
		}
	}
	for i, line := range lines {
		if i == maxOpenLines {
			said += fmt.Sprintf("%d more open requests: `factory journal tickets`\n", len(lines)-i)
			break
		}
		said += line
	}
	return said, m.err
}

// otherState is the one decision for another request: a refusal (its door named), a line saying it is still open, or neither.
func otherState(s local.Store, m *maker, id string) (line string, refuse error) {
	open := func(why string) string {
		return m.part("part_open_request", "", map[string]string{"id": id, "state": why})
	}
	rec, err := place(s, id)
	if err != nil {
		return open("could not be read"), nil
	}
	rs, err := readRows(s, rec)
	if err != nil {
		return open("could not be read"), nil
	}
	state, road := lastState(rs), lastRoad(rs)
	switch {
	case len(rs) == 0, requestEnded(state): // a cut before Open, or an ended request
		return "", nil
	case state == "running" && road == "launched" && !Stale(rs, time.Now()):
		door := strings.TrimSuffix(watchDoor(m, id), "\n")
		return "", cmp.Or(m.err, fmt.Errorf("free: request %s is running on this stand; %s; or stop it: `factory free resume --task %s --choice stop`", id, door, id))
	case state == "waiting":
		door := "factory free " + continueDoor(rs, "run") + " --task " + id // answers in: the door `ask` prints
		if nums, err := waitingOpen(s, rec, rs); err == nil && len(nums) > 0 {
			door = "factory free said --task " + id + " --question " + strconv.Itoa(nums[0])
		}
		return "", fmt.Errorf("free: request %s waits for the person's answer: `%s`, or end it: `factory free resume --task %s --choice stop`", id, door, id)
	}
	return open(cmp.Or(state, road, "no state row")), nil
}
