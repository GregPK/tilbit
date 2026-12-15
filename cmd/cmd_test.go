package cmd

import (
	"bytes"
	"strings"
	"testing"

	"github.com/GregPK/tilbit/core"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v2"
)

func TestShowTextCommand(t *testing.T) {
	bit := core.Tilbit{Text: "Tilbit text with 25% growth"}
	var out bytes.Buffer
	cmd := ShowCmd(bit)
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"-f=text", "random"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}

	want := bit.Text + "\n (id: " + bit.Id() + ")"
	if got := out.String(); got != want {
		t.Errorf("text output = %q, want %q", got, want)
	}
}

func TestShowYamlCommand(t *testing.T) {
	bit := core.Tilbit{
		Text: "Tilbit text",
		Data: core.SourceMetadata{Source: "Sample notes"},
	}
	var out bytes.Buffer
	cmd := ShowCmd(bit)
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"-f=yaml", "random"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}

	var got core.Tilbit
	if err := yaml.UnmarshalStrict(out.Bytes(), &got); err != nil {
		t.Fatalf("decode YAML output: %v", err)
	}
	if got.Text != bit.Text || got.Data != bit.Data || got.DbHash != bit.Hash() || got.DbID < 1 {
		t.Errorf("unexpected YAML entry: %+v", got)
	}
}

func TestRootCommand(t *testing.T) {
	bit := core.Tilbit{Text: "Tilbit text"}
	var out bytes.Buffer
	cmd := RootCmd(bit)
	cmd.SetOut(&out)
	cmd.SetArgs([]string{})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}

	// The card puts the quote first and the ID in the footer.
	got := out.String()
	idIndex := strings.Index(got, bit.Id())
	textIndex := strings.Index(got, bit.Text)
	if textIndex < 0 || idIndex <= textIndex {
		t.Errorf("default output should show the ID below the entry text, got %q", got)
	}
	if strings.HasPrefix(got, "\n") {
		t.Errorf("default output starts with a blank line: %q", got)
	}
}

func TestCardFormats(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "rounded", args: []string{"-f", "rounded"}, want: "╭"},
		{name: "rail", args: []string{"-f", "rail"}, want: "│"},
		{name: "filled", args: []string{"-f", "filled"}, want: "─"},
		{name: "box alias", args: []string{"--output-format=box"}, want: "╭"},
		{name: "block alias", args: []string{"--output-format=block"}, want: "─"},
		{name: "legacy box", args: []string{"-f", "legacy-box"}, want: "╭"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bit := core.Tilbit{Text: "Tilbit text"}
			var out bytes.Buffer
			cmd := ShowCmd(bit)
			cmd.SetOut(&out)
			cmd.SetArgs(append([]string{"random", "--palette=mono"}, tt.args...))
			if err := cmd.Execute(); err != nil {
				t.Fatal(err)
			}
			if got := out.String(); !strings.HasPrefix(got, tt.want) || !strings.Contains(got, bit.Text) {
				t.Errorf("expected a %s card starting with %q, got %q", tt.name, tt.want, got)
			}
		})
	}
}

func TestLegacyBlock(t *testing.T) {
	bit := core.Tilbit{Text: "Tilbit text", Data: core.SourceMetadata{Source: "Sample notes"}}
	var out bytes.Buffer
	cmd := RootCmd(bit)
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"-f", "legacy-block", "--palette=mono", "--leading-newline"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}

	got := out.String()
	lines := strings.Split(got, "\n")
	if lines[0] != "" || len(lines) < 3 || !strings.Contains(lines[1], bit.Data.Source) ||
		!strings.HasSuffix(lines[1], bit.Id()) || !strings.Contains(got, bit.Text) || strings.ContainsRune(got, '\x1b') {
		t.Errorf("expected a monochrome legacy block with a blank line and source and ID in the header, got %q", got)
	}
}

func TestLeadingNewline(t *testing.T) {
	tests := []struct {
		name    string
		command func(...core.Tilbit) *cobra.Command
		args    []string
	}{
		{name: "root", command: RootCmd, args: []string{"--leading-newline"}},
		{name: "show", command: ShowCmd, args: []string{"random", "--leading-newline"}},
	}
	bit := core.Tilbit{Text: "Tilbit text"}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			cmd := tt.command(bit)
			cmd.SetOut(&out)
			cmd.SetArgs(tt.args)
			if err := cmd.Execute(); err != nil {
				t.Fatal(err)
			}

			got := out.String()
			if !strings.HasPrefix(got, "\n") || strings.HasPrefix(got, "\n\n") || !strings.Contains(got, bit.Text) {
				t.Errorf("expected one blank line before the entry, got %q", got)
			}
		})
	}
}
