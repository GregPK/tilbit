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
| `tilbit show <id>` | The entry with the given ID, shown next to each entry |

Use `-f` to choose an output format. `block` is the default terminal view, `box` draws a border, `text` prints plain text, and `yaml` exposes the entry metadata.

For a blank line before the card, run `tilbit --leading-newline` or `tilbit show random --leading-newline`.

[Developer notes](docs/developer-notes.md) · [MIT License](LICENSE)
