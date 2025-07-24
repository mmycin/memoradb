//go:build mage

package main

import (
	"log"

	"github.com/magefile/mage/sh"
)

func Test() {
	err := sh.RunV("go", "test", "./tests", "-v")
	if err != nil {
		log.Fatal(err)
	}
}
