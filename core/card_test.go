package core

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestCardFitsTerminal(t *testing.T) {
	bit := Tilbit{
		Text: "日本語の文章と " + strings.Repeat("x", 90) + "\nSecond paragraph.",
		Data: SourceMetadata{
			Author: "An author with a name long enough to wrap on a narrow terminal",
			Source: "Another long name for the source",
		},
	}
	for _, style := range []string{"rounded", "rail", "filled"} {
		t.Run(style, func(t *testing.T) {
			for _, width := range []int{8, 24, 40, 80} {
				card, err := newCardRenderer(style, "teal", width, termenv.TrueColor, true)
				if err != nil {
					t.Fatal(err)
				}
				output := card.Render(bit)
				if got := lipgloss.Width(output); got > width || got > maxCardWidth {
					t.Errorf("terminal width %d: card width = %d", width, got)
				}
				if !strings.Contains(output, bit.Id()) || strings.Count(output, "x") != 90 {
					t.Errorf("terminal width %d: entry lost text or ID: %q", width, output)
				}
				if strings.ContainsRune(output, '\x1b') {
					t.Errorf("terminal width %d: unexpected color escapes in %q", width, output)
				}
			}
		})
	}
}

func TestLegacyTextColor(t *testing.T) {
	for _, background := range legacyBackgrounds {
		r, g, b := termenv.ConvertToRGB(background).LinearRgb()
		luminance := 0.2126*r + 0.7152*g + 0.0722*b
		var ratio float64
		switch legacyTextColor(background) {
		case "16":
			ratio = (luminance + 0.05) / 0.05
		case "231":
			ratio = 1.05 / (luminance + 0.05)
		}
		if ratio < 4.5 {
			t.Errorf("ANSI background %d has a contrast ratio of %.2f", background, ratio)
		}
	}
}
