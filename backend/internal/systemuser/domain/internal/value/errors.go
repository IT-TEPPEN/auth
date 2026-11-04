package value

type Kind string

const (
	KindRequired      Kind = "required"
	KindTooShort      Kind = "too_short"
	KindTooLong       Kind = "too_long"
	KindInvalidChoice Kind = "invalid_choice"
	KindNotPositive   Kind = "not_positive"
	KindTooLarge      Kind = "too_large"
)

// ValidationError is an invalid input value. Field is the request field's name; Limit is the minimum
// or maximum length for KindTooShort and KindTooLong.
type ValidationError struct {
	Field string
	Kind  Kind
	Limit int
}

func (e *ValidationError) Error() string { return e.Field + ": " + string(e.Kind) }
