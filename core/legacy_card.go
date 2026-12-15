package core

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"github.com/pterm/pterm"
)

var legacyBackgrounds = []termenv.ANSI256Color{
	27, 31, 32, 33, 39, 42, 47, 82, 86, 115, 118, 154, 155, 156, 162,
	184, 190, 191, 196, 197, 198, 204, 209, 211, 213, 226, 229,
}

func newLegacyCardRenderer(format, paletteName string) (func(Tilbit) string, error) {
	palette, named := cardPalettes[paletteName]
	shuffle := paletteName == "random"
	if !named && !shuffle {
		return nil, fmt.Errorf("unknown palette %q (choose from %s, random)", paletteName, strings.Join(CardPalettes(), ", "))
	}
	columns := pterm.GetTerminalWidth()
	color := paletteName != "mono" && !termenv.EnvNoColor() && lipgloss.ColorProfile() >= termenv.ANSI256
	var random *rand.Rand
	if color && shuffle {
		random = rand.New(rand.NewSource(time.Now().UnixNano()))
	}

	if columns < 16 {
		style := lipgloss.NewStyle().Width(columns)
		return func(bit Tilbit) string {
			return style.Render(printString(bit)) + "\n"
		}, nil
	}

	if format == "legacy-box" {
		markdown, err := newCardMarkdownRenderer()
		if err != nil {
			return nil, err
		}
		var palettes []string
		if random != nil {
			palettes = coloredCardPalettes()
		}
		return func(bit Tilbit) string {
			const borderWidth = 2
			width := columns
			if width > 120 {
				width = 120
			}
			frame := lipgloss.NewStyle().Width(width-borderWidth).Padding(0, 1).Border(lipgloss.RoundedBorder())
			if color {
				accent := palette.accent
				if shuffle {
					accent = cardPalettes[palettes[random.Intn(len(palettes))]].accent
				}
				frame = frame.BorderForeground(accent)
			}
			text := renderCardMarkdown(markdown, bit.Text)
			return frame.Render(text+"\n\n"+strings.TrimSpace(printFooter(bit, true, false))) + "\n"
		}, nil
	}

	return func(bit Tilbit) string {
		width := columns - 2
		if width > 80 {
			width = 80
		}
		style := lipgloss.NewStyle()
		if color {
			background := palette.legacyFill
			if shuffle {
				background = legacyBackgrounds[random.Intn(len(legacyBackgrounds))]
			}
			style = style.Background(lipgloss.Color(strconv.Itoa(int(background)))).
				Foreground(legacyTextColor(background))
		}

		body := style.Copy().Width(width).Padding(1, 2).Margin(0, 1).Render(bit.Text)
		source := ""
		if bit.Data.Source != "" {
			source = style.Copy().Padding(0, 2).MarginLeft(1).MaxWidth(width - 9).Render(bit.Data.Source)
		}
		id := bit.Id()
		gap := strings.Repeat(" ", width+1-lipgloss.Width(source)-len(id))
		header := lipgloss.JoinHorizontal(lipgloss.Top, source, gap, id)
		return header + "\n" + body + "\n"
	}, nil
}

func legacyTextColor(background termenv.ANSI256Color) lipgloss.Color {
	r, g, b := termenv.ConvertToRGB(background).LinearRgb()
	luminance := 0.2126*r + 0.7152*g + 0.0722*b
	if (luminance+0.05)/0.05 >= 1.05/(luminance+0.05) {
		return "16" // fixed ANSI 256 black
	}
	return "231" // fixed ANSI 256 white
}
