package cmd

import (
	"bytes"
	"strings"
	"testing"

	"github.com/GregPK/tilbit/core"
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
}
