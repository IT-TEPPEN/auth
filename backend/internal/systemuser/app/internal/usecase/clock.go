package usecase

import "time"

// microsecondNow is the default clock. PostgreSQL keeps microseconds; truncating keeps responses
// equal to what is read back later.
func microsecondNow() time.Time { return time.Now().Truncate(time.Microsecond) }
