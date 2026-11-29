package markdownindexer

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"
)

func backlinkDoc(t *testing.T, relPath, frontMatter, body string) Document {
	t.Helper()
	content := "---\n" + frontMatter + "---\n\n" + body
	doc, err := Parse([]byte(content), relPath, time.Time{}, "")
	if err != nil {
		t.Fatalf("parse %s: %v", relPath, err)
	}
	return doc
}

func TestBuildBacklinks(t *testing.T) {
	docs := []Document{
		backlinkDoc(t, "notes/alpha.md", "uuid: aaa\ntitle: Alpha\n", "See [[beta|the beta note]] and [[beta]]."),
		backlinkDoc(t, "notes/beta.md", "uuid: bbb\n", "Beta."),
	}

	got := BuildBacklinks(docs)

	beta, ok := got["bbb"]
	if !ok {
		t.Fatalf("beta has no entry: %+v", got)
	}
	if beta.DocumentID != "bbb" {
		t.Errorf("document_id = %q, want bbb", beta.DocumentID)
	}
	want := []Backlink{
		{
			FromDocumentID:   "aaa",
			FromName:         "Alpha",
			FromRelativePath: "notes/alpha.md",
			Title:            "beta",
			Label:            "INTERNAL",
		},
		{
			FromDocumentID:   "aaa",
			FromName:         "Alpha",
			FromRelativePath: "notes/alpha.md",
			Title:            "the beta note",
			Label:            "INTERNAL",
		},
	}
	if !reflect.DeepEqual(beta.Backlinks, want) {
		t.Errorf("beta backlinks = %+v, want %+v", beta.Backlinks, want)
	}

	alpha, ok := got["aaa"]
	if !ok {
		t.Fatalf("alpha has no entry: %+v", got)
	}
	if alpha.Backlinks == nil {
		t.Fatal("an unlinked document must publish an empty slice, not nil")
	}
	if len(alpha.Backlinks) != 0 {
		t.Errorf("alpha backlinks = %+v, want none", alpha.Backlinks)
	}
	data, err := json.Marshal(alpha)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `{"document_id":"aaa","backlinks":[]}` {
		t.Errorf("unlinked document JSON = %s, want an empty array", data)
	}
}

func TestBacklinksDropsWhatIsNotABodyLink(t *testing.T) {
	docs := []Document{
		backlinkDoc(t, "alpha.md", "uuid: aaa\nrelated: \"[[beta]]\"\nrelatedEmbed: \"![[beta]]\"\n",
			"Self [[alpha]]. Missing [[nope]]. Web [[https://example.com]]. Tag #topic. "+
				"Embed ![[beta]]. Markdown [beta](https://example.com). Real [[beta]]."),
		backlinkDoc(t, "beta.md", "uuid: bbb\n", "Beta."),
	}

	got := BuildBacklinks(docs)
	beta := got["bbb"]
	if len(beta.Backlinks) != 1 {
		t.Fatalf("only the resolved body wikilink is a backlink, got %+v", beta.Backlinks)
	}
	if beta.Backlinks[0].Title != "beta" {
		t.Errorf("title = %q, want beta", beta.Backlinks[0].Title)
	}
	if len(got["aaa"].Backlinks) != 0 {
		t.Errorf("a self-link must be dropped, got %+v", got["aaa"].Backlinks)
	}
}

func TestBacklinksSortedBySourceThenTitleThenID(t *testing.T) {
	// Deliberately out of order; source names put uppercase before lowercase.
	docs := []Document{
		backlinkDoc(t, "z.md", "uuid: zzz\ntitle: Zulu\n", "[[target|m]]"),
		backlinkDoc(t, "b.md", "uuid: bbb\ntitle: Alpha\n", "[[target|z]]"),
		backlinkDoc(t, "a.md", "uuid: aaa\n", "[[target|b]] [[target|a]]"),
		backlinkDoc(t, "target.md", "uuid: ttt\ntitle: Target\n", "Target."),
	}

	got := BuildBacklinks(docs)
	var order []string
	for _, b := range got["ttt"].Backlinks {
		order = append(order, b.FromName+"/"+b.Title)
	}
	want := []string{"Alpha/z", "Zulu/m", "a/a", "a/b"}
	if !reflect.DeepEqual(order, want) {
		t.Errorf("order = %v, want %v", order, want)
	}
}

