// card: L-623IMT

package free

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
)

// modeWords are the modes of a run. The record schema of the story flow (branch w/story-flow) lists the same words in its
// header `mode`; the free request reads no file of that flow, so it keeps its own list.
var modeWords = []string{"live", "comparison", "night"}

// modeWord is the one reading of a run's mode (C-4, N7): FACTORY_MODE (the one carrier both roads share, set by the arm),
// else live.
func modeWord() (string, error) {
	word := cmp.Or(os.Getenv("FACTORY_MODE"), "live")
	if !slices.Contains(modeWords, word) {
		return "", fmt.Errorf("mode %q is not one of %s; set FACTORY_MODE to one of them", word, strings.Join(modeWords, ", "))
	}
	return word, nil
}
