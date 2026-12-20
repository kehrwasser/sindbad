package main

import (
	"fmt"

	"github.com/kehrwasser/sindbad/internal/policy"

	"github.com/spf13/cobra"
)

func newVerifyCommand() *cobra.Command {
	var policyPath string

	cmd := &cobra.Command{
		Use: "verify",
		RunE: func(cmd *cobra.Command, args []string) error {
			p, err := policy.Load(policyPath)
			if err != nil {
				return err
			}

			fmt.Println(p.Name)
			for _, action := range p.Approval.Required {
				fmt.Println("Approval required:", action)
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&policyPath, "policy", "", "Policy file")
	cmd.MarkFlagRequired("policy")

	return cmd
}
