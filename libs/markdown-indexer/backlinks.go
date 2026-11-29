package markdownindexer

import "sort"

// Backlink is one resolved body wikilink arriving at a document. It is one
// entry in that document's published backlinks file.
type Backlink struct {
	// FromDocumentID is the UUID of the source document, the one holding the
	// wikilink.
	FromDocumentID string `json:"from_document_id"`

	// FromName is the source document's display title: its front matter title
	// when it has one, otherwise its file name.
	FromName string `json:"from_name"`

	// FromRelativePath is the source document's path relative to the vault
	// root, always with forward slashes.
	FromRelativePath string `json:"from_relative_path"`

	// Title is the link's display text: the pipe alias when the wikilink has
	// one, otherwise the raw target text. For an image embed it is the alt
	// text, or the destination when the alt text is empty.
	Title string `json:"title"`

	// Label is INTERNAL on a document backlink and INTERNAL_ASSET on an
	// asset backlink.
	Label string `json:"label"`
}

// Backlinks is the incoming links for one document, the shape published at
// backlinks/<document_id>.json. Every document with a non-empty UUID has an
// entry, and Backlinks is an empty slice rather than nil when nothing links to
// it.
type Backlinks struct {
	// DocumentID is the UUID of the document these are backlinks for. It is
	// also the file name.
	DocumentID string `json:"document_id"`

	// Backlinks holds the incoming links, sorted by source title, then link
	// title, then source UUID.
	Backlinks []Backlink `json:"backlinks"`
}

// Backlinks derives the incoming links for every document in the index, keyed
// by the target document's UUID. It reads Index.Edges; use BuildBacklinks for
// documents held somewhere other than an index.
func (ix *Index) Backlinks() map[string]Backlinks {
	return buildBacklinks(ix.Documents, ix.Edges)
}

// BuildBacklinks derives the incoming links for every document from the
// documents alone, the same way BuildEdges builds a graph without a vault
// walk. It exists for callers holding documents from somewhere else, such as a
// database read-back.
func BuildBacklinks(docs []Document) map[string]Backlinks {
	return buildBacklinks(docs, buildGraph(docs))
}

// buildBacklinks keeps the resolved body INTERNAL edges whose source and
// target are both indexed documents with a UUID, drops self-links, and sorts
// each document's entries. Every indexed document gets an entry, so a document
// nothing links to still publishes an empty array.
func buildBacklinks(docs []Document, edges map[string]Edge) map[string]Backlinks {
	// Documents are ordered by relative path, so a duplicated UUID
	// deterministically resolves to the greatest path, matching Index.ByUUID.
	byID := make(map[string]Document, len(docs))
	for _, d := range docs {
		if d.ID == "" {
			continue
		}
		byID[d.ID] = d
	}

	out := make(map[string]Backlinks, len(byID))
	for id := range byID {
		out[id] = Backlinks{DocumentID: id, Backlinks: []Backlink{}}
	}
	if edges == nil {
		return out
	}

	for _, e := range edges {
		if e.Label != labelInternal || e.FromDocumentID == "" || e.ToDocumentID == "" {
			continue
		}
		if e.FromDocumentID == e.ToDocumentID {
			continue
		}
		from, ok := byID[e.FromDocumentID]
		if !ok {
			continue
		}
		entry, ok := out[e.ToDocumentID]
		if !ok {
			continue
		}
		entry.Backlinks = append(entry.Backlinks, Backlink{
			FromDocumentID:   e.FromDocumentID,
			FromName:         from.DisplayName(),
			FromRelativePath: from.RelativePath,
			Title:            e.Title,
			Label:            labelInternal,
		})
		out[e.ToDocumentID] = entry
	}

	for id, entry := range out {
		sortBacklinks(entry.Backlinks)
		out[id] = entry
	}
	return out
}

// AssetBacklinks is the incoming links for one hashed asset, the shape
// published at backlinks/<sha256>.json. A hash is present only when at least
// one document in the caller's set resolves to it. Backlinks is an empty
// slice rather than nil.
type AssetBacklinks struct {
	// SHA256 is the hex sha256 of the asset bytes. It is also the file name.
	SHA256 string `json:"sha256"`

	// Backlinks holds the incoming links, sorted by source title, then link
	// title, then source UUID.
	Backlinks []Backlink `json:"backlinks"`
}

// AssetBacklinks derives the incoming links for every referenced asset hash
// in the index. It rebuilds edges from Index.Documents, so a filtered
// document slice cannot leak a source that was scanned and then dropped.
func (ix *Index) AssetBacklinks() map[string]AssetBacklinks {
	if ix == nil {
		return BuildAssetBacklinks(nil, nil)
	}
	return BuildAssetBacklinks(ix.Documents, ix.Assets)
}

// BuildAssetBacklinks derives asset backlinks from documents and assets
// alone, the same way BuildBacklinks builds document backlinks without a
// vault walk. Hashes that no document resolves to are omitted. A nil or
// empty asset list returns an empty map.
func BuildAssetBacklinks(docs []Document, assets []Asset) map[string]AssetBacklinks {
	return buildAssetBacklinks(docs, assets, buildGraph(docs))
}

// buildAssetBacklinks keeps body edges that resolve to an indexed asset.
// INTERNAL_ASSET covers embeds and markdown images. INTERNAL_MISSING covers
// a body wikilink that did not resolve to a document and does resolve to an
// asset. A wikilink that resolved to a document stays a document backlink.
func buildAssetBacklinks(docs []Document, assets []Asset, edges map[string]Edge) map[string]AssetBacklinks {
	out := map[string]AssetBacklinks{}
	if len(assets) == 0 || len(edges) == 0 {
		return out
	}

	// Documents are ordered by relative path, so a duplicated UUID
	// deterministically resolves to the greatest path, matching Index.ByUUID.
	byID := make(map[string]Document, len(docs))
	for _, d := range docs {
		if d.ID == "" {
			continue
		}
		byID[d.ID] = d
	}
	ix := &Index{Assets: assets}

	for _, e := range edges {
		if e.Label != labelInternalAsset && e.Label != labelInternalMissing {
			continue
		}
		if e.FromDocumentID == "" || e.ToDocumentID == "" {
			continue
		}
		from, ok := byID[e.FromDocumentID]
		if !ok {
			continue
		}
		asset, err := ix.ResolveAsset(e.ToDocumentID, from.RelativePath)
		if err != nil || !sha256Hex(asset.SHA256) {
			continue
		}
		entry := out[asset.SHA256]
		entry.SHA256 = asset.SHA256
		entry.Backlinks = append(entry.Backlinks, Backlink{
			FromDocumentID:   e.FromDocumentID,
			FromName:         from.DisplayName(),
			FromRelativePath: from.RelativePath,
			Title:            e.Title,
			Label:            labelInternalAsset,
		})
		out[asset.SHA256] = entry
	}

	for hash, entry := range out {
		if entry.Backlinks == nil {
			entry.Backlinks = []Backlink{}
		}
		sortBacklinks(entry.Backlinks)
		out[hash] = entry
	}
	return out
}

// sha256Hex reports whether s is 64 lowercase hex characters.
func sha256Hex(s string) bool {
	if len(s) != 64 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

func sortBacklinks(links []Backlink) {
	sort.SliceStable(links, func(i, j int) bool {
		a, b := links[i], links[j]
		if a.FromName != b.FromName {
			return a.FromName < b.FromName
		}
		if a.Title != b.Title {
			return a.Title < b.Title
		}
		return a.FromDocumentID < b.FromDocumentID
	})
}
