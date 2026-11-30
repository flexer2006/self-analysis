package main

import "fmt"

type ValidationError string

func (e ValidationError) Error() string {
	return fmt.Sprintf("missing required field: %q", string(e))
}
