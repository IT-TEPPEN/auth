package model

import (
	"time"

	"github.com/IT-TEPPEN/auth/internal/account/domain/internal/value"
)

// AccountSnapshot は、アカウントを保存・復元するための値（リポジトリ用）。
type AccountSnapshot struct {
	ID            int64
	Email         string
	EmailVerified bool
	PasswordHash  string
	IsAdmin       bool
	Locked        bool
	LockedAt      *time.Time
	Profile       *ProfileSnapshot
}

// ProfileSnapshot は、ユーザー情報を保存・復元するための値（リポジトリ用）。
type ProfileSnapshot struct {
	EmployeeNum    string
	LastName       string
	FirstName      string
	PhsNumber      *string
	OrganizationID *int64
}

// Snapshot は、保存するための値を返す。
func (a *Account) Snapshot() AccountSnapshot {
	s := AccountSnapshot{
		ID: a.id.Int64(), Email: a.credential.email.String(), EmailVerified: a.credential.emailVerified,
		PasswordHash: a.credential.passwordHash.String(), IsAdmin: a.admin,
		Locked: a.lock.locked, LockedAt: a.lock.lockedAt,
	}
	if p := a.profile; p != nil {
		ps := ProfileSnapshot{
			EmployeeNum: p.employeeNum.String(), LastName: p.lastName.String(), FirstName: p.firstName.String(),
		}
		if p.organizationID != nil {
			v := p.organizationID.Int64()
			ps.OrganizationID = &v
		}
		if p.phsNumber != nil {
			v := p.phsNumber.String()
			ps.PhsNumber = &v
		}
		s.Profile = &ps
	}
	return s
}

// RestoreAccount は、保存済みの値からアカウントを作り直す。値は確かめない。
// 呼んでよいのは、このコンテキストの domain と infra だけ（archtest で確かめる）。
func RestoreAccount(s AccountSnapshot) *Account {
	a := &Account{
		id: value.RestoreID(s.ID),
		credential: credential{
			email: value.RestoreEmail(s.Email), passwordHash: value.RestorePasswordHash(s.PasswordHash), emailVerified: s.EmailVerified,
		},
		lock:  lockState{locked: s.Locked, lockedAt: s.LockedAt},
		admin: s.IsAdmin,
	}
	if ps := s.Profile; ps != nil {
		p := &Profile{
			employeeNum: value.RestoreEmployeeNum(ps.EmployeeNum),
			lastName:    value.RestorePersonName(ps.LastName),
			firstName:   value.RestorePersonName(ps.FirstName),
		}
		if ps.OrganizationID != nil {
			org := value.RestoreOrganizationID(*ps.OrganizationID)
			p.organizationID = &org
		}
		if ps.PhsNumber != nil {
			phs := value.RestorePhsNumber(*ps.PhsNumber)
			p.phsNumber = &phs
		}
		a.profile = p
	}
	return a
}
