package cmd

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/GregPK/tilbit/core"
)

func TestDemoCommand(t *testing.T) {
	var out bytes.Buffer
	cmd := RootCmd()
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"demo"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}

	got := out.String()
	formats := append(core.CardFormats(), "legacy-block", "legacy-box")
	for _, format := range formats {
		for _, palette := range core.CardPalettes() {
			label := fmt.Sprintf("-f %s --palette=%s\n", format, palette)
			if strings.Count(got, label) != 1 {
				t.Errorf("expected exactly one preview with flags %q", strings.TrimSpace(label))
			}
		}
	}
	for _, format := range []string{"text", "yaml"} {
		label := "-f " + format + "\n"
		if strings.Count(got, label) != 1 {
			t.Errorf("expected exactly one %s preview", format)
		}
	}
	want := len(formats)*len(core.CardPalettes()) + 2
	if count := strings.Count(got, "Write down what surprised you today."); count != want {
		t.Errorf("got %d rendered samples, want %d", count, want)
	}
}

func TestDemoPaletteFilter(t *testing.T) {
	formats := append(core.CardFormats(), "legacy-block", "legacy-box")
	for _, palette := range []string{"rose", "random"} {
		t.Run(palette, func(t *testing.T) {
			var out bytes.Buffer
			cmd := RootCmd()
			cmd.SetOut(&out)
			cmd.SetArgs([]string{"demo", "--palette=" + palette})
			if err := cmd.Execute(); err != nil {
				t.Fatal(err)
			}

			got := out.String()
			for _, format := range formats {
				if !strings.Contains(got, "-f "+format+" --palette="+palette+"\n") {
					t.Errorf("missing %s preview for %s", palette, format)
				}
			}
			if strings.Count(got, "-f ") != len(formats) {
				t.Errorf("unexpected formats or palettes in %q", got)
			}
		})
	}
}
