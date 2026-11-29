package markdowntools

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dentropy/markdown-indexer/libs/markdown-indexer"
)

func TestWriteBacklinks(t *testing.T) {
	out := filepath.Join(t.TempDir(), "backlinks")
	set := map[string]markdownindexer.Backlinks{
		"aaa": {
			DocumentID: "ignored: the key is authoritative",
			Backlinks: []markdownindexer.Backlink{{
				FromDocumentID:   "bbb",
				FromName:         "Beta",
				FromRelativePath: "notes/beta.md",
				Title:            "the alpha note",
				Label:            "INTERNAL",
			}},
		},
		"bbb": {},
	}

	written, removed, err := WriteBacklinks(set, out, BacklinksOptions{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := []string{"aaa.json", "bbb.json"}; !equalStrings(written, want) {
		t.Errorf("written = %v, want %v", written, want)
	}
	if len(removed) != 0 {
		t.Errorf("removed = %v, want none", removed)
	}

	data, err := os.ReadFile(filepath.Join(out, "aaa.json"))
	if err != nil {
		t.Fatal(err)
	}
	var got markdownindexer.Backlinks
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("decode aaa.json: %v\n%s", err, data)
	}
	if got.DocumentID != "aaa" {
		t.Errorf("document_id = %q, want the map key aaa", got.DocumentID)
	}
	if len(got.Backlinks) != 1 || got.Backlinks[0].Title != "the alpha note" {
		t.Errorf("aaa.json backlinks = %+v", got.Backlinks)
	}

	empty, err := os.ReadFile(filepath.Join(out, "bbb.json"))
	if err != nil {
		t.Fatal(err)
	}
	var raw struct {
		Backlinks json.RawMessage `json:"backlinks"`
	}
	if err := json.Unmarshal(empty, &raw); err != nil {
		t.Fatal(err)
	}
	if string(raw.Backlinks) != "[]" {
		t.Errorf("an unlinked document must publish an empty array, got %s", raw.Backlinks)
	}
}

func TestWriteBacklinksIsIdempotent(t *testing.T) {
	out := filepath.Join(t.TempDir(), "backlinks")
	set := map[string]markdownindexer.Backlinks{"aaa": {}}

	if _, _, err := WriteBacklinks(set, out, BacklinksOptions{}); err != nil {
		t.Fatal(err)
	}
	written, removed, err := WriteBacklinks(set, out, BacklinksOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(written) != 0 || len(removed) != 0 {
		t.Errorf("a repeat run should change nothing, wrote %v removed %v", written, removed)
	}
}

func TestWriteBacklinksPrunesOnlyStaleJSON(t *testing.T) {
	out := t.TempDir()
	writeMD(t, out, "stale.json", "{}\n")
	writeMD(t, out, "notes.txt", "not ours\n")
	writeMD(t, out, filepath.Join("sub", "nested.json"), "{}\n")

	written, removed, err := WriteBacklinks(
		map[string]markdownindexer.Backlinks{"fresh": {}},
		out,
		BacklinksOptions{Prune: true},
	)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"fresh.json"}; !equalStrings(written, want) {
		t.Errorf("written = %v, want %v", written, want)
	}
	if want := []string{"stale.json"}; !equalStrings(removed, want) {
		t.Errorf("removed = %v, want %v", removed, want)
	}
	if _, err := os.Stat(filepath.Join(out, "stale.json")); !os.IsNotExist(err) {
		t.Errorf("stale.json should be gone, stat err = %v", err)
	}
	for _, keep := range []string{"notes.txt", filepath.Join("sub", "nested.json")} {
		if _, err := os.Stat(filepath.Join(out, keep)); err != nil {
			t.Errorf("%s should be left alone: %v", keep, err)
		}
	}
}

func TestWriteBacklinksWithoutPruneKeepsStale(t *testing.T) {
	out := t.TempDir()
	writeMD(t, out, "stale.json", "{}\n")

	_, removed, err := WriteBacklinks(
		map[string]markdownindexer.Backlinks{"fresh": {}},
		out,
		BacklinksOptions{},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(removed) != 0 {
		t.Errorf("removed = %v, want none", removed)
	}
	if _, err := os.Stat(filepath.Join(out, "stale.json")); err != nil {
		t.Errorf("stale.json should survive without Prune: %v", err)
	}
}

func TestWriteBacklinksEmptySetWithPruneClears(t *testing.T) {
	out := t.TempDir()
	writeMD(t, out, "stale.json", "{}\n")

	written, removed, err := WriteBacklinks(map[string]markdownindexer.Backlinks{}, out, BacklinksOptions{Prune: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(written) != 0 {
		t.Errorf("written = %v, want none", written)
	}
	if want := []string{"stale.json"}; !equalStrings(removed, want) {
		t.Errorf("removed = %v, want %v", removed, want)
	}
}

func TestWriteBacklinksRejectsUnsafeIDs(t *testing.T) {
	ids := []string{"", ".", "..", "../evil", "a/b", `a\b`, "C:evil", "bad\nname"}
	for _, id := range ids {
		t.Run(id, func(t *testing.T) {
			out := filepath.Join(t.TempDir(), "backlinks")
			_, _, err := WriteBacklinks(map[string]markdownindexer.Backlinks{id: {}}, out, BacklinksOptions{Prune: true})
			if err == nil {
				t.Fatalf("want an error for id %q", id)
			}
			if !strings.Contains(err.Error(), "invalid backlink document id") {
				t.Errorf("error should name the problem, got: %v", err)
			}
			if _, err := os.Stat(out); !os.IsNotExist(err) {
				t.Errorf("nothing should be written when an id is unsafe, stat err = %v", err)
			}
		})
	}
}

func TestWriteBacklinksRejectsEmptyDirectory(t *testing.T) {
	if _, _, err := WriteBacklinks(nil, "  ", BacklinksOptions{}); err == nil {
		t.Fatal("want an error for an empty directory")
	}
}

func TestWriteBacklinksAssetHash(t *testing.T) {
	out := filepath.Join(t.TempDir(), "backlinks")
	hash := strings.Repeat("ab", 32)
	set := map[string]markdownindexer.Backlinks{"aaa": {}}
	assets := map[string]markdownindexer.AssetBacklinks{
		hash: {
			Backlinks: []markdownindexer.Backlink{{
				FromDocumentID:   "aaa",
				FromName:         "Alpha",
				FromRelativePath: "alpha.md",
				Title:            "pic.png",
				Label:            "INTERNAL_ASSET",
			}},
		},
	}

	written, _, err := WriteBacklinks(set, out, BacklinksOptions{Assets: assets})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"aaa.json", hash + ".json"}; !equalStrings(written, want) {
		t.Errorf("written = %v, want %v", written, want)
	}
	data, err := os.ReadFile(filepath.Join(out, hash+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var got markdownindexer.AssetBacklinks
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("decode hash file: %v\n%s", err, data)
	}
	if got.SHA256 != hash || len(got.Backlinks) != 1 || got.Backlinks[0].Label != "INTERNAL_ASSET" {
		t.Errorf("hash file = %+v", got)
	}
}

func TestWriteBacklinksPrunesStaleAssetHash(t *testing.T) {
	out := t.TempDir()
	hash := strings.Repeat("ab", 32)
	staleHash := strings.Repeat("cd", 32)
	writeMD(t, out, "stale.json", "{}\n")
	writeMD(t, out, staleHash+".json", "{}\n")
	writeMD(t, out, "notes.txt", "not ours\n")

	written, removed, err := WriteBacklinks(
		map[string]markdownindexer.Backlinks{"aaa": {}},
		out,
		BacklinksOptions{
			Prune: true,
			Assets: map[string]markdownindexer.AssetBacklinks{
				hash: {Backlinks: []markdownindexer.Backlink{{
					FromDocumentID: "aaa",
					FromName:       "Alpha",
					Title:          "pic.png",
					Label:          "INTERNAL_ASSET",
				}}},
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"aaa.json", hash + ".json"}; !equalStrings(written, want) {
		t.Errorf("written = %v, want %v", written, want)
	}
	if want := []string{staleHash + ".json", "stale.json"}; !equalStrings(removed, want) {
		t.Errorf("removed = %v, want %v", removed, want)
	}
	for _, name := range []string{"aaa.json", hash + ".json", "notes.txt"} {
		if _, err := os.Stat(filepath.Join(out, name)); err != nil {
			t.Errorf("%s should remain: %v", name, err)
		}
	}
}

func TestWriteBacklinksWithoutPruneKeepsStaleHash(t *testing.T) {
	out := t.TempDir()
	staleHash := strings.Repeat("cd", 32)
	writeMD(t, out, staleHash+".json", "{}\n")

	_, removed, err := WriteBacklinks(
		map[string]markdownindexer.Backlinks{"aaa": {}},
		out,
		BacklinksOptions{Assets: map[string]markdownindexer.AssetBacklinks{
			strings.Repeat("ab", 32): {},
		}},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(removed) != 0 {
		t.Errorf("removed = %v, want none", removed)
	}
	if _, err := os.Stat(filepath.Join(out, staleHash+".json")); err != nil {
		t.Errorf("stale hash file should survive without Prune: %v", err)
	}
}

func TestWriteBacklinksRejectsBadAssetHash(t *testing.T) {
	hashes := []string{"", "abc", strings.Repeat("A", 64), strings.Repeat("g", 64), "../" + strings.Repeat("a", 60)}
	for _, hash := range hashes {
		t.Run(hash, func(t *testing.T) {
			out := t.TempDir()
			if err := os.WriteFile(filepath.Join(out, "marker.txt"), []byte("x"), 0o644); err != nil {
				t.Fatal(err)
			}
			_, _, err := WriteBacklinks(
				map[string]markdownindexer.Backlinks{"aaa": {}},
				out,
				BacklinksOptions{Prune: true, Assets: map[string]markdownindexer.AssetBacklinks{hash: {}}},
			)
			if err == nil || !strings.Contains(err.Error(), "invalid asset backlink hash") {
				t.Fatalf("want an invalid hash error, got %v", err)
			}
			if _, err := os.Stat(filepath.Join(out, "aaa.json")); !os.IsNotExist(err) {
				t.Errorf("a bad hash must write nothing, stat err = %v", err)
			}
			if _, err := os.Stat(filepath.Join(out, "marker.txt")); err != nil {
				t.Errorf("existing files must stay: %v", err)
			}
		})
	}
}

func TestWriteBacklinksRejectsHashCollidingWithDocumentID(t *testing.T) {
	id := strings.Repeat("ab", 32)
	out := t.TempDir()
	if err := os.WriteFile(filepath.Join(out, "marker.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, _, err := WriteBacklinks(
		map[string]markdownindexer.Backlinks{id: {}},
		out,
		BacklinksOptions{Assets: map[string]markdownindexer.AssetBacklinks{id: {}}},
	)
	if err == nil || !strings.Contains(err.Error(), "both a document id and an asset hash") {
		t.Fatalf("want a collision error, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(out, id+".json")); !os.IsNotExist(err) {
		t.Errorf("a collision must write nothing, stat err = %v", err)
	}
}

func TestWriteBacklinksDirectoryIsAFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := WriteBacklinks(map[string]markdownindexer.Backlinks{"aaa": {}}, path, BacklinksOptions{}); err == nil {
		t.Fatal("want an error when the directory path is a file")
	}
}
