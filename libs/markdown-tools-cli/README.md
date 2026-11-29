# markdown-tools-cli

A command line tool over a markdown vault: it indexes the vault into documents
and a wikilink graph, prints them as JSON, publishes each document's backlinks
and a single-file manifest, and applies front matter fixes.

The indexing is not part of this module. It lives in the sibling
[`libs/markdown-indexer`](../markdown-indexer), whose package is named
`markdownindexer`. The writes live in [`libs/markdown-tools`](../markdown-tools),
whose package is named `markdowntools`. This CLI composes both; it adds flags,
prompts, and output, not indexing or rewriting logic.

```sh
go install github.com/dentropy/markdown-indexer/libs/markdown-tools-cli@latest
```

That puts a `markdown-tools-cli` binary on your `PATH`. Or from a clone:

```sh
go build -o markdown-tools-cli .
```

Requires Go 1.27.

## Usage

```sh
./markdown-tools-cli
./markdown-tools-cli [flags]
```

With no flags, the command prints flag help and exits. The default operation writes the document index as JSON. `-wikilinks` writes the
wikilink graph instead, `-backlinks` writes each document's incoming links,
`-assets` writes the hashed non-markdown files, `-manifest` writes the vault's
title/UUID/path directory, `-site-dir` publishes the static JSON tree, and
`-validate` reports structural problems and exits non-zero. Every operation is a
one-shot scan; there is no daemon and no database.

``` bash
export VAULT_DIR=examples
./markdown-tools-cli -dir $VAULT_DIR

./markdown-tools-cli -dir $VAULT_DIR -initfrontmatter -force
./markdown-tools-cli -dir $VAULT_DIR -validate

./markdown-tools-cli -dir $VAULT_DIR -fix-frontmatter
./markdown-tools-cli -dir $VAULT_DIR -validate

./markdown-tools-cli -dir $VAULT_DIR -fix-duplicates
./markdown-tools-cli -dir $VAULT_DIR -validate

./markdown-tools-cli -dir $VAULT_DIR -initfrontmatter -force
./markdown-tools-cli -dir $VAULT_DIR -validate

./markdown-tools-cli -dir $VAULT_DIR -include-unshared
./markdown-tools-cli -dir $VAULT_DIR -include-unshared -wikilinks
./markdown-tools-cli -dir $VAULT_DIR -include-unshared -backlinks
./markdown-tools-cli -dir $VAULT_DIR -include-unshared -manifest
./markdown-tools-cli -dir $VAULT_DIR -include-unshared -assets


mkdir test-site
./markdown-tools-cli -dir $VAULT_DIR -include-unshared -site-dir test-site
```

```sh
./markdown-tools-cli -dir examples -include-unshared # document JSON list
./markdown-tools-cli -dir examples -wikilinks        # wikilink graph JSON
./markdown-tools-cli -dir examples -backlinks        # incoming links JSON
./markdown-tools-cli -dir examples -manifest         # title/UUID/path directory JSON
./markdown-tools-cli -dir testdata/vault -validate   # structural problems
```

``` bash
# For Example
export VAULT_DIR=`~/Vault`

# Add frontmatter to all the markdown documents so they have a UUID
./markdown-tools-cli -dir $VAULT_DIR -initfrontmatter

# May require -f for force
./markdown-tools-cli -dir $VAULT_DIR -initfrontmatter -f

# Set share: true on every document in the directory, recursively.
./markdown-tools-cli -dir $VAULT_DIR -setshare -share=true

# Get the markdown directory as a JSON Struct
./markdown-tools-cli -dir $VAULT_DIR

# Get the wikilinks
./markdown-tools-cli -dir $VAULT_DIR -wikilinks

# Get the backlinks
./markdown-tools-cli -dir $VAULT_DIR -backlinks

# Publish backlinks files for documents and referenced asset hashes
./markdown-tools-cli -dir $VAULT_DIR -backlinks-dir site/backlinks

```

