package model

import (
	"time"

	"github.com/IT-TEPPEN/auth/internal/account/domain/internal/value"
)

// AccountSnapshot is the persisted form of an Account.
type AccountSnapshot struct {
	ID            int64
	Email         string
	EmailVerified bool
	PasswordHash  string
	IsAdmin       bool
	Locked        bool
	LockedAt      *time.Time
	DeactivatedAt *time.Time
	DeletedAt     *time.Time
	Profile       *ProfileSnapshot
	// VerificationCode is stored apart from the account's row.
	VerificationCode *VerificationCodeSnapshot
}

type VerificationCodeSnapshot struct {
	Code        string
	FailedCount int
	ExpiresAt   time.Time
}

type ProfileSnapshot struct {
	EmployeeNum    string
	LastName       string
	FirstName      string
	PhsNumber      *string
	OrganizationID *int64
}

func (a *Account) Snapshot() AccountSnapshot {
	s := AccountSnapshot{
		ID: a.id.Int64(), Email: a.credential.email.String(), EmailVerified: a.credential.emailVerified,
		PasswordHash: a.credential.passwordHash.Reveal(), IsAdmin: a.admin,
		Locked: a.lock.locked, LockedAt: a.lock.lockedAt, DeactivatedAt: a.activity.deactivatedAt,
		DeletedAt: a.activity.deletedAt,
	}
	if p := a.profile; p != nil {
		ps := ProfileSnapshot{
			EmployeeNum: p.EmployeeNum().String(), LastName: p.LastName().String(), FirstName: p.FirstName().String(),
		}
		if org := p.OrganizationID(); org != nil {
			v := org.Int64()
			ps.OrganizationID = &v
		}
		if phs := p.PhsNumber(); phs != nil {
			v := phs.String()
			ps.PhsNumber = &v
		}
		s.Profile = &ps
	}
	if c := a.verificationCode; c != nil {
		s.VerificationCode = &VerificationCodeSnapshot{Code: c.Code().Reveal(), FailedCount: c.FailedCount(), ExpiresAt: c.ExpiresAt()}
	}
	return s
}

// Restore... skips validation; only this context's domain and infra may call it (checked by archtest).
func RestoreAccount(s AccountSnapshot) *Account {
	a := &Account{
		id: value.RestoreID(s.ID),
		credential: credential{
			email: value.RestoreEmail(s.Email), passwordHash: value.RestorePasswordHash(s.PasswordHash), emailVerified: s.EmailVerified,
		},
		lock:     lockState{locked: s.Locked, lockedAt: s.LockedAt},
		activity: activity{deactivatedAt: s.DeactivatedAt, deletedAt: s.DeletedAt},
		admin:    s.IsAdmin,
	}
	if ps := s.Profile; ps != nil {
		a.profile = value.RestoreProfile(ps.EmployeeNum, ps.LastName, ps.FirstName, ps.PhsNumber, ps.OrganizationID)
	}
	if cs := s.VerificationCode; cs != nil {
		a.verificationCode = RestoreVerificationCode(a.id, value.RestoreSixDigitCode(cs.Code), cs.FailedCount, cs.ExpiresAt)
	}
	return a
}
