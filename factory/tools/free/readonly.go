// card: L-589NRG

package free

import (
	"fmt"
	"io"

	"factory/tools/local"
	"factory/tools/stop"
)

// stoppedStatus stands above the print of `free status` under a stop: the ways on printed below it are not taken before the lift.
const stoppedStatus = "Below is where the work stood. Until the person lifts the stop, start or go on with no step named there; of the commands named there only factory free status works."

// ReadOnly says these arguments only read, so they run while the factory is stopped; a verb added later does not.
func ReadOnly(args []string) bool { return len(args) > 0 && args[0] == "status" }

func sayStopped(s local.Store, out io.Writer) error {
	line, stands := stop.Standing(s.Work)
	if !stands {
		return nil
	}
	_, err := fmt.Fprintf(out, "%s\n%s\n", line, stoppedStatus)
	return err
}