| Flag         | Default    | Description                                                    |
| ------------ | ---------- | -------------------------------------------------------------- |
| `-dir`       | `.`        | Directory to scan for markdown files                           |
| `-glob`   | `**/*.md`  | Glob pattern, relative to `-dir` (supports `**` recursion)     |
| `-out`       | *(stdout)* | Output file for the JSON object                                |
| `-idkey`     | `uuid`     | YAML front matter key holding the document UUID                |
| `-include-unshared`       | `false`    | Load every document; by default only `share: true` documents   |
| `-wikilinks` | `false`    | Output the wikilink graph instead of the document index        |
| `-backlinks` | `false`    | Output each document's incoming links instead of the index     |
| `-backlinks-dir` | *(unset)* | Write one backlinks file per document and one per referenced asset hash; implies `-backlinks` and hashes non-markdown files |
| `-assets`    | `false`    | Output the hashed non-markdown files instead of the index      |
| `-assets-dir`| *(unset)*  | Write hashed asset files; implies `-assets`                    |
| `-site-dir`  | *(unset)*  | Publish articles, frontmatter, assets, directory.json, and backlinks |
| `-id`        | *(unset)*  | With `-backlinks`, print only that document's file             |
| `-prune`     | `true`     | With `-backlinks-dir`, `-assets-dir`, or `-site-dir`, delete stale files |
| `-manifest`  | `false`    | Output a single JSON file of every processed document's `title`, `uuid`, and `path` |
| `-validate`| `false`    | Report broken front matter and duplicate/missing UUIDs          |
| `-check-duplicates` | `false`    | Report documents sharing a UUID, after writing the index       |
| `-fix-duplicates` | `false`    | Assign a fresh UUID to every document sharing one (prompts)    |
| `-initfrontmatter` | `false` | Add missing `uuid` and `share` keys. Existing values stay. Missing `share` defaults to `false`; `-share=true` fills only missing keys |
| `-setshare`  | `false`    | Set `share` on every matched document under `-dir` and add missing UUIDs. Requires `-share=true` or `-share=false` |
| `-share`     | *(unset)*  | `true` or `false`. With `-setshare`, written on every document. With `-initfrontmatter`, used only when `share` is missing |
| `-force`/`-F`| `false`    | Skip documents with broken front matter instead of aborting. With `-fix-frontmatter`, replace a block that still does not parse with a new uuid and `share: false` |
| `-quiet`/`-q`| `false`    | Print only the JSON, with no progress notices on stderr        |
| `-memusage`  | `false`    | Print an estimate of the memory the document slice occupies    |

## Share filtering

By default the CLI loads only documents whose front matter sets `share: true`.
Pass `-include-unshared` to load the whole vault.

```sh
./markdown-tools-cli -dir .        # only the shared half
./markdown-tools-cli -dir . -include-unshared   # every document
```

`share` accepts a JSON boolean, a quoted string, or anything
`strconv.ParseBool` understands (`share: true`, `share: "true"`, `share: 1`,
`share: TRUE`). Anything else does not load.

This differs from the library, where `markdownindexer.Options{}.Shared` is **off** by
default. The CLI opts into the shared filter; the library does not.

The structural commands mostly ignore the lens: `-validate` and `-fix-duplicates`
operate on the whole vault, so CI still sees problems in documents that are not
shared. `-check-duplicates` is the exception: it reports on what was indexed, so it
needs `-include-unshared` to see unshared documents.

`-initfrontmatter` and `-setshare` also rewrite every matched file before this
filter runs. Marking a folder shared is `-dir` pointed at that folder plus
`-setshare -share=true`; the write already includes documents whose `share` is
missing or false. `-include-unshared` only widens the JSON printed after the
write. `-setshare -share=false` updates the files and then prints `{}`.

## Backlinks

`-backlinks` outputs each document's incoming links. They are derived from the
wikilink graph: every resolved body `INTERNAL` edge whose target is a loaded
document. A `[[link]]` in front matter is a `FRONTMATTER_INTERNAL` edge and is
not a backlink; neither are unresolved targets, website links, tags, embeds, or
self-links.

