//go:build mage

package main

import (
	"fmt"
	"runtime"

	"github.com/magefile/mage/sh"
)

func Test() error {
	return sh.RunV("go", "test", "-race", "-v", "./...")
}

func Default() error {
	if err := Build(); err != nil {
		return err
	}
	return sh.RunV("bin/memoradb")
}

func Build() error {
	output := "bin/memoradb"
	if runtime.GOOS == "windows" {
		output += ".exe"
	}
	fmt.Printf("Building for %s, output: %s\n", runtime.GOOS, output)
	return sh.RunV("go", "build", "-ldflags=-s -w", "-o", output, "./cmd/memoradb")
}

func Run() error {
	return sh.RunV("go", "run", "./cmd/memoradb")
}

func Clean() error {
	return sh.Rm("bin")
}
