package clock

import "time"

// Clock gives the current time, always in UTC.
type Clock interface {
	Now() time.Time
}
