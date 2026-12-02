package main

import (
	"context"
	"log"
	"os"
	"strings"

	"config-demo/internal/demo"
	"github.com/joho/godotenv"
)

func main() {
	values, err := godotenv.Read(".env.test")
	if err != nil {
		log.Fatal("could not load .env.test; run from the demo directory with a valid .env.test file")
	}
	// Deployment-provided values override the local demo defaults.
	for _, entry := range os.Environ() {
		if key, value, ok := strings.Cut(entry, "="); ok {
			values[key] = value
		}
	}
	if err := demo.Run(context.Background(), values); err != nil {
		log.Fatal(err)
	}
}
