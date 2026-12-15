package cmd

import (
	"fmt"
	"strings"

	"github.com/GregPK/tilbit/core"
	"github.com/spf13/cobra"
)

type displayOptions struct {
	format         string
	palette        string
	sources        []string
	leadingNewline bool
}

func (options *displayOptions) bindFlags(cmd *cobra.Command) {
	flags := cmd.Flags()
	flags.StringVarP(&options.format, "output-format", "f", "filled", "Output format ("+strings.Join(core.OutputFormats(), ", ")+")")
	flags.StringVar(&options.palette, "palette", "", "Card palette ("+strings.Join(core.CardPalettes(), ", ")+", random). Modern cards default to teal and legacy cards to blue.")
	flags.BoolVar(&options.leadingNewline, "leading-newline", false, "Print a blank line before card output")
}

func (options displayOptions) show(cmd *cobra.Command, query string, inputTilbits []core.Tilbit) error {
	renderer, err := core.NewOutputRenderer(options.format, options.palette)
	if err != nil {
		return err
	}

	tilbits, err := core.GetTilbits(options.sources, query, inputTilbits)
	if err != nil {
		return err
	}
	out := cmd.OutOrStdout()
	if options.leadingNewline && renderer.IsCard && len(tilbits) > 0 {
		if _, err := fmt.Fprintln(out); err != nil {
			return err
		}
	}
	for _, tilbit := range tilbits {
		if _, err := fmt.Fprint(out, renderer.Render(tilbit)); err != nil {
			return err
		}
	}
	return nil
}

func ShowCmd(inputTilbits ...core.Tilbit) *cobra.Command {
	var options displayOptions
	cmd := &cobra.Command{
		Use:   "show <random|all|id>",
		Short: "Show saved entries",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return options.show(cmd, args[0], inputTilbits)
		},
	}
	options.bindFlags(cmd)
	cmd.Flags().StringSliceVarP(&options.sources, "source", "i", nil, "Read entries from a file or directory")
	return cmd
}
