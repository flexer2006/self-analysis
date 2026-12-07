package main

import (
	"os"
)

func main() {
	if errR := runApp(); errR != nil {
		os.Exit(1)
	}
}
