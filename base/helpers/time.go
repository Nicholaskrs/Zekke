package helpers

import (
	"time"
)

// TimeNow returns the current time in UTC. Timestamps are stored as instants;
// convert to a user's timezone only when presenting them.
func TimeNow() time.Time {
	return time.Now().UTC()
}
