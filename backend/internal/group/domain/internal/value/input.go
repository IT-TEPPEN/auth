package value

// GroupInput is a group as the person who makes it enters it.
type GroupInput struct {
	Name        string
	Description string
}

// GroupValues are the checked values of a GroupInput.
type GroupValues struct {
	Name        GroupName
	Description Description
}

// ValidateGroup checks every field and returns all violations at once, named after the request's
// fields.
func ValidateGroup(in GroupInput) (GroupValues, error) {
	var v Violations
	var out GroupValues
	var err error
	out.Name, err = NewGroupName(in.Name)
	v.Add("name", err)
	out.Description, err = NewDescription(in.Description)
	v.Add("description", err)
	if err := v.Err(); err != nil {
		return GroupValues{}, err
	}
	return out, nil
}

// GroupChangeInput holds the fields to change; nil leaves a field as it is.
type GroupChangeInput struct {
	Name        *string
	Description *string
}

// GroupChange is a checked GroupChangeInput.
type GroupChange struct {
	Name        *GroupName
	Description *Description
}

func ValidateGroupChange(in GroupChangeInput) (GroupChange, error) {
	var v Violations
	var out GroupChange
	if in.Name != nil {
		name, err := NewGroupName(*in.Name)
		v.Add("name", err)
		out.Name = &name
	}
	if in.Description != nil {
		description, err := NewDescription(*in.Description)
		v.Add("description", err)
		out.Description = &description
	}
	if err := v.Err(); err != nil {
		return GroupChange{}, err
	}
	return out, nil
}
