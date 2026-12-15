package core

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/glamour"
	"gopkg.in/yaml.v2"
)

type OutputRenderer struct {
	Render func(Tilbit) string
	IsCard bool
}

func OutputFormats() []string {
	return append(CardFormats(), "legacy-block", "legacy-box", "text", "yaml")
}

func NewOutputRenderer(format, palette string) (OutputRenderer, error) {
	switch format {
	case "block":
		format = "filled"
	case "box":
		format = "rounded"
	}

	if _, ok := cardFrames[format]; ok {
		if palette == "" {
			palette = "teal"
		}
		render, err := newTerminalCardRenderer(format, palette)
		if err != nil {
			return OutputRenderer{}, err
		}
		return OutputRenderer{Render: render, IsCard: true}, nil
	}

	switch format {
	case "legacy-block", "legacy-box":
		if palette == "" {
			palette = "blue"
		}
		render, err := newLegacyCardRenderer(format, palette)
		if err != nil {
			return OutputRenderer{}, err
		}
		return OutputRenderer{Render: render, IsCard: true}, nil
	case "text":
		return OutputRenderer{Render: printString}, nil
	case "yaml":
		return OutputRenderer{Render: printYaml}, nil
	default:
		return OutputRenderer{}, fmt.Errorf("unknown output format %q (choose from %s)", format, strings.Join(OutputFormats(), ", "))
	}
}

func GetBitString(tilbit Tilbit, format string) (string, error) {
	renderer, err := NewOutputRenderer(format, "")
	if err != nil {
		return "", err
	}
	return renderer.Render(tilbit), nil
}

func Block(tilbit Tilbit) string {
	text, _ := GetBitString(tilbit, "filled")
	return text
}

const markdownStyle = `
	{
		"document": {
			"block_prefix": "",
			"block_suffix": "",
			"margin": 0
		}
	}
	`

func PrintMarkdown(text string) (out string) {
	r, _ := glamour.NewTermRenderer(
		glamour.WithAutoStyle(),
		glamour.WithWordWrap(0),
		glamour.WithStylesFromJSONBytes([]byte(markdownStyle)),
	)
	out, _ = r.Render(text)
	return
}

func printString(tilbit Tilbit) (text string) {
	text = tilbit.Text + "\n" + printFooter(tilbit, true, true)

	return
}

func printYaml(tilbit Tilbit) (text string) {
	data, e := yaml.Marshal(&tilbit)
	if e != nil {
		text = ""
	} else {
		text = string(data)
	}
	return
}

func printFooter(tilbit Tilbit, appendId bool, indent bool) (footer string) {
	if tilbit.Data.Author != "" {
		footer += tilbit.Data.Author
	}
	if tilbit.Data.Source != "" {
		footer += " - " + tilbit.Data.Source
	}
	if tilbit.Data.AddedOn != "" {
		footer += " (" + tilbit.Data.AddedOn + ")"
	}
	if appendId {
		footer += " (id: " + tilbit.Id() + ")"
	}

	return
}

func MakeTilLine(content string, source string) (tilLine string) {
	addedOn := isoDate(time.Now())

	tilLine = fmt.Sprintf("%s, {\"source\": \"%s\", addedOn:\"%s\"}\n\n", content, source, addedOn)
	return
}

func isoDate(timeToFormat time.Time) string {
	ISO8601 := "2006-02-01"
	return timeToFormat.Format(ISO8601)
}
