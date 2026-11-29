# Asset backlinks are published beside document backlinks, keyed by hash

A published asset needs the same "who points here" file a document already has.
The file is `backlinks/<sha256>.json`. The hash is the asset's content identity,
so a rename does not change the filename, and two vault paths with the same
bytes share one file. The hash stays off the edge: putting it there would change
edge content addresses (ADR 0005). The links are derived on read, the same way
document backlinks are (ADR 0003).

Only a hash that a document in the caller's set actually resolves to gets a
file. An empty file per hashed asset was rejected: an unreferenced binary is not
copied to the site, and publishing its hash would leak a file the share filter
is supposed to hide. A separate directory was rejected because a renderer
already fetches `backlinks/<id>.json` for incoming links, and a sha256 does not
collide with a UUID.
