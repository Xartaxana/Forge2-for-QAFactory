// card: C4-5, C4-13

package local

import "os"

// InLaunch detects a caller carrying any of the launch fields. It is not
// authentication: a clean environment still needs the operator copy checks.
func InLaunch() bool {
	for _, key := range []string{"FACTORY_KIND", "FACTORY_STAGE", "FACTORY_GROUP", "FACTORY_STORY", "FACTORY_AGENT", "FACTORY_ATTEMPT"} {
		if _, ok := os.LookupEnv(key); ok {
			return true
		}
	}
	return false
}