func TestBacklinksSkipsDocumentsWithoutUUID(t *testing.T) {
	docs := []Document{
		backlinkDoc(t, "alpha.md", "uuid: aaa\n", "[[noid]] [[beta]]"),
		backlinkDoc(t, "beta.md", "uuid: bbb\n", "Beta."),
		backlinkDoc(t, "noid.md", "", "No UUID."),
	}

	got := BuildBacklinks(docs)
	if _, ok := got[""]; ok {
		t.Errorf("a document without a UUID must not get an entry: %+v", got)
	}
	if len(got) != 2 {
		t.Errorf("want entries for alpha and beta only, got %+v", got)
	}
	if len(got["bbb"].Backlinks) != 1 {
		t.Errorf("beta backlinks = %+v, want only alpha", got["bbb"].Backlinks)
	}
}

func TestBacklinksDuplicateUUIDIsDeterministic(t *testing.T) {
	// Scan orders documents by relative path; the last one wins the ID, and
	// both edges carry that UUID.
	docs := []Document{
		backlinkDoc(t, "a.md", "uuid: dup\n", "[[beta|a]]"),
		backlinkDoc(t, "z.md", "uuid: dup\n", "[[beta|z]]"),
		backlinkDoc(t, "beta.md", "uuid: bbb\n", "Beta."),
	}

	got := BuildBacklinks(docs)
	entries := got["bbb"].Backlinks
	if len(entries) != 2 {
		t.Fatalf("want two distinct titles, got %+v", entries)
	}
	for _, e := range entries {
		if e.FromRelativePath != "z.md" {
			t.Errorf("duplicate UUID should resolve to the greatest path, got %+v", e)
		}
	}
}

func TestIndexBacklinksMatchesBuildBacklinks(t *testing.T) {
	docs := []Document{
		backlinkDoc(t, "alpha.md", "uuid: aaa\n", "[[beta]]"),
		backlinkDoc(t, "beta.md", "uuid: bbb\n", "Beta."),
	}
	ix := &Index{Documents: docs, Edges: buildGraph(docs)}

	if got, want := ix.Backlinks(), BuildBacklinks(docs); !reflect.DeepEqual(got, want) {
		t.Errorf("Index.Backlinks() = %+v, want %+v", got, want)
	}
}

func TestIndexBacklinksWithoutEdges(t *testing.T) {
	docs := []Document{
		backlinkDoc(t, "alpha.md", "uuid: aaa\n", "[[beta]]"),
		backlinkDoc(t, "beta.md", "uuid: bbb\n", "Beta."),
	}
	got := (&Index{Documents: docs}).Backlinks()
	if len(got) != 2 {
		t.Fatalf("every document needs an entry, got %+v", got)
	}
	if got["bbb"].Backlinks == nil || len(got["bbb"].Backlinks) != 0 {
		t.Errorf("a nil edge map means no backlinks, got %+v", got["bbb"])
	}
}

func TestDisplayName(t *testing.T) {
	cases := []struct {
		name        string
		frontMatter string
		want        string
	}{
		{"title wins", "uuid: aaa\ntitle: A Proper Title\n", "A Proper Title"},
		{"no title falls back to the file name", "uuid: aaa\n", "note"},
		{"whitespace title falls back", "uuid: aaa\ntitle: \"   \"\n", "note"},
		{"non-string title falls back", "uuid: aaa\ntitle: 42\n", "note"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			doc := backlinkDoc(t, "note.md", c.frontMatter, "Body.")
			if got := doc.DisplayName(); got != c.want {
				t.Errorf("DisplayName = %q, want %q", got, c.want)
			}
		})
	}
}

func TestBacklinksDoNotLeakIntoFrontMatter(t *testing.T) {
	// A front matter wikilink is FRONTMATTER_INTERNAL, not INTERNAL; the
	// published file only lists body links.
	doc := backlinkDoc(t, "alpha.md", "uuid: aaa\nrelated: \"[[beta]]\"\n", "Body.")
	other := backlinkDoc(t, "beta.md", "uuid: bbb\n", "Beta.")

	got := BuildBacklinks([]Document{doc, other})
	if n := len(got["bbb"].Backlinks); n != 0 {
		t.Errorf("front matter link must not be a backlink, got %d: %+v", n, got["bbb"].Backlinks)
	}
}