```json
{
  "123e4567-e89b-12d3-a456-426614174000": {
    "document_id": "123e4567-e89b-12d3-a456-426614174000",
    "backlinks": [
      {
        "from_document_id": "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee",
        "from_name": "First Post",
        "from_relative_path": "a/b/post.md",
        "title": "the note",
        "label": "INTERNAL"
      }
    ]
  }
}
```

The object is keyed by the target's UUID. Every loaded document has an entry,
with an empty array when nothing links to it. `from_name` is the source's front
matter title, else its file name; entries sort by source name, then link title,
then source UUID.

`-id` prints a single document's file, the shape described by
[`backlinks.schema.json`](../../docs/backlinks.schema.json):

```sh
./markdown-tools-cli -dir testdata/vault -F -q -backlinks -id <uuid>
```

`-backlinks-dir` writes `site/backlinks/<uuid>.json` for each loaded document
and `site/backlinks/<sha256>.json` for each asset hash one of those documents
references, instead of printing. The flag hashes non-markdown files. `-backlinks`
on stdout does not, and that JSON stays the document map.

```sh
./markdown-tools-cli -dir testdata/vault -F -q -backlinks-dir site/backlinks
```

Each file is written atomically and only when its bytes change, so a repeat run
is cheap. `-prune` (on by default) removes regular `*.json` files in that
directory whose stem is neither a loaded document id nor a referenced asset
hash; point it at a dedicated folder, because anything else there is treated as
stale. Pass `-prune=false` to keep old files. An ID that cannot be a single
file name (a path separator, `..`, a control character) aborts the run: document
IDs come from front matter and must not steer the writer outside the directory.
A hash that is not 64 lowercase hex characters aborts the same way.

Both ends of a backlink come from the loaded document set, so the default share
filter never leaks an unshared document's title or path. `-include-unshared`
widens sources and targets together.

## Manifest

`-manifest` outputs one JSON file listing every processed document by title,
UUID, and path, ordered by path. It is the directory of the vault: enough to
turn an identifier into a readable name and a file location, without the bodies,
front matter, or content addresses that the document index carries.

```json
{
  "documents": [
    {
      "title": "Ada Lovelace",
      "uuid": "b2c3d4e5-2222-4b2d-9f3a-2a3f4e5d6c7b",
      "path": "People/ada-lovelace.md"
    },
    {
      "title": "CGFS Index",
      "uuid": "e5f6a7b8-5555-4e50-62d5-5d627a8f90ae",
      "path": "Projects/cgfs-index.md"
    }
  ]
}
```

`title` is the document's front matter `title` when that is a non-empty string,
otherwise its file name without `.md`; it is the same value as a backlink's
`from_name`. `path` is the same value as `relativePath` in the document index.
Documents with no UUID are omitted, and an empty result is `"documents": []`
rather than `null`.

```sh
# On stdout.
./markdown-tools-cli -dir testdata/vault -F -q -include-unshared -manifest

# As the single file a site serves.
./markdown-tools-cli -dir testdata/vault -F -q -include-unshared \
  -manifest -out site/manifest.json
```

The share filter applies, so the default run lists only `share: true`
documents and `-include-unshared` widens it. `-out` names the file and creates
nothing but the file itself, so its parent directory must already exist.
`-manifest` is mutually exclusive with `-wikilinks` and `-backlinks`. Duplicate
UUIDs appear as separate entries because the manifest describes the files that
exist; `-check-duplicates` is the flag for that fault. The shape is described by
[`directory.schema.json`](../../docs/directory.schema.json).

## Assets

`-assets` prints every hashed non-markdown file, keyed by relative path. It
turns on `HashAssets` in the indexer; a default document scan does not read
binaries. The hash is a hex sha256 of the file bytes.

```sh
./markdown-tools-cli -dir testdata/vault -F -q -assets
./markdown-tools-cli -dir testdata/vault -F -q -assets-dir site/assets
```

