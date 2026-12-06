package value

import "log/slog"

// Values that let someone act as a user or a system (passwords, codes, tokens, keys) and password
// hashes never appear in logs, error messages or JSON (ADR-012): printing, encoding or logging one
// gives this. Reveal returns the value where it is really needed (hashing, comparing, sending it to
// its owner).
const redacted = "[REDACTED]"

var redactedJSON = []byte(`"` + redacted + `"`)

func (a AccessKeySecret) String() string               { return redacted }
func (a AccessKeySecret) GoString() string             { return redacted }
func (a AccessKeySecret) LogValue() slog.Value         { return slog.StringValue(redacted) }
func (a AccessKeySecret) MarshalJSON() ([]byte, error) { return redactedJSON, nil }
