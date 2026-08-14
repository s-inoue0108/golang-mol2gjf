package cmd

var input string

func init() {
	rootCmd.Flags().StringVarP(
		&input,
		"input",
		"i",
		"",
		"input mol file",
	)
	rootCmd.MarkFlagRequired("input")
}
