package audit

import "context"

// Log writes an event in the transaction in ctx, if there is one, so that a change and its record are
// stored together. The audit context implements it.
type Log interface {
	Record(ctx context.Context, event Event) error
}

// Recorder writes the audit records of an aggregate's events. A repository that stores the aggregate
// holds one and records in the transaction of the change; archtest knows from it which changes are
// recorded.
type Recorder[E any] struct {
	log     Log
	eventOf func(E) (Event, error)
}

// NewRecorder takes the context's own translation, which fails for an event it does not know: the
// change is then not stored either.
func NewRecorder[E any](log Log, eventOf func(E) (Event, error)) Recorder[E] {
	return Recorder[E]{log: log, eventOf: eventOf}
}

func (r Recorder[E]) Record(ctx context.Context, events ...E) error {
	for _, event := range events {
		record, err := r.eventOf(event)
		if err != nil {
			return err
		}
		if err := r.log.Record(ctx, record); err != nil {
			return err
		}
	}
	return nil
}
