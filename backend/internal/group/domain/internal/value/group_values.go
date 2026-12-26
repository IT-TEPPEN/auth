package value

// GroupValues are the checked values of a group as the person who makes it enters it.
type GroupValues struct {
	Name        GroupName
	Description Description
}

// GroupChange holds the checked fields to change; nil leaves a field as it is.
type GroupChange struct {
	Name        *GroupName
	Description *Description
}