`-assets-dir` writes each file as `site/assets/<sha256>.<ext>`. `-prune`
applies. `-assets` is mutually exclusive with `-wikilinks`, `-backlinks`,
`-manifest`, and `-site-dir`. `-backlinks` output is unchanged: no `sha256`
field. Shape: [`assets.schema.json`](../../docs/assets.schema.json).

## Static site

`-site-dir` writes the fetchable tree from one scan:

```
site/
  directory.json
  articles/<uuid>.json
  frontmatter/<frontmatter_cid>.json
  assets/<sha256>.<ext>
  backlinks/<uuid>.json
  backlinks/<sha256>.json
```

```sh
markdown-tools-cli -dir ./notes -site-dir ./site
```

Article bodies have vault asset links rewritten to `assets/<sha256>.<ext>`.
Document wikilinks stay. Only assets referenced by published documents are
copied, so the share filter applies to binaries. Each of those hashes also has
`backlinks/<sha256>.json`. The host must send
`Access-Control-Allow-Origin` if an app on another origin will `fetch` these
files.

## Writing front matter

Two flags add or change front matter in place. Both walk every markdown file the
scan matches (`-glob`, recursively by default) under `-dir`. `-dir` is the
folder the write applies to. To mark one folder shared:

```sh
./markdown-tools-cli -dir notes/public -setshare -share=true
```

`-setshare` writes the `-share` value onto every matched document and adds a
UUID where one is missing. Existing UUIDs and the rest of each file's front
matter stay as they are. `-share` is required and accepts `true` or `false`
(anything `strconv.ParseBool` accepts).

```sh
# Set share: false on every document under notes/, recursively.
./markdown-tools-cli -dir notes -setshare -share=false
```

The rewrite runs before the share filter, so a document whose `share` is
missing or false is updated along with the rest. `-include-unshared` only
widens the JSON printed after the write. `-setshare -share=false` changes the
files and then prints `{}`.

`-initfrontmatter` adds what is missing and leaves existing values alone:

```sh
# Give every document a UUID and share: false if it is missing either.
./markdown-tools-cli -dir notes -initfrontmatter

# Same, but a missing share key becomes true. An existing share value stays put.
./markdown-tools-cli -dir notes -initfrontmatter -share=true
```

With `-initfrontmatter`, `-share` supplies the value for a missing `share` key.
A document that already has `share` is left alone. The write modes are mutually
exclusive with each other and with `-fix-duplicates` and `-fix-frontmatter`.

Writes are immediate and unconfirmed: run bulk changes on a copy or from version
control. A file that would not change is left byte-for-byte alone, so repeating
a command is safe. The first file with broken
front matter aborts the run; `-force` skips it. After the rewrite the CLI
rescans and writes JSON as usual. `-quiet` hides the `updated front matter`
lines and still prints that JSON.

## Document JSON list

The index as a JSON object keyed by each document's UUID:

```json
{
  "123e4567-e89b-12d3-a456-426614174000": {
    "relativePath": "a/b/post.md",
    "name": "post",
    "modifiedUnix": 1789506535,
    "metadata": { "uuid": "123e4567-...", "title": "First Post" },
    "frontmatter_cid": "baguqeerahjiyqryrbbr2bua3ymeh3gftge4erhaho4shqzpcrjwm6rrbqcaa",
    "raw_markdown": "# First Post\n\nHello from the first markdown file.",
    "raw_markdown_hash": "afb00ef5983c7babc20d3eb45871aa371ab15814e96a9fdc2bf978d9944ba527"
  }
}
```

| Field                | Description                                                     |
| -------------------- | --------------------------------------------------------------- |
| `relativePath`       | Path relative to `-dir`, always forward slashes                  |
| `name`               | File name without the `.md` extension                            |
| `modifiedUnix`       | Last modified, as a unix timestamp in seconds                    |
| `metadata`           | Front matter parsed from YAML and re-encoded as JSON              |
| `frontmatter_cid`    | CIDv1 (dag-json, sha2-256) of the front matter serialized as DAG-JSON |
| `raw_markdown`       | File content with the front matter block stripped out             |
| `raw_markdown_hash`  | Hex sha256 of `raw_markdown`                                      |

