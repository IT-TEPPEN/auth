package model

import "github.com/IT-TEPPEN/auth/internal/group/domain/internal/value"

// Event is a change to a group. A change that leaves everything as it was makes no event.
type Event interface{ groupEvent() }

// GroupCreated: a person made a group and became its manager.
type GroupCreated struct {
	By    value.AccountID
	Group value.GroupID
	Name  value.GroupName
}

// GroupChanged: a manager or an administrator changed the name or the description.
type GroupChanged struct {
	By                                  value.AccountID
	Group                               value.GroupID
	NameBefore, NameAfter               value.GroupName
	DescriptionBefore, DescriptionAfter value.Description
}

// GroupDeleted: a manager or an administrator deleted the group.
type GroupDeleted struct {
	By    value.AccountID
	Group value.GroupID
	Name  value.GroupName
}

// MemberAdded, MemberRemoved, ManagerAdded and ManagerRemoved: a manager or an administrator
// changed who is in the group or who manages it.
type MemberAdded struct {
	By, Account value.AccountID
	Group       value.GroupID
}

type MemberRemoved struct {
	By, Account value.AccountID
	Group       value.GroupID
}

type ManagerAdded struct {
	By, Account value.AccountID
	Group       value.GroupID
}

type ManagerRemoved struct {
	By, Account value.AccountID
	Group       value.GroupID
}

// SystemUserAdded and SystemUserRemoved: a manager or an administrator put a system user in the
// group or took it out.
type SystemUserAdded struct {
	By         value.AccountID
	Group      value.GroupID
	SystemUser value.SystemUserID
}

type SystemUserRemoved struct {
	By         value.AccountID
	Group      value.GroupID
	SystemUser value.SystemUserID
}

func (GroupCreated) groupEvent()      {}
func (GroupChanged) groupEvent()      {}
func (GroupDeleted) groupEvent()      {}
func (MemberAdded) groupEvent()       {}
func (MemberRemoved) groupEvent()     {}
func (ManagerAdded) groupEvent()      {}
func (ManagerRemoved) groupEvent()    {}
func (SystemUserAdded) groupEvent()   {}
func (SystemUserRemoved) groupEvent() {}
