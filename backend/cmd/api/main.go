package main

import (
	"log"

	"github.com/dlr0w/Translation_study/backend/internal/router"
)

func main() {
	r, err := router.New()

	if err != nil {
		log.Fatal(err)
	}

	if err := r.Run(":8083"); err != nil {
		log.Fatal(err)
	}
}
