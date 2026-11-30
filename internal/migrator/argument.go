package migrator

import "strings"

// Argument is a single MongoDB command argument. Arguments may be nested via
// SubArgs, which is useful for commands such as grantRolesToUser.
type Argument struct {
	Key     string     `json:"key"`
	Value   any        `json:"value,omitempty"`
	SubArgs []Argument `json:"values,omitempty"`
}

// ReplaceTemplatedStrings replaces template with value in all string values
// recursively.
func (a *Argument) ReplaceTemplatedStrings(template, value string) {
	strValue, ok := a.Value.(string)
	if ok {
		newValue := strings.ReplaceAll(strValue, template, value)
		if newValue != strValue {
			a.Value = newValue
		}
	}

	for i := 0; i < len(a.SubArgs); i++ {
		a.SubArgs[i].ReplaceTemplatedStrings(template, value)
	}
}
