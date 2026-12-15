// card: C3-1, A27

// Package record owns the durable record/1 reader and writer. Rows grant no rights.
package record

import (
	"strings"

	"factory/tools/local"
)

// Validate the text without changing its bytes. This package does not scan
// secrets. Replay takes synthetic data only.
func present(s string) bool {
	return strings.TrimSpace(s) != "" && (local.Store{}).Check(s) == nil
}
