package cmd

var functional string

func init() {
	rootCmd.Flags().StringVarP(
		&functional,
		"functional",
		"f",
		"b3lyp",
		"functional",
	)
}
