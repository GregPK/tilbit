package cmd

import (
	"github.com/GregPK/tilbit/core"
	"github.com/spf13/cobra"
)

func RootCmd(inputTilbits ...core.Tilbit) *cobra.Command {
	var options displayOptions
	rcmd := &cobra.Command{
		Use:   "tilbit",
		Short: "TILBit",
		Long:  "Write down your learnings and revisit them when you open a terminal.",
		RunE: func(cmd *cobra.Command, args []string) error {
			query := "random"
			if len(args) > 0 {
				query = args[0]
			}
			return options.show(cmd, query, inputTilbits)
		},
		Version: core.VERSION,
	}
	options.bindFlags(rcmd)
	rcmd.AddCommand(demoCmd())
	return rcmd
}

var rootCmd = RootCmd()

func init() {
	rootCmd.AddCommand(addCmd)
	rootCmd.AddCommand(sourcesCmd)
	rootCmd.AddCommand(ShowCmd())
	rootCmd.SetVersionTemplate("TILBit version: {{.Version}}\n")
}

// Execute executes the root command.
func Execute() error {
	return rootCmd.Execute()
}
