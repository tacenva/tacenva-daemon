package main

import (
	"log"

	"github.com/tacenva/tacenva-daemon/internal/app"
)

func main() {
	if err := app.Run(true); err != nil {
		log.Fatal(err)
	}
}
