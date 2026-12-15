// card: C4-5, C4-13

package local

import "os"

// InLaunch detects a caller carrying any of the launch fields. It is not
// authentication: a clean environment still needs the operator copy checks.
func InLaunch() bool {
	_, ticket := os.LookupEnv("FACTORY_STORY")
	return ticket || LaunchField() != ""
}

// LaunchField excludes FACTORY_STORY, which can name a free request ticket.
// A present but empty launch field is still a launch marker.
func LaunchField() string {
	for _, key := range []string{"FACTORY_KIND", "FACTORY_STAGE", "FACTORY_GROUP", "FACTORY_AGENT", "FACTORY_ATTEMPT"} {
		if _, ok := os.LookupEnv(key); ok {
			return key
		}
	}
	return ""
}