A document's identity is its UUID, not its path, so a renamed file keeps the
same key. Two documents sharing a UUID collapse into one entry (the later in
path order wins), which is what `-check-duplicates` exists to catch. Files with no front
matter are still indexed: `metadata` is `{}` and they land under the `""` key.

Output is deterministic. Front matter and edges are content addressed with
DAG-JSON, which sorts map keys, so two runs over the same vault produce
byte-identical JSON.

## Wikilink JSON list

`-wikilinks` outputs a JSON object of graph edges, keyed by the edge's CID — the
same content addressing as `frontmatter_cid`, so identical `[[links]]` collapse
to a single entry:

```json
{
  "baguqeera26xs3d6ohtxpvjcnhrscxhhl6royph3herettrphcdiugzwidx2q": {
    "label": "INTERNAL",
    "title": "post",
    "from_document_id": "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee",
    "to_document_id": "123e4567-e89b-12d3-a456-426614174000"
  }
}
```

| Field              | Description                                                                |
| ------------------ | -------------------------------------------------------------------------- |
| `label`            | `INTERNAL`, `URL`, `TAG`, `INTERNAL_ASSET`, `EXTERNAL_ASSET`, `EMBEDDED_MARKDOWN`, `FRONTMATTER_INTERNAL`, `FRONTMATTER_URL`, or `FRONTMATTER_TAG` |
| `title`            | The pipe alias, or the raw target when there is none. For a tag, the text without `#`. For a markdown link, the link text. For an image embed, the alt text. |
| `from_document_id` | UUID of the document holding the reference                                 |
| `to_document_id`   | The target's UUID when a wikilink or a markdown embed resolves in the index, otherwise the raw target. For a tag, the tag text. Assets keep the raw target. |

Body wikilinks that begin with a URL scheme (`https://`, `mailto:`, `ipfs://`)
are `URL`; every other body wikilink is `INTERNAL`. An inline `#tag` in the body
is `TAG`. Body embeds are their own labels: `![[target]]` and `![](destination)`
are `INTERNAL_ASSET` or `EXTERNAL_ASSET` by the same URL-scheme rule, and a
`![[target]]` with no extension or a `.md` extension is `EMBEDDED_MARKDOWN`.
The same shapes in front matter strings use the `FRONTMATTER_` labels, and an
inline markdown link is read only from front matter. Only documents with
a non-empty UUID produce edges. Section anchors (`[[target#section]]`) and
aliases (`[[target|alias]]`) are both understood.

## Checking the vault

`-validate` reports structural problems on stderr and exits non-zero, so it can
gate CI:

```sh
$ ./markdown-tools-cli -dir testdata/vault -validate

broken-frontmatter.md: broken front matter: parse front matter: yaml: line 1: did not find expected ',' or ']'
duplicate UUID 77679f2b-... -> duplicate-a.md, duplicate-b.md
error: vault check found 2 problem(s)
```

It reports front matter that fails to parse, UUIDs shared across documents, and
front matter missing the `-idkey`. Files with no front matter at all are
tolerated. When nothing is wrong it prints `vault check: ok` and exits zero.

`-check-duplicates` reports duplicate UUIDs while still writing the index. `-fix-duplicates`
goes further: it lists the colliding documents, asks for confirmation, and assigns
each one a fresh UUID, leaving the rest of every file's front matter untouched.
Anything but `y`/`yes` aborts without modifying a file.

## Broken front matter

By default the first file whose front matter fails to parse aborts the run and
names the file. Pass `-force` (or `-F`) to skip those files instead, logging one
line each and indexing the rest:

```sh
$ ./markdown-tools-cli -dir testdata/vault

error: vault/broken-frontmatter.md: parse front matter: yaml: line 1: did not find expected ',' or ']'

$ ./markdown-tools-cli -dir testdata/vault -force -include-unshared

skipping vault/broken-frontmatter.md: parse front matter: yaml: line 1: did not find expected ',' or ']'
```

