// card: C1-9
package control

import "os"

// Blank assigns an error to the blank identifier: only errcheck -blank names this file.
func Blank() {
	_ = os.Remove("gocontrol-absent")
}
