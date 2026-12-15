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

func (GroupCreated) groupEvent() {}
func (GroupChanged) groupEvent() {}
func (GroupDeleted) groupEvent() {}
