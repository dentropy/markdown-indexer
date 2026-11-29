package markdowntools

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/dentropy/markdown-indexer/libs/markdown-indexer"
)

// BacklinksOptions controls how WriteBacklinks publishes a backlinks tree.
type BacklinksOptions struct {
	// Prune removes regular *.json files in the target directory that do not
	// belong to the set. The directory is treated as owned by the caller:
	// anything else in it, and every subdirectory, is left alone. The set is
	// the document ids plus Assets.
	Prune bool

	// Assets are incoming links for hashed assets, written as <sha256>.json
	// in the same directory as the document files. Nil writes no asset files.
	// With Prune, a hash file is kept only when its stem is a key here.
	Assets map[string]markdownindexer.AssetBacklinks
}

// WriteBacklinks writes one JSON file per document into dir, named
// <document_id>.json, and one JSON file per asset hash in opts.Assets, named
// <sha256>.json. The map key is authoritative: it becomes both the file name
// and the id field in the file, and a nil Backlinks slice is written as an
// empty array.
//
// Files are written atomically and only when their bytes change, so repeating
// the call leaves mtimes alone. With Prune, regular *.json files in dir whose
// stem is neither a document id nor an asset hash are removed after the
// writes succeed; a directory with an empty set therefore ends up empty.
//
// Every document ID and every hash is validated before anything is written.
// An ID that cannot be a single file name (empty, ".", "..", a path
// separator, a drive colon, or a control character) fails the whole call and
// leaves the directory untouched. A hash that is not 64 lowercase hex
// characters fails the same way. A key that is both a document id and a hash
// fails the call too. IDs come from front matter, so a vault must not be
// able to steer the writer outside dir.
//
// It returns the file names written and removed, both sorted.
func WriteBacklinks(backlinks map[string]markdownindexer.Backlinks, dir string, opts BacklinksOptions) (written, removed []string, err error) {
	if strings.TrimSpace(dir) == "" {
		return nil, nil, errors.New("backlinks directory must not be empty")
	}

	ids := make([]string, 0, len(backlinks))
	for id := range backlinks {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	hashes := make([]string, 0, len(opts.Assets))
	for hash := range opts.Assets {
		hashes = append(hashes, hash)
	}
	sort.Strings(hashes)

	var invalidIDs []string
	for _, id := range ids {
		if err := checkBacklinkID(id); err != nil {
			invalidIDs = append(invalidIDs, fmt.Sprintf("%q (%v)", id, err))
		}
	}
	var invalidHashes []string
	for _, hash := range hashes {
		if !validAssetHash(hash) {
			invalidHashes = append(invalidHashes, fmt.Sprintf("%q", hash))
			continue
		}
		if err := checkBacklinkID(hash); err != nil {
			invalidHashes = append(invalidHashes, fmt.Sprintf("%q (%v)", hash, err))
		}
	}
	if len(invalidIDs) > 0 || len(invalidHashes) > 0 {
		var parts []string
		if len(invalidIDs) > 0 {
			parts = append(parts, "invalid backlink document id(s): "+strings.Join(invalidIDs, ", "))
		}
		if len(invalidHashes) > 0 {
			parts = append(parts, "invalid asset backlink hash(es): "+strings.Join(invalidHashes, ", "))
		}
		return nil, nil, errors.New(strings.Join(parts, "; "))
	}

	var collisions []string
	for _, hash := range hashes {
		if _, ok := backlinks[hash]; ok {
			collisions = append(collisions, hash)
		}
	}
	if len(collisions) > 0 {
		return nil, nil, fmt.Errorf("backlink id(s) are both a document id and an asset hash: %s", strings.Join(collisions, ", "))
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, nil, fmt.Errorf("create backlinks directory: %w", err)
	}

	for _, id := range ids {
		entry := backlinks[id]
		entry.DocumentID = id
		if entry.Backlinks == nil {
			entry.Backlinks = []markdownindexer.Backlink{}
		}
		data, err := json.MarshalIndent(entry, "", "  ")
		if err != nil {
			return written, nil, fmt.Errorf("encode backlinks for %s: %w", id, err)
		}
		data = append(data, '\n')
		wrote, err := writeIfChanged(filepath.Join(dir, id+".json"), data)
		if err != nil {
			return written, nil, err
		}
		if wrote {
			written = append(written, id+".json")
		}
	}

	for _, hash := range hashes {
		entry := opts.Assets[hash]
		entry.SHA256 = hash
		if entry.Backlinks == nil {
			entry.Backlinks = []markdownindexer.Backlink{}
		}
		data, err := json.MarshalIndent(entry, "", "  ")
		if err != nil {
			return written, nil, fmt.Errorf("encode asset backlinks for %s: %w", hash, err)
		}
		data = append(data, '\n')
		wrote, err := writeIfChanged(filepath.Join(dir, hash+".json"), data)
		if err != nil {
			return written, nil, err
		}
		if wrote {
			written = append(written, hash+".json")
		}
	}
	sort.Strings(written)

	if !opts.Prune {
		return written, nil, nil
	}
	keep := make(map[string]struct{}, len(ids)+len(hashes))
	for _, id := range ids {
		keep[id] = struct{}{}
	}
	for _, hash := range hashes {
		keep[hash] = struct{}{}
	}
	removed, err = pruneBacklinks(dir, keep)
	if err != nil {
		return written, removed, err
	}
	return written, removed, nil
}

// validAssetHash reports whether s is 64 lowercase hex characters, the
// published name of an asset backlink file.
func validAssetHash(s string) bool {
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

// writeIfChanged writes data to path when the file is missing or different.
func writeIfChanged(path string, data []byte) (bool, error) {
	existing, err := os.ReadFile(path)
	switch {
	case err == nil && bytes.Equal(existing, data):
		return false, nil
	case err != nil && !errors.Is(err, os.ErrNotExist):
		return false, fmt.Errorf("read %s: %w", path, err)
	}
	if err := writeFileAtomic(path, data); err != nil {
		return false, err
	}
	return true, nil
}

// checkBacklinkID rejects an ID that cannot be one file name inside a single
// directory.
func checkBacklinkID(id string) error {
	switch id {
	case "":
		return errors.New("empty")
	case ".", "..":
		return errors.New("not a file name")
	}
	if strings.ContainsAny(id, `/\:`) {
		return errors.New("contains a path separator or colon")
	}
	for _, r := range id {
		if r < 0x20 || r == 0x7f {
			return errors.New("contains a control character")
		}
	}
	if filepath.Base(id) != id {
		return errors.New("contains a path separator")
	}
	return nil
}

// writeFileAtomic writes data to a temporary file in path's directory and
// renames it into place, so a reader never sees a partial file.
func writeFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".backlinks-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp file in %s: %w", dir, err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("write %s: %w", tmpName, err)
	}
	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		return fmt.Errorf("chmod %s: %w", tmpName, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close %s: %w", tmpName, err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("rename %s: %w", path, err)
	}
	return nil
}

// pruneBacklinks removes regular *.json files in dir whose stem is not in
// keep. Subdirectories, symlinks, and other file types are ignored.
func pruneBacklinks(dir string, keep map[string]struct{}) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read backlinks directory: %w", err)
	}

	var removed []string
	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".json") {
			continue
		}
		if _, ok := keep[strings.TrimSuffix(name, ".json")]; ok {
			continue
		}
		if err := os.Remove(filepath.Join(dir, name)); err != nil {
			return removed, fmt.Errorf("remove stale %s: %w", name, err)
		}
		removed = append(removed, name)
	}
	sort.Strings(removed)
	return removed, nil
}
