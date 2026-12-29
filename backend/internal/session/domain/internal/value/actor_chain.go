package value

import (
	"errors"
	"strings"
)

var (
	ErrInvalidActorChain = errors.New("代わりに呼んでいるアプリ（act）が正しくありません")
	ErrTooManyActors     = errors.New("アプリが、続けて呼びすぎています")
)

// MaxActors bounds how far one request of a person goes from app to app, which could call each other
// in a circle.
const MaxActors = 5

// ActorChain is who calls for the person (act, RFC 8693 §4.1): the app that calls now, then the app
// that called it, back to the app the person signed in to. It is empty when that app calls itself.
type ActorChain struct{ joined string }

func NewActorChain(clients ...ClientID) (ActorChain, error) {
	switch {
	case len(clients) == 1:
		return ActorChain{}, ErrInvalidActorChain
	case len(clients) > MaxActors:
		return ActorChain{}, ErrTooManyActors
	}
	ids := make([]string, len(clients))
	for i, c := range clients {
		if c.IsZero() {
			return ActorChain{}, ErrInvalidActorChain
		}
		ids[i] = c.value
	}
	return ActorChain{joined: strings.Join(ids, " ")}, nil // a client_id has no spaces
}

func (a ActorChain) Clients() []ClientID {
	ids := strings.Fields(a.joined)
	clients := make([]ClientID, len(ids))
	for i, id := range ids {
		clients[i] = ClientID{value: id}
	}
	return clients
}

func (a ActorChain) IsEmpty() bool { return a.joined == "" }
