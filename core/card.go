package core

import (
	"fmt"
	"math/rand"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"github.com/pterm/pterm"
)

const maxCardWidth = 72

var cardFrames = map[string]struct {
	border lipgloss.Border
	sides  []bool
}{
	"rounded": {border: lipgloss.RoundedBorder()},
	"rail":    {border: lipgloss.NormalBorder(), sides: []bool{false, false, false, true}},
	"filled":  {border: lipgloss.NormalBorder(), sides: []bool{true, false}},
}

type cardPalette struct {
	accent     lipgloss.AdaptiveColor
	surface    lipgloss.AdaptiveColor
	legacyFill termenv.ANSI256Color
}

var cardPalettes = map[string]cardPalette{
	"teal": {
		accent:     lipgloss.AdaptiveColor{Light: "#0F766E", Dark: "#5EEAD4"},
		surface:    lipgloss.AdaptiveColor{Light: "#E6F5F1", Dark: "#103638"},
		legacyFill: 86,
	},
	"amber": {
		accent:     lipgloss.AdaptiveColor{Light: "#92400E", Dark: "#FCD34D"},
		surface:    lipgloss.AdaptiveColor{Light: "#FFF2D6", Dark: "#38280F"},
		legacyFill: 209,
	},
	"blue": {
		accent:     lipgloss.AdaptiveColor{Light: "#1D4ED8", Dark: "#93C5FD"},
		surface:    lipgloss.AdaptiveColor{Light: "#E8F0FE", Dark: "#182E4D"},
		legacyFill: 33,
	},
	"rose": {
		accent:     lipgloss.AdaptiveColor{Light: "#9F1239", Dark: "#FDA4AF"},
		surface:    lipgloss.AdaptiveColor{Light: "#FCE8EF", Dark: "#402035"},
		legacyFill: 198,
	},
	"violet": {
		accent:     lipgloss.AdaptiveColor{Light: "#6D28D9", Dark: "#C4B5FD"},
		surface:    lipgloss.AdaptiveColor{Light: "#F2ECFE", Dark: "#2D2146"},
		legacyFill: 213,
	},
	"mono": {},
}

// CardFormats lists the modern card formats in alphabetical order.
func CardFormats() []string {
	names := make([]string, 0, len(cardFrames))
	for name := range cardFrames {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// CardPalettes lists the named palettes in alphabetical order.
func CardPalettes() []string {
	names := make([]string, 0, len(cardPalettes))
	for name := range cardPalettes {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func coloredCardPalettes() []string {
	names := make([]string, 0, len(cardPalettes)-1)
	for name := range cardPalettes {
		if name != "mono" {
			names = append(names, name)
		}
	}
	return names
}

type cardRenderer struct {
	frame    lipgloss.Style
	body     lipgloss.Style
	footer   lipgloss.Style
	markdown *glamour.TermRenderer
}

func newTerminalCardRenderer(format, palette string) (func(Tilbit) string, error) {
	columns, profile, noColor := pterm.GetTerminalWidth(), lipgloss.ColorProfile(), termenv.EnvNoColor()
	palettes := []string{palette}
	if palette == "random" {
		palettes = []string{"mono"}
		if !noColor && profile >= termenv.ANSI256 {
			palettes = coloredCardPalettes()
		}
	}

	var markdown *glamour.TermRenderer
	if format == "rounded" {
		var err error
		markdown, err = newCardMarkdownRenderer()
		if err != nil {
			return nil, err
		}
	}

	cards := make([]cardRenderer, 0, len(palettes))
	for _, name := range palettes {
		card, err := newCardRenderer(format, name, columns, profile, noColor)
		if err != nil {
			return nil, err
		}
		card.markdown = markdown
		cards = append(cards, card)
	}
	if len(cards) == 1 {
		return cards[0].Render, nil
	}

	random := rand.New(rand.NewSource(time.Now().UnixNano()))
	return func(bit Tilbit) string {
		return cards[random.Intn(len(cards))].Render(bit)
	}, nil
}

func newCardRenderer(style, paletteName string, columns int, profile termenv.Profile, noColor bool) (cardRenderer, error) {
	palette, ok := cardPalettes[paletteName]
	if !ok {
		return cardRenderer{}, fmt.Errorf("unknown palette %q (choose from %s, random)", paletteName, strings.Join(CardPalettes(), ", "))
	}

	width := maxCardWidth
	if columns > 0 && columns < width {
		width = columns
	}
	border, ok := cardFrames[style]
	if !ok {
		return cardRenderer{}, fmt.Errorf("unknown card format %q (choose from %s)", style, strings.Join(CardFormats(), ", "))
	}
	frame := lipgloss.NewStyle().Border(border.border, border.sides...)

	padding := 2
	if width < 24 {
		padding = 1
	}
	if width < 12 {
		frame = lipgloss.NewStyle()
		padding = 0
	}

	contentWidth := width - frame.GetBorderLeftSize() - frame.GetBorderRightSize()
	body := lipgloss.NewStyle().Width(contentWidth).Padding(1, padding, 0)
	footer := lipgloss.NewStyle().Width(contentWidth).Padding(1, padding, 1)
	if !noColor && paletteName != "mono" && profile >= termenv.ANSI256 {
		frame = frame.BorderForeground(palette.accent)
		footer = footer.Foreground(lipgloss.AdaptiveColor{Light: "#4B5563", Dark: "#BAC4CE"})
		// In 256-color terminals, keep the terminal background so quantization
		// can't make the filled surface and the foreground too similar.
		if style == "filled" && profile == termenv.TrueColor {
			body = body.Background(palette.surface).Foreground(lipgloss.AdaptiveColor{Light: "#17212B", Dark: "#F1F5F9"})
			footer = footer.Background(palette.surface)
		}
	}
	return cardRenderer{frame: frame, body: body, footer: footer}, nil
}

func (r cardRenderer) Render(bit Tilbit) string {
	metadata := make([]string, 0, 4)
	for _, field := range []string{bit.Data.Author, bit.Data.Source, bit.Data.AddedOn} {
		if field = strings.Join(strings.Fields(field), " "); field != "" {
			metadata = append(metadata, field)
		}
	}
	metadata = append(metadata, bit.Id())

	text := bit.Text
	if r.markdown != nil {
		text = renderCardMarkdown(r.markdown, text)
	}
	body := r.body.Render(strings.TrimRight(text, "\r\n"))
	footer := r.footer.Render(strings.Join(metadata, " · "))
	return r.frame.Render(body+"\n"+footer) + "\n"
}

func newCardMarkdownRenderer() (*glamour.TermRenderer, error) {
	return glamour.NewTermRenderer(
		glamour.WithColorProfile(termenv.Ascii),
		glamour.WithWordWrap(0),
		glamour.WithStylesFromJSONBytes([]byte(markdownStyle)),
	)
}

func renderCardMarkdown(renderer *glamour.TermRenderer, text string) string {
	rendered, err := renderer.Render(text)
	if err != nil {
		return text
	}
	return strings.Trim(rendered, "\r\n")
}
