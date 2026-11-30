package migrator

import (
	"fmt"
	"testing"
)

func TestArgument_ReplaceTemplatedStrings(t *testing.T) {
	type fields struct {
		Key     string
		Value   any
		SubArgs []Argument
	}

	type args struct {
		template string
		value    string
	}

	tests := []struct {
		name   string
		fields fields
		args   args
	}{
		{"01", fields{"someKey", nil, nil}, args{"$adminUser", "name"}},
		{"02", fields{"someKey", true, nil}, args{"$adminUser", "name"}},
		{"03", fields{"someKey", "$adminUser", nil}, args{"$adminUser", "name"}},
		{"04", fields{"someKey", true, []Argument{
			{Key: "subKey", Value: "someValue"},
			{Key: "user", Value: "$adminUser"},
		}}, args{"$adminUser", "name"}},
		{"05", fields{"someKey", true, []Argument{
			{Key: "user", Value: "$adminUser"},
			{Key: "subKey", SubArgs: []Argument{
				{Key: "subKey1", Value: "someValue1"},
				{Key: "user1", Value: "$adminUser"},
			}},
		}}, args{"$adminUser", "name"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := &Argument{
				Key:     tt.fields.Key,
				Value:   tt.fields.Value,
				SubArgs: tt.fields.SubArgs,
			}

			a.ReplaceTemplatedStrings(tt.args.template, tt.args.value)

			fmt.Printf("%s: %+v\n", tt.name, a)
		})
	}
}
