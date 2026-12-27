package sheriff

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMarshalSharedOptions(t *testing.T) {
	type Details struct {
		Name string
	}
	type Profile struct {
		Details `groups:"public"`
	}
	options := &Options{Groups: []string{"public"}}
	details := Details{Name: "example"}

	// Only the embedded Name inherits the public group.
	for _, tc := range []struct {
		name string
		data interface{}
		want string
	}{
		{"embedded", Profile{Details: details}, `{"Name":"example"}`},
		{"standalone", details, `{}`},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			result, err := Marshal(options, tc.data)
			assert.NoError(t, err)
			encoded, err := json.Marshal(result)
			assert.NoError(t, err)
			assert.JSONEq(t, tc.want, string(encoded))
		})
	}
}
