package markdowntools

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dentropy/markdown-indexer/libs/markdown-indexer"
)

func TestWriteSite(t *testing.T) {
	vault := t.TempDir()
	png := []byte("PNGDATA")
	if err := os.MkdirAll(filepath.Join(vault, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(vault, "assets", "diagram.png"), png, 0o644); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(png)
	hash := hex.EncodeToString(sum[:])

	docs := []markdownindexer.Document{
		{
			RelativePath:    "alpha.md",
			Name:            "alpha",
			Metadata:        json.RawMessage(`{"title":"Alpha","uuid":"aaa"}`),
			FrontmatterCID:  "bafybeiaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			RawMarkdown:     "See ![[diagram.png]] and [[beta]].\n",
			RawMarkdownHash: strings.Repeat("1", 64),
			ID:              "aaa",
		},
		{
			RelativePath:    "beta.md",
			Name:            "beta",
			Metadata:        json.RawMessage(`{"title":"Beta","uuid":"bbb"}`),
			FrontmatterCID:  "bafybeiaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			RawMarkdown:     "Beta.\n",
			RawMarkdownHash: strings.Repeat("2", 64),
			ID:              "bbb",
		},
	}
	assets := []markdownindexer.Asset{{
		RelativePath: "assets/diagram.png",
		Name:         "diagram.png",
		SHA256:       hash,
	}}

	out := filepath.Join(t.TempDir(), "site")
	res, err := WriteSite(docs, assets, vault, out, WriteOptions{Prune: true})
	if err != nil {
		t.Fatal(err)
	}
	if !res.ManifestWritten {
		t.Error("expected to write directory.json")
	}
	if _, err := os.Stat(filepath.Join(out, "directory.json")); err != nil {
		t.Fatal(err)
	}
	article, err := os.ReadFile(filepath.Join(out, "articles", "aaa.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(article), "assets/"+hash+".png") {
		t.Errorf("article body should use the hashed asset, got %s", article)
	}
	if strings.Contains(string(article), `"metadata"`) {
		t.Error("article must not inline metadata")
	}
	if _, err := os.Stat(filepath.Join(out, "frontmatter", docs[0].FrontmatterCID+".json")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(out, "assets", hash+".png")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(out, "backlinks", "aaa.json")); err != nil {
		t.Fatal(err)
	}
	bl, err := os.ReadFile(filepath.Join(out, "backlinks", hash+".json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(bl), `"sha256": "`+hash+`"`) || !strings.Contains(string(bl), `"INTERNAL_ASSET"`) {
		t.Errorf("asset backlinks = %s", bl)
	}

	res, err = WriteSite(docs, assets, vault, out, WriteOptions{Prune: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.ManifestWritten || len(res.ArticlesWritten) != 0 || len(res.AssetsWritten) != 0 || len(res.BacklinksWritten) != 0 {
		t.Errorf("second run should be a no-op: %+v", res)
	}
}

func TestWriteSiteShareDoesNotLeakUnreferencedAsset(t *testing.T) {
	vault := t.TempDir()
	if err := os.WriteFile(filepath.Join(vault, "secret.png"), []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte("secret"))
	hash := hex.EncodeToString(sum[:])
	docs := []markdownindexer.Document{{
		RelativePath:    "public.md",
		Name:            "public",
		Metadata:        json.RawMessage(`{"uuid":"aaa"}`),
		FrontmatterCID:  "bafybeibbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
		RawMarkdown:     "No assets here.\n",
		RawMarkdownHash: strings.Repeat("3", 64),
		ID:              "aaa",
	}}
	assets := []markdownindexer.Asset{{
		RelativePath: "secret.png",
		Name:         "secret.png",
		SHA256:       hash,
	}}
	out := filepath.Join(t.TempDir(), "site")
	if _, err := WriteSite(docs, assets, vault, out, WriteOptions{Prune: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(out, "assets", hash+".png")); !os.IsNotExist(err) {
		t.Errorf("unreferenced asset must not be published, err=%v", err)
	}
	if _, err := os.Stat(filepath.Join(out, "backlinks", hash+".json")); !os.IsNotExist(err) {
		t.Errorf("unreferenced asset must not get a backlinks file, err=%v", err)
	}
}

func TestWriteSiteSameHashTwoExtensionsShareOneBacklinkFile(t *testing.T) {
	vault := t.TempDir()
	body := []byte("SAME")
	if err := os.WriteFile(filepath.Join(vault, "a.png"), body, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(vault, "b.jpg"), body, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(vault, "secret.png"), []byte("nope"), 0o644); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(body)
	hash := hex.EncodeToString(sum[:])
	secret := sha256.Sum256([]byte("nope"))
	secretHash := hex.EncodeToString(secret[:])

	docs := []markdownindexer.Document{{
		RelativePath:    "alpha.md",
		Name:            "alpha",
		Metadata:        json.RawMessage(`{"uuid":"aaa","title":"Alpha"}`),
		FrontmatterCID:  "bafybeiaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		RawMarkdown:     "See ![[a.png|png]] and ![jpg](b.jpg).\n",
		RawMarkdownHash: strings.Repeat("4", 64),
		ID:              "aaa",
	}}
	assets := []markdownindexer.Asset{
		{RelativePath: "a.png", Name: "a.png", SHA256: hash},
		{RelativePath: "b.jpg", Name: "b.jpg", SHA256: hash},
		{RelativePath: "secret.png", Name: "secret.png", SHA256: secretHash},
	}
	out := filepath.Join(t.TempDir(), "site")
	if _, err := WriteSite(docs, assets, vault, out, WriteOptions{Prune: true}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{hash + ".png", hash + ".jpg"} {
		if _, err := os.Stat(filepath.Join(out, "assets", name)); err != nil {
			t.Errorf("missing published asset %s: %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(out, "assets", secretHash+".png")); !os.IsNotExist(err) {
		t.Errorf("unreferenced secret must not be copied, err=%v", err)
	}

	data, err := os.ReadFile(filepath.Join(out, "backlinks", hash+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var got markdownindexer.AssetBacklinks
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("decode %s: %v", data, err)
	}
	if got.SHA256 != hash || len(got.Backlinks) != 2 {
		t.Errorf("one hash file should carry both references, got %+v", got)
	}
	if _, err := os.Stat(filepath.Join(out, "backlinks", secretHash+".json")); !os.IsNotExist(err) {
		t.Errorf("unreferenced hash must not get a backlinks file, err=%v", err)
	}

	assetDir, err := os.ReadDir(filepath.Join(out, "assets"))
	if err != nil {
		t.Fatal(err)
	}
	published := map[string]struct{}{}
	for _, e := range assetDir {
		stem := strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
		published[stem] = struct{}{}
		if _, err := os.Stat(filepath.Join(out, "backlinks", stem+".json")); err != nil {
			t.Errorf("published asset %s has no backlinks file: %v", e.Name(), err)
		}
	}
	backlinksDir, err := os.ReadDir(filepath.Join(out, "backlinks"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range backlinksDir {
		stem := strings.TrimSuffix(e.Name(), ".json")
		if len(stem) != 64 {
			continue
		}
		if _, ok := published[stem]; !ok {
			t.Errorf("hash backlink %s has no published asset", e.Name())
		}
	}
}
