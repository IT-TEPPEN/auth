package value

import "time"

// TakenOutMaxAge is how long a system may keep a secret it took out (ADR-016 §8): a new version
// reaches it within this long, and the master key is not asked at every use.
const TakenOutMaxAge = 5 * time.Minute
