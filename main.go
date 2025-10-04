package main

import (
	"github.com/odit-bit/go-runner/cmd"
	"github.com/spf13/cobra"
)

func main() {
	root := cobra.Command{}
	root.AddCommand(&cmd.RunCMD, &cmd.TestCMD)
	root.Execute()
}
