package cmd

import (
	"fmt"
	"sort"
	"strings"

	"github.com/GregPK/tilbit/core"
	"github.com/spf13/cobra"
)

func demoCmd() *cobra.Command {
	var selectedPalette string
	cmd := &cobra.Command{
		Use:   "demo",
		Short: "Preview all output styles and palettes",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			palettes := core.CardPalettes()
			if selectedPalette != "" {
				index := sort.SearchStrings(palettes, selectedPalette)
				if selectedPalette != "random" && (index == len(palettes) || palettes[index] != selectedPalette) {
					return fmt.Errorf("unknown demo palette %q (choose from %s, random)", selectedPalette, strings.Join(palettes, ", "))
				}
				palettes = []string{selectedPalette}
			}
			sample := core.Tilbit{
				Text: "Write down what surprised you today.",
				Data: core.SourceMetadata{Source: "Sample notes"},
			}
			out := cmd.OutOrStdout()
			formats := append(core.CardFormats(), "legacy-block", "legacy-box")
			for _, format := range formats {
				for _, palette := range palettes {
					renderer, err := core.NewOutputRenderer(format, palette)
					if err != nil {
						return err
					}
					if _, err := fmt.Fprintf(out, "-f %s --palette=%s\n%s\n", format, palette, renderer.Render(sample)); err != nil {
						return err
					}
				}
			}
			if selectedPalette != "" {
				return nil
			}
			for _, format := range []string{"text", "yaml"} {
				output, err := core.GetBitString(sample, format)
				if err != nil {
					return err
				}
				if _, err := fmt.Fprintf(out, "-f %s\n%s\n\n", format, strings.TrimRight(output, "\n")); err != nil {
					return err
				}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&selectedPalette, "palette", "", "Preview one palette or random colors across all card formats")
	return cmd
}
