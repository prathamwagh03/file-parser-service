package main

import (
	"log"

	"file-parser-service/api/routes"
)

func main() {
	if err := routes.New().Run(":3000"); err != nil {
		log.Fatal(err)
	}
}
