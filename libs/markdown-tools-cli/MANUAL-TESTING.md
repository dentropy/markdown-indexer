#### Determinism

The index is content addressed, so two runs over the same vault must produce
byte-identical output. This is the property most worth checking by hand.

``` bash
./markdown-tools-cli -dir testdata -force -all > /tmp/run1.json
./markdown-tools-cli -dir testdata -force -all > /tmp/run2.json
diff /tmp/run1.json /tmp/run2.json && echo "documents: stable"

./markdown-tools-cli -dir testdata -force -wikilinks -all > /tmp/wl1.json
./markdown-tools-cli -dir testdata -force -wikilinks -all > /tmp/wl2.json
diff /tmp/wl1.json /tmp/wl2.json && echo "wikilinks: stable"
```

#### Share filtering

Every operation loads only documents whose front matter sets `share: true`
unless `-all` is passed. Note `-force` throughout: `testdata/vault/` holds a
deliberately broken file, and without `-force` it aborts the run.

``` bash
# The shared half only.
./markdown-tools-cli -dir testdata -force | jq -r 'keys[]'

# The whole vault.
./markdown-tools-cli -dir testdata -force -all | jq -r 'keys[]'
```

`testdata/no-frontmatter.md` has no front matter at all, so it appears only under
`-all`, keyed by the empty string.

#### Wikilink graph

``` bash
./markdown-tools-cli -dir testdata -force -wikilinks -all | jq -r 'to_entries[] | "\(.value.label)\t\(.value.title)\t\(.value.to_document_id)"'
```

Edges are keyed by content address, so identical `[[links]]` collapse to one
entry. Unresolved targets keep their raw text as `to_document_id`.

#### Backlinks

Backlinks are derived from the graph, so every loaded document gets an entry,
empty when nothing links to it. Run with `-include-unshared` so the fixture's
shared documents are not the only sources.

``` bash
# Incoming links keyed by target UUID.
./markdown-tools-cli -dir testdata -force -backlinks -include-unshared | jq -r 'to_entries[] | "\(.value.document_id)\t\(.value.backlinks | length)"'

# One document's published file.
./markdown-tools-cli -dir testdata -force -backlinks -include-unshared -id <uuid>

# Publish a tree, then repeat to confirm nothing changes.
./markdown-tools-cli -dir testdata -force -backlinks -include-unshared -backlinks-dir /tmp/backlinks
./markdown-tools-cli -dir testdata -force -backlinks -include-unshared -backlinks-dir /tmp/backlinks
find /tmp/backlinks -name '*.json' | wc -l
```

An unlinked document's file must contain `"backlinks": []`, and a front matter
`[[link]]` must not appear: only body links are backlinks.

``` bash
jq 'select(.backlinks == [])' /tmp/backlinks/*.json
```

#### Manifest

One JSON file listing every processed document by title, UUID, and path, ordered
by path. It is the shape to publish at a fixed site path.

``` bash
# The directory of the whole fixture vault.
./markdown-tools-cli -dir testdata/vault -F -include-unshared -manifest

# Served as one file.
./markdown-tools-cli -dir testdata/vault -F -q -include-unshared -manifest -out /tmp/manifest.json
jq -r '.documents[] | "\(.uuid)\t\(.path)"' /tmp/manifest.json

# Stable across runs, like every other output.
./markdown-tools-cli -dir testdata/vault -F -q -include-unshared -manifest > /tmp/m1.json
./markdown-tools-cli -dir testdata/vault -F -q -include-unshared -manifest > /tmp/m2.json
diff /tmp/m1.json /tmp/m2.json && echo "manifest: stable"
```

Expect one entry per identified document, including the deliberate
`duplicate-a.md` / `duplicate-b.md` UUID twice: a manifest lists the files that
exist. Documents with no UUID are absent, and a vault with none gives
`"documents": []`.

#### Vault check

Reports structural problems and exits non-zero, which is what makes it usable as
a CI gate.

``` bash
./markdown-tools-cli -dir testdata/vault -vaultcheck
echo "exit=$?"
```

Expect two problems: broken front matter in `broken-frontmatter.md`, and the
UUID shared by `duplicate-a.md` and `duplicate-b.md`. A clean vault prints
`vault check: ok` and exits zero.

#### Duplicate detection and repair

Both need `-force` on this fixture, for the same reason as above.

``` bash
# Report duplicates, still writing the index.
./markdown-tools-cli -dir testdata/vault -checkdups -force -all
echo "exit=$?"

# Assign a fresh UUID to every document sharing one. Answers anything but
# y/yes abort without touching a file.
```

`testdata/vault` is checked into git, so run `-stripdups` on a copy:

``` bash
cp -r testdata/vault /tmp/strip-scratch
echo y | ./markdown-tools-cli -dir /tmp/strip-scratch -stripdups -force
./markdown-tools-cli -dir /tmp/strip-scratch -vaultcheck
```

The duplicate is gone, but the command still exits 1: `broken-frontmatter.md` is
still broken. Check that the duplicate line specifically has disappeared.

