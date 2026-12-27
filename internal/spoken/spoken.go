// Package spoken recognizes the few things that are said to yap-man itself.
package spoken

import "regexp"

// stop matches what someone says to stop the agent, and nothing else.
var stop = regexp.MustCompile(`(?i)^\W*(stop|stop it|stop that|cancel|cancel that|abort)\W*$`)

// IsStop reports whether text only asks to stop.
func IsStop(text string) bool {
	return stop.MatchString(text)
}
