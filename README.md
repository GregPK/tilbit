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
- A negative result is a result. If you haven't learned anything worthwhile, think about how you got to that particular item. What made you want to read it? How did it draw you in. Did it sound like something you could learn from but it turned out to be a facade?


## Developer notes

Keeping some development notes and plans here.
This is a temporary sections that changes and sections are removed as the features are implemented.


### Annotations syntax

This is the standard markdown syntax for footnotes:

```
That's some text with a footnote.[^1]

[^1]: And that's the footnote.

    That's the second paragraph.
```

So this is the most portable way to make footnotes so far. What I don't like about it:
- it requires an explicit mark on the paragraph being annotated, which is additional work. 
- the footnote ids can duplicate within long documents

The benefits are:
- it's a standard - I can leverage and off the shelf markdown parser to use it. 
- I will probably red rid of the basic .txt format anyway, so that would allow for a smaller 

### todo: A solid markdown parser

The current markdown "parser" is a very naive implementation handling the bare necessities any look at a solid markdown specification will show hundreds of ways it will break. It would be a good idea to implement an external parser.

### todo: Getting rid of txt

The .txt file format is a bit troublesome, mostly because of how metadata is handled and is a pain to parse. It's also a completely separate parser that has to be implemented anb maintained separately from the one that turned out to be used most in practice (markdown).

### todo: Metadata for single markdown paragraphs
When we get rid of txt, we will want to preserve the current json metadata in a readable way. My first idea would be to use a fanced code block with yaml metadata, similar to how we create frontmatter for the markdown files.

So 

```
Some line to remember. The author is definitely mark twain or possibly Albert Einstein. {"author": "Mark Twain"}
```

Would become:

~~~
```
author: Mark Twain
```
Some line to remember. The author is definitely mark twain or possibly Albert Einstein.
~~~
   
It's bit more verbose, but also easier to read. I though maybe it would be better to put the code block after the line, but that looks a bit weird. It's worth considering though: it would put the content first and the metadata and annotation would be after it.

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

---
Or maybe it's worth taking another approach. Instead of keeping the items separate, we could parse the Clippings.txt file and make a new .md file with all the content from the txt but with the ability to manipulate the content like a normal md file.

The only special treatment would be to go through each line in the txt file and add anything new (determined by content hash) to the md file. 
This seems like a worthwhile approach.

### Idea: throttling

Goal: make it possible to put tilbit into your personal pipeline as much as possible, without overwhelming you. 

Problem: I add a `tilbit` command to each terminal I open. This is fine for most cases, as I have a lot of long running terminals. There's two problems here:
- If I create several terminal sessions at once (ie. with tmuxinator setups), then I will either have to read several items at once, or ignore them. I don't want to do either. I want just one of them to require attentions from them.
- After I open my commonly used terminals, it's possible I will not open a new terminal for quite a while. This is not ideal since I want to get a reminder one every specific time interval as part of the workflow. If I had a way to restrict the traffic, I could add the `tilbit` execution to each new terminal line. 

Both of these problems could be used by some kind of mechanism that checks when tilbit ran last and short-circuit execution unless some time passed. 


### Idea: force note taking

Goal: train myself to think about the information.

Execution: Stop tilbit execution and wait for standard input. Anything written in stdin will be added as a note. If empty, nothing will be written.