`-force` also covers the output phase itself: a document that fails to serialize
is dropped and logged rather than aborting, so the JSON stays valid.

With `-fix-frontmatter`, `-force` does more than skip. A closed front matter
block that quoting cannot repair is deleted and rewritten as a new uuid and
`share: false`. The body stays. The command still prompts before it writes.
`-force` without `-fix-frontmatter` does not modify files. A block with no
closing `---` is still left untouched.

## Piping the JSON

Each skipped file is reported on stderr, so the JSON on stdout is already clean
and pipes into `jq` on its own. `-quiet` (or `-q`) drops those notices when you
would rather not see them:

```sh
$ markdown-tools-cli -dir . -include-unshared -force | jq '.[] | .name'
$ markdown-tools-cli -dir . -include-unshared -force -q | jq '.[] | .name'
```

`-quiet` suppresses progress notices only. A run that fails still says so on
stderr and still exits non-zero, and `-validate` still reports normally,
because there the report *is* the output.

## Examples

The commands below run against the two fixture trees in this repo:

- `testdata/vault/` — a realistic vault. Folders, people, projects, tags, both
  `INTERNAL` and `URL` wikilinks, a deliberately duplicated UUID pair
  (`duplicate-a.md`, `duplicate-b.md`), and one file with broken front matter
  (`broken-frontmatter.md`). Most examples use this, and pass `-F` to get past
  the broken file.
- `examples/` — four small files for the basics. Note it contains an
  intentional duplicate UUID, so `a/b/post.md` loses its key to
  `duplicate.md` and disappears from the index. Use `testdata/vault` when you
  want every file to appear.

Build the binary once and call it `markdown-tools-cli` below:

```sh
go build -o markdown-tools-cli .
```

### Basic index

```sh
# Every document, as JSON on stdout.
markdown-tools-cli -dir testdata/vault -F -include-unshared > vault.json

# Just the shared documents (the default).
markdown-tools-cli -dir testdata/vault -F > shared.json

# One file per pattern, relative to -dir.
markdown-tools-cli -dir testdata/vault -glob 'People/*.md' -F -include-unshared
```

### Jumping straight to jq

`-F` gets you past the broken file, `-q` keeps the notices off your terminal.
Together they give you clean JSON to work with:

```sh
# How many documents indexed.
markdown-tools-cli -dir testdata/vault -F -q -include-unshared | jq 'length'

# Every path.
markdown-tools-cli -dir testdata/vault -F -q -include-unshared | jq -r '.[].relativePath'

# Name, title, and tags as a table.
markdown-tools-cli -dir testdata/vault -F -q -include-unshared | jq -r '.[] | [.name, .metadata.title, (.metadata.tags|tostring)] | @tsv'
```

### `-F` on its own versus `-F -q`

The only difference is stderr. Both give identical stdout:

```sh
# You see: skipping vault/broken-frontmatter.md: parse front matter: ...
markdown-tools-cli -dir testdata/vault -F -include-unshared | jq 'length'

# You see nothing; stdout is the same 24 documents.
markdown-tools-cli -dir testdata/vault -F -q -include-unshared | jq 'length'
```

`-F` alone is right when you want to know a file was skipped. `-F -q` is right
when you are piping. To keep the notice but still capture it:

```sh
markdown-tools-cli -dir testdata/vault -F -include-unshared 2>skipped.txt | jq 'length'
```

### Querying front matter

Front matter arrives under `metadata`, as whatever the YAML was. Because vaults
disagree about shapes, defensive `jq` tends to pay off:

