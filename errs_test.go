package main

import (
	"testing"
)

func TestValidateError(t *testing.T) {
	t.Parallel()

	invariants := [...]struct {
		name, want string
		field      ValidationError
	}{
		{name: "good", field: "error", want: `missing required field: "error"`},
		{name: "fail", field: "", want: `missing required field: ""`},
	}

	for _, tc := range invariants {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if errStr := tc.field.Error(); errStr != tc.want {
				t.Fatalf("Error() = %q, want %q", errStr, tc.want)
			}
		})
	}
}