#### Quoting broken front matter

`-fix-frontmatter` quotes plain scalars that contain `: `, which is the usual
reason YAML rejects a title. It prompts like `-fix-duplicates`. The fixture's
`broken-frontmatter.md` is an unclosed `[` and cannot be quoted; use a scratch
file with a colon-space title instead.

``` bash
mkdir -p /tmp/quote-scratch
printf '%s\n' '---' 'title: Telegraf: metrics collector' 'share: true' '---' '' 'Body.' > /tmp/quote-scratch/telegraf.md
echo y | ./markdown-tools-cli -dir /tmp/quote-scratch -fix-frontmatter
./markdown-tools-cli -dir /tmp/quote-scratch -validate
```

Expect `title: "Telegraf: metrics collector"` on disk and `vault check: ok`.
A second run should print `nothing to fix` and leave the bytes alone.

A closed block that quoting cannot repair, such as a leftover `<<<<<<< HEAD`
line, stays broken unless `-F` is also set. `-F` then replaces that whole
block with a new uuid and `share: false`, after the same prompt. The body
stays. Declining the prompt writes nothing. `-F` without `-fix-frontmatter`
still only skips the file.

``` bash
mkdir -p /tmp/reset-scratch
printf '%s\n' '---' '<<<<<<< HEAD' 'uuid: ca9005ee-829b-4f8f-8f9a-9acb063fff4f' 'share: false' '---' '' 'Body stays.' > /tmp/reset-scratch/conflict.md
echo y | ./markdown-tools-cli -dir /tmp/reset-scratch -fix-frontmatter -F -include-unshared
./markdown-tools-cli -dir /tmp/reset-scratch -validate
```

#### Writing front matter

Both write modes modify files in place, so use a scratch copy. `-initfrontmatter`
fills gaps without touching existing values; `-setshare -share=true` or
`-share=false` sets the permission on every matched document and still adds
missing UUIDs. The write runs before the share filter, so unshared files are
included without `-include-unshared`.

``` bash
cp -r testdata/vault /tmp/frontmatter-scratch

# Add missing uuid/share; only files with front matter can be read without -force.
./markdown-tools-cli -dir /tmp/frontmatter-scratch -initfrontmatter -force -q > /dev/null

# Set share: true on the folder, recursively.
./markdown-tools-cli -dir /tmp/frontmatter-scratch -setshare -share=true -force -q > /dev/null

# Force every matched document private, recursively.
./markdown-tools-cli -dir /tmp/frontmatter-scratch -setshare -share=false -force -q > /dev/null

# Every document is private now, so the default share filter loads nothing.
# The files on disk were still updated. -include-unshared would print them.
./markdown-tools-cli -dir /tmp/frontmatter-scratch -force | jq 'length'
```

Repeat `-setshare` and confirm the files are byte-identical (the command skips
unchanged files):

``` bash
cp -r /tmp/frontmatter-scratch /tmp/frontmatter-before
./markdown-tools-cli -dir /tmp/frontmatter-scratch -setshare -share=false -force -q > /dev/null
diff -r /tmp/frontmatter-before /tmp/frontmatter-scratch && echo "front matter: stable"
```

#### Broken front matter

By default the first broken file aborts the run. `-force` skips it and logs a
line per file.

``` bash
# Aborts.
./markdown-tools-cli -dir testdata/vault; echo "exit=$?"

# Skips and carries on.
./markdown-tools-cli -dir testdata/vault -force -all | jq -r 'keys[]'
```

#### Quiet output

Each skipped file is reported on stderr, so stdout is clean JSON without any
extra flags. `-quiet` (`-q`) silences the notices.

``` bash
# The notice is on stderr, so this already works.
./markdown-tools-cli -dir testdata -force -all | jq -r 'keys | length'

# Same result, no notice.
./markdown-tools-cli -dir testdata -force -all -q | jq -r 'keys | length'

# Nothing at all on stderr under -q.
./markdown-tools-cli -dir testdata -force -all -q 2>&1 >/dev/null | wc -c
```

Check the three cases that `-q` must not break. A fatal error still fails, with
the file named:

``` bash
./markdown-tools-cli -dir testdata/vault -q; echo "exit=$?"
```

`-vaultcheck` still reports, because its report is the output:

``` bash
./markdown-tools-cli -dir testdata/vault -vaultcheck -q; echo "exit=$?"
```

#### Assets and site

``` bash
./markdown-tools-cli -dir testdata/vault -F -q -assets | jq 'keys | length'
./markdown-tools-cli -dir testdata/vault -F -q -assets-dir /tmp/md-assets
./markdown-tools-cli -dir testdata/vault -F -q -site-dir /tmp/md-site
ls /tmp/md-site/articles /tmp/md-site/backlinks /tmp/md-site/frontmatter
```

`-backlinks` JSON must not grow a `sha256` field.

#### Memory estimate

``` bash
./markdown-tools-cli -dir testdata -all -memusage > /dev/null
```