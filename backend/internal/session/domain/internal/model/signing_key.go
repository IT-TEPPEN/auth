package model

import (
	"errors"
	"slices"
	"time"

	"github.com/IT-TEPPEN/auth/internal/session/domain/internal/value"
)

// SigningKey is a standard-format signing key: its public half and its schedule (ADR-021 §3). The
// private half never enters the domain; infra keeps it sealed.
//
// Its state follows from the schedule and the time, so time alone moves a key along and no job
// has to rewrite it.
type SigningKey struct {
	id           value.KeyID
	purpose      value.KeyPurpose
	public       value.SigningPublicKey
	publishedAt  time.Time
	signingFrom  time.Time
	signingUntil time.Time
	revokedAt    time.Time // zero unless revoked
}

var ErrInvalidSigningKey = errors.New("署名の鍵が正しくありません")

// RestoreSigningKey rebuilds a stored key. Only infra and domain may call it (ADR-007).
func RestoreSigningKey(id value.KeyID, purpose value.KeyPurpose, public value.SigningPublicKey,
	publishedAt, signingFrom, signingUntil, revokedAt time.Time) (SigningKey, error) {
	k := SigningKey{
		id: id, purpose: purpose, public: public,
		publishedAt: publishedAt.UTC(), signingFrom: signingFrom.UTC(), signingUntil: signingUntil.UTC(),
	}
	if !revokedAt.IsZero() {
		k.revokedAt = revokedAt.UTC()
	}
	if id.IsZero() || purpose.IsZero() || public.IsZero() || publishedAt.IsZero() ||
		signingFrom.Before(publishedAt) || signingUntil.Before(signingFrom) {
		return SigningKey{}, ErrInvalidSigningKey
	}
	return k, nil
}

func (k SigningKey) ID() value.KeyID                   { return k.id }
func (k SigningKey) Purpose() value.KeyPurpose         { return k.purpose }
func (k SigningKey) PublicKey() value.SigningPublicKey { return k.public }
func (k SigningKey) PublishedAt() time.Time            { return k.publishedAt }
func (k SigningKey) SigningFrom() time.Time            { return k.signingFrom }
func (k SigningKey) SigningUntil() time.Time           { return k.signingUntil }

// RevokedAt reports false unless the key was revoked.
func (k SigningKey) RevokedAt() (time.Time, bool) { return k.revokedAt, !k.revokedAt.IsZero() }

// RetiresAt is when the key stops verifying: tokens it signed have all expired by then.
func (k SigningKey) RetiresAt() time.Time { return k.signingUntil.Add(k.purpose.VerifyWindow()) }

func (k SigningKey) State(now time.Time) value.KeyState {
	switch {
	case !k.revokedAt.IsZero():
		return value.KeyRevoked
	case now.Before(k.signingFrom):
		return value.KeyNext
	case now.Before(k.signingUntil):
		return value.KeySigning
	case now.Before(k.RetiresAt()):
		return value.KeyVerifyOnly
	default:
		return value.KeyRetired
	}
}

// IsPublished reports whether the key is in the JWKS and verifies tokens. A next key verifies too:
// after a revocation it signs at once, while other servers may still see it as next for up to a
// minute.
func (k SigningKey) IsPublished(now time.Time) bool {
	s := k.State(now)
	return s == value.KeyNext || s == value.KeySigning || s == value.KeyVerifyOnly
}

// NeedsPrivateKey reports whether the private half must be kept: only a key that signs or will.
func (k SigningKey) NeedsPrivateKey(now time.Time) bool {
	s := k.State(now)
	return s == value.KeyNext || s == value.KeySigning
}

// KeyRing holds the keys of one purpose and keeps their schedules in order:
//   - exactly one key signs at any time: a key stops signing when the next one starts;
//   - one next key waits, published at least KeyPublishLead before it signs.
type KeyRing struct {
	purpose value.KeyPurpose
	keys    []SigningKey
	events  []Event
}

var (
	ErrInvalidKeyRing    = errors.New("署名の鍵の束が正しくありません")
	ErrUnknownSigningKey = errors.New("署名の鍵が見つかりません")
	ErrKeyNotRevocable   = errors.New("この署名の鍵は、もう使われていないので失効させられません")
	ErrNoNextKey         = errors.New("次の署名の鍵がありません")
	ErrKeyRingFull       = errors.New("署名の鍵は足りています")
)

// RestoreKeyRing rebuilds a stored ring. Only infra and domain may call it (ADR-007).
func RestoreKeyRing(purpose value.KeyPurpose, keys []SigningKey) (KeyRing, error) {
	if purpose.IsZero() {
		return KeyRing{}, ErrInvalidKeyRing
	}
	seen := map[value.KeyID]bool{}
	for _, k := range keys {
		if k.purpose != purpose || seen[k.id] {
			return KeyRing{}, ErrInvalidKeyRing
		}
		seen[k.id] = true
	}
	return KeyRing{purpose: purpose, keys: slices.Clone(keys)}, nil
}

func (r KeyRing) ID() value.KeyPurpose { return r.purpose }

// Events are the changes made since the ring was restored.
func (r KeyRing) Events() []Event { return slices.Clone(r.events) }

// Keys returns every key, retired and revoked included, oldest first.
func (r KeyRing) Keys() []SigningKey {
	keys := slices.Clone(r.keys)
	slices.SortStableFunc(keys, func(a, b SigningKey) int { return a.publishedAt.Compare(b.publishedAt) })
	return keys
}

