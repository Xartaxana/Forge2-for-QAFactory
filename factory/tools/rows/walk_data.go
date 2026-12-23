// card: C3-2, C3-1, A1

package rows

import "fmt"

// findings gathers the broken links the load path finds; the package walk test adds its own to it.
type findings struct {
	Findings []string
}

func (w *findings) miss(format string, args ...any) {
	w.Findings = append(w.Findings, fmt.Sprintf(format, args...))
}
