package main

import (
	"log"

	"github.com/tacenva/tacenva-daemon/app"
)

func main() {
	if err := app.Run(false); err != nil {
		log.Fatal(err)
	}
}
