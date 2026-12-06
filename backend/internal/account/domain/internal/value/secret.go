package value

import "log/slog"

// Values that let someone act as a user or a system (passwords, codes, tokens, keys) and password
// hashes never appear in logs, error messages or JSON (ADR-012): printing, encoding or logging one
// gives this. Reveal returns the value where it is really needed (hashing, comparing, sending it to
// its owner).
const redacted = "[REDACTED]"

var redactedJSON = []byte(`"` + redacted + `"`)

func (t TokenSecret) String() string               { return redacted }
func (t TokenSecret) GoString() string             { return redacted }
func (t TokenSecret) LogValue() slog.Value         { return slog.StringValue(redacted) }
func (t TokenSecret) MarshalJSON() ([]byte, error) { return redactedJSON, nil }

func (s SixDigitCode) String() string               { return redacted }
func (s SixDigitCode) GoString() string             { return redacted }
func (s SixDigitCode) LogValue() slog.Value         { return slog.StringValue(redacted) }
func (s SixDigitCode) MarshalJSON() ([]byte, error) { return redactedJSON, nil }

func (p Password) String() string               { return redacted }
func (p Password) GoString() string             { return redacted }
func (p Password) LogValue() slog.Value         { return slog.StringValue(redacted) }
func (p Password) MarshalJSON() ([]byte, error) { return redactedJSON, nil }

func (p PasswordHash) String() string               { return redacted }
func (p PasswordHash) GoString() string             { return redacted }
func (p PasswordHash) LogValue() slog.Value         { return slog.StringValue(redacted) }
func (p PasswordHash) MarshalJSON() ([]byte, error) { return redactedJSON, nil }
