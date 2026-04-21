package clock

import "time"

// Clock defines the interface for time-related operations.
type Clock interface {
	Now() time.Time
}
