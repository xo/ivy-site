---
title: Open files from strangers
description: Bound the memory, the pixels and the time that ivy spends on a file that a stranger uploads.
sidebar:
  order: 6
---

A file that a person uploads can be damaged, or made to attack the program
that reads it. ivy reads each file as input from a stranger. Each format
takes its limits from `ivy.Config`, and each decoder has a fuzz test.

## Set the limits

`ivy.Limits` bounds the work on one document. A field that is zero takes the
default of ivy:

```go
cfg := ivy.Config{
	Fonts:  fonts.FS(),
	Limits: ivy.Limits{MaxMemory: 256 << 20, MaxPixels: 1 << 26},
}
```

| Field | What it bounds |
| --- | --- |
| `MaxMemory` | the bytes of one decoded part, such as one image or one entry of an archive |
| `MaxPixels` | the pixels of the largest image that the document decodes |
| `MaxObjects` | the objects, entries or records that the document reads |
| `MaxDepth` | the depth of nesting that the document follows |

## Bound the time

The context bounds the time. Give each document a deadline:

```go
ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
defer cancel()
```

## Check the errors

Every format returns the same errors of the package `ivy`, or wraps them:

| Error | What it means |
| --- | --- |
| `ivy.ErrFormat` | the file is malformed |
| `ivy.ErrPassword` | the password is missing or wrong |
| `ivy.ErrLimit` | the file passed a limit |
| `ivy.ErrUnsupported` | the file uses a feature that ivy does not support |
| `ivy.ErrNoPreview` | the file holds no preview |

A page that draws only in part gives the image of the part and an
`*ivy.PartialError`. A program can show the part and log the error.

## Isolate the work

Limits bound one document, not the program. If the program reads many files
at once, also bound the number of documents that it opens at the same time,
and run it with a memory limit of its own, such as the limit of its
container.
