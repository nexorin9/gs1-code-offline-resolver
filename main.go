package main

import (
	"os"

	"gs1-code-offline-resolver/cmd"
)

func main() {
	os.Args[0] = "gs1-code-offline-resolver"
	exitCode := cmd.Execute()
	os.Exit(exitCode)
}