func TestBacklinkJSONFields(t *testing.T) {
	doc := backlinkDoc(t, "alpha.md", "uuid: aaa\ntitle: Alpha\n", "[[beta|Alias]]")
	other := backlinkDoc(t, "beta.md", "uuid: bbb\n", "Beta.")

	data, err := json.Marshal(BuildBacklinks([]Document{doc, other})["bbb"])
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`"document_id":"bbb"`,
		`"from_document_id":"aaa"`,
		`"from_name":"Alpha"`,
		`"from_relative_path":"alpha.md"`,
		`"title":"Alias"`,
		`"label":"INTERNAL"`,
	} {
		if !strings.Contains(string(data), want) {
			t.Errorf("JSON missing %s: %s", want, data)
		}
	}
}

func assetHash(c byte) string {
	return strings.Repeat(string(c), 64)
}

func TestBuildAssetBacklinks(t *testing.T) {
	png := assetHash('a')
	photo := assetHash('c')
	pdf := assetHash('b')
	docs := []Document{
		backlinkDoc(t, "notes/alpha.md", "uuid: aaa\ntitle: Alpha\n",
			"See ![[diagram.png|the diagram]] and ![[diagram.png]] and ![[diagram.png]].\n"+
				"![alt text](assets/photo.png)\n"+
				"And [[manual.pdf|the manual]] and [[manual.pdf]].\n"),
		backlinkDoc(t, "notes/zeta.md", "uuid: zzz\ntitle: Zulu\n", "See ![[diagram.png]].\n"),
	}
	assets := []Asset{
		{RelativePath: "assets/diagram.png", Name: "diagram.png", SHA256: png},
		{RelativePath: "assets/photo.png", Name: "photo.png", SHA256: photo},
		{RelativePath: "guides/manual.pdf", Name: "manual.pdf", SHA256: pdf},
	}

	got := BuildAssetBacklinks(docs, assets)
	if len(got) != 3 {
		t.Fatalf("want one file per referenced hash, got %+v", got)
	}

	wantDiagram := []Backlink{
		{FromDocumentID: "aaa", FromName: "Alpha", FromRelativePath: "notes/alpha.md", Title: "diagram.png", Label: "INTERNAL_ASSET"},
		{FromDocumentID: "aaa", FromName: "Alpha", FromRelativePath: "notes/alpha.md", Title: "the diagram", Label: "INTERNAL_ASSET"},
		{FromDocumentID: "zzz", FromName: "Zulu", FromRelativePath: "notes/zeta.md", Title: "diagram.png", Label: "INTERNAL_ASSET"},
	}
	if !reflect.DeepEqual(got[png].Backlinks, wantDiagram) {
		t.Errorf("diagram backlinks = %+v, want %+v", got[png].Backlinks, wantDiagram)
	}
	if got[png].SHA256 != png {
		t.Errorf("sha256 = %q, want %s", got[png].SHA256, png)
	}

	wantPhoto := []Backlink{
		{FromDocumentID: "aaa", FromName: "Alpha", FromRelativePath: "notes/alpha.md", Title: "alt text", Label: "INTERNAL_ASSET"},
	}
	if !reflect.DeepEqual(got[photo].Backlinks, wantPhoto) {
		t.Errorf("photo backlinks = %+v, want %+v", got[photo].Backlinks, wantPhoto)
	}

	wantPDF := []Backlink{
		{FromDocumentID: "aaa", FromName: "Alpha", FromRelativePath: "notes/alpha.md", Title: "manual.pdf", Label: "INTERNAL_ASSET"},
		{FromDocumentID: "aaa", FromName: "Alpha", FromRelativePath: "notes/alpha.md", Title: "the manual", Label: "INTERNAL_ASSET"},
	}
	if !reflect.DeepEqual(got[pdf].Backlinks, wantPDF) {
		t.Errorf("pdf backlinks = %+v, want %+v", got[pdf].Backlinks, wantPDF)
	}
}

