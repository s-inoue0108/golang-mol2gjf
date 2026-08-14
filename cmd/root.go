package cmd

import (
	"mol2gjf/converter"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "mol2gjf",
	Short: "MDL MOL file to GJF file converter",

	RunE: func(cmd *cobra.Command, args []string) error {
		return converter.Convert(input, functional, basis)
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
