# markdown-indexer

Indexes a markdown vault into content-addressed documents and a wikilink edge
graph, derives each document's backlinks, rewrites front matter, and provides a
command line tool over all of it.

The work is split into three Go modules under `libs/`: the indexer only reads,
the tools only write, and the CLI is a thin shell over both.

## The libs

| Module                                                    | Package          | What it is                                                          |
| --------------------------------------------------------- | ---------------- | ------------------------------------------------------------------- |
| [`libs/markdown-indexer`](libs/markdown-indexer)           | `markdownindexer` | The indexing. Read-only, with no CLI, no database, no watcher.      |
| [`libs/markdown-tools`](libs/markdown-tools)               | `markdowntools`   | Writes: front matter (init, share, quoting repair, duplicate UUIDs) and backlinks files. |
| [`libs/markdown-tools-cli`](libs/markdown-tools-cli)       | `main`            | A command line tool over both libraries. Prints JSON, writes, publishes, checks. |

The indexer is the substance; the tools import its index and write back to the
vault; the CLI adds flags, prompts, and output but no indexing or writing logic
of its own. Each module has its own README with the details.

## Install the CLI

```sh
go install github.com/dentropy/markdown-indexer/libs/markdown-tools-cli@latest
```

Set `share: true` on every document in a folder. `-dir` is that folder, and the walk is recursive:

```sh
markdown-tools-cli -dir notes/public -setshare -share=true
```

`-share=false` clears the permission. Both commands also add a UUID where one is missing, and they update documents that are currently unshared. `-initfrontmatter -share=true` only fills a missing `share` key and leaves an existing value alone. Details are in the [CLI README](libs/markdown-tools-cli/README.md#writing-front-matter).

## Use the indexer

```sh
go get github.com/dentropy/markdown-indexer/libs/markdown-indexer
```

```go
import "github.com/dentropy/markdown-indexer/libs/markdown-indexer"

idx, err := markdownindexer.Scan("./notes", markdownindexer.Options{})
```

## Use the tools

```sh
go get github.com/dentropy/markdown-indexer/libs/markdown-tools
```

```go
import (
	"github.com/dentropy/markdown-indexer/libs/markdown-indexer"
	"github.com/dentropy/markdown-indexer/libs/markdown-tools"
)

idx, err := markdownindexer.Scan("./notes", markdownindexer.Options{})
if err != nil {
	return err
}
changed, err := markdowntools.InitFrontMatter(idx, "./notes", "uuid", nil)
```

## Publish backlinks

Backlinks are the resolved body wikilinks arriving at a document. The indexer
derives them; the tools publish one file per document, matching
[`backlinks.schema.json`](docs/backlinks.schema.json). A body reference that
resolves to a hashed asset is published beside those files as
`backlinks/<sha256>.json`, matching
[`asset-backlinks.schema.json`](docs/asset-backlinks.schema.json). `-backlinks`
on stdout stays the document map.

```go
backlinks := idx.Backlinks()
written, removed, err := markdowntools.WriteBacklinks(
	backlinks,
	"./site/backlinks",
	markdowntools.BacklinksOptions{
		Prune:  true,
		Assets: idx.AssetBacklinks(),
	},
)
```

From the CLI:

```sh
markdown-tools-cli -dir ./notes -backlinks            # JSON on stdout
markdown-tools-cli -dir ./notes -backlinks-dir site/backlinks  # one file per document, and one per referenced asset hash
```

## Publish a manifest

The manifest is one JSON file describing where every document lives: its title,
UUID, and path, ordered by path. It is the directory a site serves so a consumer
can resolve an identifier without loading the whole index.

```go
manifest := idx.Manifest()
```

From the CLI:

```sh
mkdir -p site
markdown-tools-cli -dir ./notes -manifest -out site/manifest.json
```

Shape: [`directory.schema.json`](docs/directory.schema.json).

## Hash assets

With hashing on, the indexer records a sha256 of every non-markdown file.
`-assets` prints that index; `-assets-dir` writes `assets/<sha256>.<ext>`.

```sh
markdown-tools-cli -dir ./notes -assets
markdown-tools-cli -dir ./notes -assets-dir site/assets
```

## Publish a site

One scan writes the static JSON tree an app can fetch:

```sh
markdown-tools-cli -dir ./notes -site-dir ./site
```

```
site/directory.json
site/articles/<uuid>.json
site/frontmatter/<cid>.json
site/assets/<sha256>.<ext>
site/backlinks/<uuid>.json
site/backlinks/<sha256>.json
```

## A note on the names

The **vault** is the domain term: a directory tree of markdown files, the source
of truth. It is defined in
[`libs/markdown-indexer/CONTEXT.md`](libs/markdown-indexer/CONTEXT.md) and it is
what the prose means throughout. The read-only **package** is named
`markdownindexer`, the write package is `markdowntools`, and the module
directory names match their import paths.

## Versions

Each module is tagged independently, with the tag prefixed by its directory:

```sh
go get github.com/dentropy/markdown-indexer/libs/markdown-tools-cli@libs/markdown-tools-cli/v0.1.0
```

## Test

Each module is tested on its own, from its own directory:

```sh
cd libs/markdown-indexer    && go test ./...
cd libs/markdown-tools      && go test ./...
cd libs/markdown-tools-cli  && go test ./...
```

`markdown-tools` and `markdown-tools-cli` use `replace` directives so their
sibling modules are read from this checkout during development. Those directives
are ignored when the modules are consumed as dependencies. There is no root
`go.mod`: this repository is a container for the three modules, not a module
itself.
