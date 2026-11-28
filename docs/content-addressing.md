# Content addressing

Front matter and edges are hashed the same way: a CIDv1 over DAG-JSON, with a
sha2-256 multihash. An edge is *keyed* by its address in `Index.Edges`; front
matter *carries* its address in `Document.FrontmatterCID`.

Identical input always yields the same address, and DAG-JSON canonicalizes map
ordering, so two front matter blocks that differ only in key order share an
address. A tag edge is addressed the same way as a wikilink: its preimage is
the edge JSON, so the address covers the label `TAG` and the tag text as
written. A front matter edge is addressed the same way. Its label is
`FRONTMATTER_INTERNAL`, `FRONTMATTER_URL`, or `FRONTMATTER_TAG`, so it does
not share an address with a body edge for the same target. The label is part
of that preimage, so a body `URL` edge does not keep the address a `WEBSITE`
edge had. `RawMarkdownHash` is a plain hex sha256 of the body, not an IPLD
address — it identifies content, but it is not a CID and is not used as a key.
`Asset.SHA256` is the same kind of hash of a non-markdown file's bytes, and is
likewise not a CID. Assets are only hashed when `Options.HashAssets` is set.

The same addresses show up as keys and fields when the index leaves this package
as JSON; the shapes are in [JSON schema](json-schema.md).

Back to the [README](../libs/markdown-indexer/README.md).