```sh
# Titles, sorted. The select drops files with no front matter at all, whose
# title comes through as null.
markdown-tools-cli -dir testdata/vault -F -q -include-unshared | jq -r '[.[] | select(.metadata.title) | .metadata.title] | sort | .[]'

# One document by title.
markdown-tools-cli -dir testdata/vault -F -q -include-unshared | jq -r 'to_entries[] | select(.value.metadata.title == "Ada Lovelace") | .key'

# Slug built from the title.
markdown-tools-cli -dir testdata/vault -F -q -include-unshared | jq -r '.[] | select(.metadata.title) | .metadata.title | ascii_downcase | gsub(" "; "-")'

# Drafts, and anything unpublished.
markdown-tools-cli -dir testdata/vault -F -q -include-unshared | jq -r '.[] | select(.metadata.draft == true) | .relativePath'
markdown-tools-cli -dir testdata/vault -F -q -include-unshared | jq -r '.[] | select(.metadata.published == false) | .relativePath'

# Tags written as a YAML list and as a comma-separated string, folded together.
markdown-tools-cli -dir testdata/vault -F -q -include-unshared | jq -r '[.[] | select(.metadata.tags) | .metadata.tags | if type == "array" then .[] else (gsub(", *";"\n") | split("\n")) end] | flatten | map(select(length > 0)) | unique | sort | .[]'
```

`author` has the same problem: some files write a string, some a mapping.

```sh
markdown-tools-cli -dir testdata/vault -F -q -include-unshared | jq -r '[.[] | select(.metadata.author) | .metadata.author | if type == "object" then .name else . end] | unique | sort | .[]'
```

### Finding what changed

Front matter is content addressed, so its CID changes exactly when the front
matter does. That makes the index a cheap "what did I touch" check:

```sh
# Front matter CID per document, truncated for reading.
markdown-tools-cli -dir testdata/vault -F -q -include-unshared | jq -r '.[] | [.relativePath, .frontmatter_cid[0:12]] | @tsv'

# Documents edited since a given unix timestamp.
markdown-tools-cli -dir testdata/vault -F -q -include-unshared | jq -r --argjson cutoff 1789000000 '.[] | select(.modifiedUnix > $cutoff) | .relativePath'
```

### Walking the wikilink graph

```sh
# Every edge as a readable line.
markdown-tools-cli -dir testdata/vault -F -q -include-unshared -wikilinks | jq -r '.[] | "\(.from_document_id[0:8]) -> \(.to_document_id[0:8])  \(.title)"'

# Internal edges only; drop the URL ones.
markdown-tools-cli -dir testdata/vault -F -q -include-unshared -wikilinks | jq -r '.[] | select(.label == "INTERNAL") | .title'

# Aliases that resolve: the title is the pipe alias, not the target.
markdown-tools-cli -dir testdata/vault -F -q -include-unshared -wikilinks | jq -r '.[] | select(.title | test("index"; "i")) | .title'

# The most-linked-to documents, as a backlink count.
markdown-tools-cli -dir testdata/vault -F -q -include-unshared -wikilinks | jq -r '[.[] | select(.label == "INTERNAL") | .to_document_id] | group_by(.) | map({id: .[0], n: length}) | sort_by(-.n) | .[0:5][] | "\(.n)\t\(.id)"'

# Documents nothing links to.
markdown-tools-cli -dir testdata/vault -F -q -include-unshared -wikilinks > edges.json
markdown-tools-cli -dir testdata/vault -F -q -include-unshared | jq -r --slurpfile g edges.json '.[] | .key as $me | select([$g[0][] | select(.from_document_id == $me)] | length == 0) | .value.relativePath'
```

### Publishing backlinks

```sh
# Incoming links per document, keyed by target UUID.
markdown-tools-cli -dir testdata/vault -F -q -include-unshared -backlinks | jq -r 'to_entries[] | "\(.value.document_id)  \(.value.backlinks | length)"'

# One document's file, ready to serve.
markdown-tools-cli -dir testdata/vault -F -q -include-unshared -backlinks -id <uuid>

# The whole tree: one file per document, and one per referenced asset hash.
markdown-tools-cli -dir testdata/vault -F -q -include-unshared -backlinks-dir site/backlinks
find site/backlinks -name '*.json' | wc -l
```

### Publishing a manifest

