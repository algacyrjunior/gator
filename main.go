package main

import (
	"fmt"
	"log"

	"github.com/algacyrjunior/gator/internal/config"
)

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatal("error reading config: %v", err)
	}
	fmt.Printf("Read config: %+v\n", cfg)

	err = cfg.SetUser("ALga")
	if err != nil {
		log.Fatal("couldn't set current user: %v", err)
	}

	cfg, err = config.Read()
	if err != nil {
		log.Fatal("error reading config: %v", err)
	}
	fmt.Printf("Read config again: %+v\n", cfg)
}
