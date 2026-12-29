package teppenauth

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
)

// Refusal is the error of a request that may not go on.
type Refusal struct {
	Status  int
	Message string
	// The WWW-Authenticate header, if any.
	challenge string
}

func (r *Refusal) Error() string { return r.Message }

// errSignInFirst: signing in would let the person in.
var errSignInFirst = &Refusal{http.StatusUnauthorized, "サインインしていません。", ""}

func refuse(w http.ResponseWriter, err error) {
	var refusal *Refusal
	if !errors.As(err, &refusal) {
		slog.Error("teppen-auth: a request cannot be answered", "error", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	if refusal.challenge != "" {
		w.Header().Set("WWW-Authenticate", refusal.challenge)
	}
	writeJSON(w, refusal.Status, map[string]string{"detail": refusal.Message})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value) // the browser has gone
}