func TestAssetBacklinksSameHashTwoPaths(t *testing.T) {
	hash := assetHash('d')
	docs := []Document{
		backlinkDoc(t, "alpha.md", "uuid: aaa\ntitle: Alpha\n", "See ![[copy.png|left]].\n"),
		backlinkDoc(t, "zeta.md", "uuid: zzz\ntitle: Zulu\n", "See ![right](b/other.png).\n"),
	}
	assets := []Asset{
		{RelativePath: "a/copy.png", Name: "copy.png", SHA256: hash},
		{RelativePath: "b/other.png", Name: "other.png", SHA256: hash},
	}

	got := BuildAssetBacklinks(docs, assets)
	if len(got) != 1 {
		t.Fatalf("identical bytes share one file, got %+v", got)
	}
	want := []Backlink{
		{FromDocumentID: "aaa", FromName: "Alpha", FromRelativePath: "alpha.md", Title: "left", Label: "INTERNAL_ASSET"},
		{FromDocumentID: "zzz", FromName: "Zulu", FromRelativePath: "zeta.md", Title: "right", Label: "INTERNAL_ASSET"},
	}
	if !reflect.DeepEqual(got[hash].Backlinks, want) {
		t.Errorf("backlinks = %+v, want %+v", got[hash].Backlinks, want)
	}
}

func TestAssetBacklinksDropsNonAssetReferences(t *testing.T) {
	png := assetHash('a')
	betaPNG := assetHash('e')
	docs := []Document{
		backlinkDoc(t, "alpha.md", "uuid: aaa\nrelated: \"[[diagram.png]]\"\n",
			"Web ![](https://example.com/a.png). Note [[beta]]. Ambiguous ![[a.png]]. Missing ![[missing.png]]."),
		backlinkDoc(t, "beta.md", "uuid: bbb\n", "Beta."),
	}
	assets := []Asset{
		{RelativePath: "diagram.png", Name: "diagram.png", SHA256: png},
		{RelativePath: "beta.png", Name: "beta.png", SHA256: betaPNG},
		{RelativePath: "dup/a.png", Name: "a.png", SHA256: assetHash('1')},
		{RelativePath: "other/a.png", Name: "a.png", SHA256: assetHash('2')},
	}

	got := BuildAssetBacklinks(docs, assets)
	if len(got) != 0 {
		t.Fatalf("front matter, URLs, document wikilinks, ambiguous names, and missing files are not asset backlinks: %+v", got)
	}
	if n := len(BuildBacklinks(docs)["bbb"].Backlinks); n != 1 {
		t.Errorf("the document wikilink stays a document backlink, got %d", n)
	}
}

func TestAssetBacklinksUsesCallerDocumentSet(t *testing.T) {
	hash := assetHash('a')
	public := backlinkDoc(t, "public.md", "uuid: aaa\n", "No assets here.")
	private := backlinkDoc(t, "private.md", "uuid: ddd\n", "See ![[secret.png]].")
	assets := []Asset{{RelativePath: "secret.png", Name: "secret.png", SHA256: hash}}

	if got := BuildAssetBacklinks([]Document{public}, assets); len(got) != 0 {
		t.Errorf("an asset referenced only outside docs must not publish, got %+v", got)
	}
	got := BuildAssetBacklinks([]Document{public, private}, assets)
	if len(got[hash].Backlinks) != 1 || got[hash].Backlinks[0].FromDocumentID != "ddd" {
		t.Errorf("the private document is a source only when it is in the set, got %+v", got)
	}
}

func TestAssetBacklinksWithoutAssets(t *testing.T) {
	docs := []Document{backlinkDoc(t, "alpha.md", "uuid: aaa\n", "See ![[diagram.png]].")}
	got := BuildAssetBacklinks(docs, nil)
	if got == nil || len(got) != 0 {
		t.Fatalf("hashing off returns an empty map, got %#v", got)
	}
}

func TestAssetBacklinksSkipsBadHash(t *testing.T) {
	docs := []Document{backlinkDoc(t, "alpha.md", "uuid: aaa\n", "See ![[diagram.png]].")}
	assets := []Asset{{RelativePath: "diagram.png", Name: "diagram.png", SHA256: "not-a-hash"}}
	if got := BuildAssetBacklinks(docs, assets); len(got) != 0 {
		t.Fatalf("a hash that is not 64 lowercase hex is omitted, got %+v", got)
	}
}

