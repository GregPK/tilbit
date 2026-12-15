# TILBit

TILBit is a Go CLI that brings a saved learning or Kindle highlight back to your attention when you open a terminal. Keep the notes you want to think about again in local files and let TILBit pick one at random.

## Quickstart

With Go installed, run the bundled sample from a fresh checkout:

```bash
git clone https://github.com/GregPK/tilbit.git
cd tilbit
go run . show random --source=seeds/ralph-waldo-emerson.tilbit.md
```

![Terminal screenshot showing TILBit rendering a randomly selected entry with its source and ID](docs/terminal-demo.png)

## Use your own notes

TILBit reads Markdown, plain text, and Kindle’s `My Clippings.txt`. Pass a file or directory with `--source`. In a Markdown source, separate entries with blank lines and optionally add YAML front matter for shared metadata. See the [sample Markdown file](seeds/ralph-waldo-emerson.tilbit.md) for the format.

Build the CLI with `go build .` and put the resulting binary on your `PATH`. To resurface an entry when you open a terminal, put your source files in `~/.config/tilbit/data/` and add `tilbit` to your shell’s startup file.

| Command | What it shows |
| --- | --- |
| `tilbit` or `tilbit show random` | One random entry |
| `tilbit show all` | All entries |
| `tilbit show <id>` | The entry with the given ID, shown in the card footer |

### Output formats and palettes

Run `tilbit demo` (or `go run . demo` from the checkout) to compare every format and named palette on the same sample. To see one color across all card formats, run `tilbit demo --palette=blue`. Copy the flags above the preview you like into your usual `tilbit` command.

| Format (`-f`) | Appearance |
| --- | --- |
| `rounded` | Thin rounded outline |
| `rail` | Accent line on the left |
| `filled` (default) | Tinted panel between two horizontal rules |
| `legacy-block` | Original solid block with a bright ANSI fill |
| `legacy-box` | Original rounded box with an accent border |
| `text` | Plain text |
| `yaml` | Entry and metadata as YAML |

Existing commands can use `block` as an alias for `filled` and `box` as an alias for `rounded`.

| Palette | Light-terminal accent | Dark-terminal accent |
| --- | --- | --- |
| `teal` (modern default) | `#0F766E` | `#5EEAD4` |
| `amber` | `#92400E` | `#FCD34D` |
| `blue` (legacy default) | `#1D4ED8` | `#93C5FD` |
| `rose` | `#9F1239` | `#FDA4AF` |
| `violet` | `#6D28D9` | `#C4B5FD` |
| `mono` | Terminal defaults | Terminal defaults |

The color palettes adapt to light and dark terminals. The filled panel uses a tint in truecolor terminals and keeps its horizontal rules in 256-color and monochrome output. For 16-color terminals, `mono`, or `NO_COLOR=1`, cards use the terminal’s default colors.

Use `--palette=random` with any card format to pick a color for each entry, or run `tilbit demo --palette=random` to preview it. `legacy-block` samples the original ANSI fills and pairs them with black or white text for contrast. The other card formats sample the five named color palettes.

```bash
go run . show 8cf2f85b --source=seeds/ralph-waldo-emerson.tilbit.md -f rail --palette=violet
```

For a blank line before the card, run `tilbit --leading-newline` or `tilbit show random --leading-newline`.

[Developer notes](docs/developer-notes.md) · [MIT License](LICENSE)