func (r KeyRing) find(state value.KeyState, now time.Time) (int, bool) {
	for i, k := range r.keys {
		if k.State(now) == state {
			return i, true
		}
	}
	return -1, false
}

// Signing is the key to sign with now.
func (r KeyRing) Signing(now time.Time) (SigningKey, bool) {
	i, ok := r.find(value.KeySigning, now)
	if !ok {
		return SigningKey{}, false
	}
	return r.keys[i], true
}

func (r KeyRing) Next(now time.Time) (SigningKey, bool) {
	i, ok := r.find(value.KeyNext, now)
	if !ok {
		return SigningKey{}, false
	}
	return r.keys[i], true
}

// Published are the keys in the JWKS, which also verify tokens.
func (r KeyRing) Published(now time.Time) []SigningKey {
	var keys []SigningKey
	for _, k := range r.Keys() {
		if k.IsPublished(now) {
			keys = append(keys, k)
		}
	}
	return keys
}

// Verifier is the key that verifies tokens with kid, if any.
func (r KeyRing) Verifier(kid value.KeyID, now time.Time) (SigningKey, bool) {
	for _, k := range r.keys {
		if k.id == kid && k.IsPublished(now) {
			return k, true
		}
	}
	return SigningKey{}, false
}

// NeedsKey reports whether AddKey must be called: no key signs, or no next key waits.
func (r KeyRing) NeedsKey(now time.Time) bool {
	_, signing := r.find(value.KeySigning, now)
	_, next := r.find(value.KeyNext, now)
	return !signing || !next
}

// AddKey adds a new key where one is missing. With no signing key (the first key, or after
// every key was revoked), it signs at once: no receiver can have tokens from a key that does not
// exist yet. Otherwise it becomes the next key, signing when the current one ends, but never
// sooner than KeyPublishLead from now; the current key signs until then.
func (r *KeyRing) AddKey(id value.KeyID, public value.SigningPublicKey, now time.Time) (SigningKey, error) {
	now = now.UTC().Truncate(time.Second)
	for _, k := range r.keys {
		if k.id == id {
			return SigningKey{}, ErrInvalidSigningKey
		}
	}
	signing, hasSigning := r.find(value.KeySigning, now)
	next, hasNext := r.find(value.KeyNext, now)
	if !hasSigning && hasNext {
		// Only a next key is left (e.g. the server was down past the end of the signing key and
		// its successor was revoked): it signs now rather than overlap with the new key.
		r.promote(next, now)
		signing, hasSigning, hasNext = next, true, false
	}
	var from time.Time
	switch {
	case !hasSigning:
		from = now
	case !hasNext:
		from = r.keys[signing].signingUntil
		if earliest := now.Add(value.KeyPublishLead); from.Before(earliest) {
			from = earliest
			r.keys[signing].signingUntil = earliest
		}
	default:
		return SigningKey{}, ErrKeyRingFull
	}
	k, err := RestoreSigningKey(id, r.purpose, public, now, from, from.Add(value.KeySigningPeriod), time.Time{})
	if err != nil {
		return SigningKey{}, err
	}
	r.keys = append(r.keys, k)
	r.events = append(r.events, SigningKeyCreated{Key: k})
	return k, nil
}

// Revoke stops a key at once: it no longer verifies and leaves the JWKS. If it was signing, the
// next key signs from now on, so that signing does not stop; call AddKey afterwards for a new next
// key (NeedsKey). by is the administrator who revoked it.
func (r *KeyRing) Revoke(by value.AccountID, id value.KeyID, now time.Time) (SigningKey, error) {
	now = now.UTC().Truncate(time.Second)
	i := slices.IndexFunc(r.keys, func(k SigningKey) bool { return k.id == id })
	if i < 0 {
		return SigningKey{}, ErrUnknownSigningKey
	}
	state := r.keys[i].State(now)
	if !r.keys[i].IsPublished(now) {
		return SigningKey{}, ErrKeyNotRevocable
	}
	r.keys[i].revokedAt = now
	event := SigningKeyRevoked{By: by, Key: r.keys[i], Before: state}
	if state == value.KeySigning {
		if next, ok := r.find(value.KeyNext, now); ok {
			r.promote(next, now)
			promoted := r.keys[next]
			event.Promoted = &promoted
		}
	}
	r.events = append(r.events, event)
	return r.keys[i], nil
}

// Rotate makes the next key sign now, before its time, and the current key verify only. The next
// key may have been published for less than KeyPublishLead; it is the administrator's choice (by).
// Call AddKey afterwards for a new next key (NeedsKey).
func (r *KeyRing) Rotate(by value.AccountID, now time.Time) error {
	now = now.UTC().Truncate(time.Second)
	next, ok := r.find(value.KeyNext, now)
	if !ok {
		return ErrNoNextKey
	}
	event := SigningKeysRotated{By: by}
	if signing, ok := r.find(value.KeySigning, now); ok {
		r.keys[signing].signingUntil = now
		previous := r.keys[signing]
		event.Previous = &previous
	}
	r.promote(next, now)
	event.Signing = r.keys[next]
	r.events = append(r.events, event)
	return nil
}

func (r *KeyRing) promote(i int, now time.Time) {
	r.keys[i].signingFrom = now
	r.keys[i].signingUntil = now.Add(value.KeySigningPeriod)
}
