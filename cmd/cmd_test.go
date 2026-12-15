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

	// The default block puts the ID above the text and may include terminal styling.
	got := out.String()
	idIndex := strings.Index(got, bit.Id())
	textIndex := strings.Index(got, bit.Text)
	if idIndex < 0 || textIndex <= idIndex {
		t.Errorf("default output should show the ID above the entry text, got %q", got)
	}
	if strings.HasPrefix(got, "\n") {
		t.Errorf("default output starts with a blank line: %q", got)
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
