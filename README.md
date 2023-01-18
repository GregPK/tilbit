# TILBit

Retain the information you consume. Think deeply about things you learn.

## Assumptions

- Quality of information is more important then quantity.
- You can only retain quality information by reflecting on it periodically.
- Timing of information is very important, but hard to pin down. The best we can do is to trigger recall often and hope it's relevant.

## Features

- Quickly add thoughts throught the command line. Supports in-line JSON metadata.
- Parse highlights done on a Kindle (via "My Clippings.txt" file)
- Support for a custom Markdown file format for TILs from one source.

## Annotations

Goal: make space to think about the presented quote.
Add further thoughts on the subject.
Review previous thoughs and learn how you are changing your thinking.


## Usage

Get random tilbit from [default sources](#default_sources):

```bash
tilbit
# or
tilbit show random
```

Get a specific tilbit:

```bash
tilbit show 1a4f5080
```

Get all tilbits:

```bash
tilbit show all
```

Load from a specific source:

```bash
tilbit show random --source=seeds/  # for directory
tilbit show random --source=seeds/ralph-waldo-emerson.tilbit.md  # for specific file
```

Show specific [format](#formats):

```bash
tilbit show random -f=box
tilbit show random -f=text
tilbit show random -f=yaml
```

### Formats

- `box` - default terminal UI like decorator
- `text` - plaintext, with source data in specific format
- `yaml` - plaintext YAML, dumping all the data about an item, useful for inspection

### Configuration

#### Default sources

## Suggestions for use

- Do not fill your database with quotes from random sources. Only add things that really spoke to you.
- Focus on your own learnings, rather than "inspiration". The goal is to make you think about the media you consume and consciously learn from it.
- Do not drown yourself with recall. Aim for one item per hour *at most*. Think about the item for *at least* 30 seconds.
- Focus in "write" rather than "read", especially in the beginning. You're instinct will be to be a consumer of data, we want to transform ourselves into being able to think crititally about what we are consuming and thinking about it deeply.
- A negative result is a result. If you haven't learned anything worthwhile, think about how you got to that particular item. What made you want to read it? How did it draw you in.


## Developer notes

Keeping some development notes and plans here.
This is a temporary sections that changes and sections are removed as the features are implemented.

### Temporary database migration plan - to be removed.

There was certain time when all of the sources were parsed and then inserted into an sqlite database locally. This was made mostly to try to track the annotations without littering the original quotes. After some long deliberation I think this was misguided. Any such annotations devoid from the text would lead to making sure the notes are linked to the text. This would probably have to be done via the text ID.

While not totally worth scrapping as an idea, I think it's worth coming up with a syntax for the annotations that will preserve them to be integrated into the source files. 

The database integration might be useful to keep a cache of the database, and for easier implementation of features (finding things, etc) since they will be done on the database, and not on plain text files. 

### Caching

Naive approach: check all sources modified time vs db file modified time. Rebuild database if newer.
Maybe worth checking if this is even worth doing.

### My clippings + annnotations

"My clippings.txt" is a kindle file that keeps all notes from kindle. It's a special priopriatery file, but I have a lot of notes in it that I would like to:
- Add annotations to
- Add metadata to

The contents of the file rarely change (ie. only a note is made, it will be there). This means that we can somehow attach that data to the content hash. Next step would be to keep that data somewhere to check for the rare occasions when the hash does change, or is removed.