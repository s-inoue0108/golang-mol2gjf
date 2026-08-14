package cmd

var basis string

func init() {
	rootCmd.Flags().StringVarP(
		&basis,
		"basis",
		"b",
		"6-31g(d)",
		"basis set",
	)
}
