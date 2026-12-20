package main

import (
	"os"

	"github.com/spf13/cobra"
)

func main() {
    root := &cobra.Command{
        Use: "sindbad",
    }

    root.AddCommand(newVerifyCommand())

    if err := root.Execute(); err != nil {
        os.Exit(1)
    }
}