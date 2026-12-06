package audit

import "testing"

func TestValidate(t *testing.T) {
	ok := Event{Actor: UserActor(7), Action: "auth:sign_in", Target: &Target{Type: "users", ID: "7"}, Result: Success}
	if err := ok.Validate(); err != nil {
		t.Errorf("valid event: %v", err)
	}
	failure := Event{Actor: AnonymousActor, Action: "auth:sign_in", Result: Failure, Reason: "email_not_found"}
	if err := failure.Validate(); err != nil {
		t.Errorf("valid failure: %v", err)
	}

	bad := map[string]func(e *Event){
		"user without ID":     func(e *Event) { e.Actor = Actor{Type: User} },
		"anonymous with ID":   func(e *Event) { e.Actor = Actor{Type: Anonymous, ID: "1"} },
		"unknown actor":       func(e *Event) { e.Actor = Actor{Type: "robot", ID: "1"} },
		"dotted action":       func(e *Event) { e.Action = "user.sign_in" },
		"action without verb": func(e *Event) { e.Action = "auth:" },
		"target without ID":   func(e *Event) { e.Target = &Target{Type: "users"} },
		"success with reason": func(e *Event) { e.Reason = "x" },
		"failure no reason":   func(e *Event) { e.Result = Failure },
		"reason not a code":   func(e *Event) { e.Result, e.Reason = Denied, "Not allowed" },
		"unknown result":      func(e *Event) { e.Result = "ok" },
	}
	for name, change := range bad {
		e := ok
		change(&e)
		if e.Validate() == nil {
			t.Errorf("%s: no error", name)
		}
	}
}