func TestIndexAssetBacklinksIgnoresStoredEdges(t *testing.T) {
	docs := []Document{backlinkDoc(t, "alpha.md", "uuid: aaa\n", "See ![[diagram.png]].")}
	assets := []Asset{{RelativePath: "diagram.png", Name: "diagram.png", SHA256: assetHash('a')}}
	ix := &Index{Documents: docs, Assets: assets, Edges: map[string]Edge{}}

	if got, want := ix.AssetBacklinks(), BuildAssetBacklinks(docs, assets); !reflect.DeepEqual(got, want) {
		t.Errorf("Index.AssetBacklinks() = %+v, want %+v", got, want)
	}
	if len(ix.AssetBacklinks()) != 1 {
		t.Fatal("stored edges must not hide asset backlinks rebuilt from the documents")
	}
}

func TestAssetBacklinksJSONMatchesSchema(t *testing.T) {
	hash := assetHash('a')
	docs := []Document{backlinkDoc(t, "alpha.md", "uuid: aaa\ntitle: Alpha\n", "See ![[diagram.png|pic]].")}
	assets := []Asset{{RelativePath: "diagram.png", Name: "diagram.png", SHA256: hash}}
	data, err := json.Marshal(BuildAssetBacklinks(docs, assets)[hash])
	if err != nil {
		t.Fatal(err)
	}
	schema, err := os.ReadFile(filepath.Join("..", "..", "docs", "asset-backlinks.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := validateJSONSchema(schema, data); err != nil {
		t.Fatalf("%v\n%s", err, data)
	}
}

// validateJSONSchema checks instance against the small subset of JSON Schema
// this repo's backlink files use: type, required, additionalProperties,
// properties, pattern, const, items, and local $ref.
func validateJSONSchema(schemaJSON, instanceJSON []byte) error {
	var root map[string]any
	if err := json.Unmarshal(schemaJSON, &root); err != nil {
		return err
	}
	var instance any
	if err := json.Unmarshal(instanceJSON, &instance); err != nil {
		return err
	}
	return checkSchema(root, root, instance)
}

func checkSchema(root, schema map[string]any, instance any) error {
	if ref, ok := schema["$ref"].(string); ok {
		return checkSchema(root, resolveRef(root, ref), instance)
	}
	switch schema["type"] {
	case "object":
		obj, ok := instance.(map[string]any)
		if !ok {
			return errSchema("want object")
		}
		if req, ok := schema["required"].([]any); ok {
			for _, k := range req {
				if _, exists := obj[k.(string)]; !exists {
					return errSchema("missing " + k.(string))
				}
			}
		}
		props, _ := schema["properties"].(map[string]any)
		if schema["additionalProperties"] == false {
			for k := range obj {
				if _, ok := props[k]; !ok {
					return errSchema("unexpected " + k)
				}
			}
		}
		for k, raw := range props {
			v, ok := obj[k]
			if !ok {
				continue
			}
			if err := checkSchema(root, raw.(map[string]any), v); err != nil {
				return err
			}
		}
	case "array":
		arr, ok := instance.([]any)
		if !ok {
			return errSchema("want array")
		}
		item, _ := schema["items"].(map[string]any)
		for _, v := range arr {
			if err := checkSchema(root, item, v); err != nil {
				return err
			}
		}
	case "string":
		s, ok := instance.(string)
		if !ok {
			return errSchema("want string")
		}
		if p, ok := schema["pattern"].(string); ok {
			re, err := regexp.Compile(p)
			if err != nil {
				return err
			}
			if !re.MatchString(s) {
				return errSchema(s + " does not match " + p)
			}
		}
		if c, ok := schema["const"].(string); ok && s != c {
			return errSchema("const " + c + ", got " + s)
		}
	}
	return nil
}

func resolveRef(root map[string]any, ref string) map[string]any {
	// Only the local form "#/$defs/name" is used by these schemas.
	name := strings.TrimPrefix(ref, "#/$defs/")
	defs, _ := root["$defs"].(map[string]any)
	resolved, _ := defs[name].(map[string]any)
	return resolved
}

type schemaError string

func (e schemaError) Error() string { return string(e) }

func errSchema(msg string) error { return schemaError(msg) }
