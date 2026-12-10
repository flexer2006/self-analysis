package main

import (
	"log"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	if errR := runApp(); errR != nil {
		log.Fatalf("%s: start application: %v", fatal, errR)
	}
}
