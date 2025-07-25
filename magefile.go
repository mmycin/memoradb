//go:build mage
package main

import (
	"fmt"
	"runtime"

	"github.com/magefile/mage/sh"
)

func Test() error {
	return sh.RunV("go", "test", "./tests", "-v")
}


func Build() error {
	output := "bin/memora"
	if runtime.GOOS == "windows" {
		output += ".exe"
	}
	fmt.Printf("Building for %s, output: %s\n", runtime.GOOS, output)
	return sh.RunV("go", "build", "-ldflags=-s -w", "-o", output, "main.go")
}