```sh
# The vault's directory as one file, ready to serve at a fixed path.
mkdir -p site
markdown-tools-cli -dir testdata/vault -F -q -include-unshared \
  -manifest -out site/manifest.json

# Readable title -> path pairs.
jq -r '.documents[] | "\(.title)\t\(.path)"' site/manifest.json

# Resolve a UUID back to its file.
jq -r '.documents[] | select(.uuid == "b2c3d4e5-2222-4b2d-9f3a-2a3f4e5d6c7b") | .path' site/manifest.json

# One line per top-level folder.
jq -r '.documents[].path | split("/")[0]' site/manifest.json | sort | uniq -c
```

### Finding duplicates

`-check-duplicates` reports them after writing the index, and exits non-zero, so it
works in CI. Pass `-include-unshared`: it runs *after* the share filter, so without it the
collisions are filtered out before it ever sees them.

```sh
# Reports the deliberate duplicate-a/duplicate-b pair. Exits 1.
markdown-tools-cli -dir testdata/vault -F -check-duplicates -include-unshared > /dev/null

# Which UUIDs collide.
markdown-tools-cli -dir testdata/vault -F -check-duplicates -include-unshared 2>&1 >/dev/null | grep '^duplicate UUID'
```

`-fix-duplicates` is the opposite: it works on the whole vault regardless of the
filter, because a collision between two unshared documents is still a collision
worth fixing. It rewrites front matter in place, so run it on a copy.

```sh
cp -r testdata/vault /tmp/scratch
markdown-tools-cli -dir /tmp/scratch -fix-duplicates -F     # prompts; y/yes proceeds
markdown-tools-cli -dir /tmp/scratch -check-duplicates -F -include-unshared # now clean
```

### Checking the vault

`-q` changes nothing here, because the report goes to stderr and is the output:

```sh
markdown-tools-cli -dir testdata/vault -validate
echo "exit=$?"        # 1, the vault has problems

# In CI: fail the build on a broken vault.
markdown-tools-cli -dir testdata/vault -validate || exit 1

# Only ask whether the vault is clean.
markdown-tools-cli -dir testdata/vault -validate 2>&1 | grep -q 'vault check: ok' && echo clean
```

### Writing somewhere other than stdout

`-out` takes the JSON off your terminal, which is handy when a document body is
large:

```sh
markdown-tools-cli -dir testdata/vault -F -q -include-unshared -out vault.json

# Then query the file directly.
jq -r '.[].name' vault.json | sort
```

### A custom UUID key

Vaults that key documents on something other than `uuid`:

```sh
markdown-tools-cli -dir . -F -q -include-unshared -idkey id
markdown-tools-cli -dir . -F -q -include-unshared -idkey id | jq -r 'to_entries[] | "\(.key)  \(.value.relativePath)"'
```

### Memory footprint

Useful when a vault is large enough to wonder.

```sh
markdown-tools-cli -dir testdata/vault -F -include-unshared -memusage > /dev/null
```

## Library dependencies

```go
require (
	github.com/dentropy/markdown-indexer/libs/markdown-indexer v0.0.0
	github.com/dentropy/markdown-indexer/libs/markdown-tools v0.0.0
)
```

The read-only package is reached through `markdownindexer`:

```go
import "github.com/dentropy/markdown-indexer/libs/markdown-indexer"

idx, err := markdownindexer.Scan(dir, markdownindexer.Options{})
```

The write package is reached through `markdowntools`:

```go
import "github.com/dentropy/markdown-indexer/libs/markdown-tools"

changed, err := markdowntools.SetShare(idx, dir, "uuid", false)
```

Both sibling modules are resolved with local `replace` directives during
development. Those directives are ignored when a module is consumed as a
dependency.

## Test

This module depends on both sibling libraries, so build it in module mode from
its own directory:

```sh
go test ./...
```

Manual verification steps are in [MANUAL-TESTING.md](MANUAL-TESTING.md).

## Layout

```
main.go              flags, orchestration, prompts, share filtering, backlinks, manifest, JSON encoding
main_test.go         the tests
examples/            four small files, including a deliberate duplicate UUID
testdata/            a realistic vault, used by the tests and most examples
MANUAL-TESTING.md    manual verification steps
```