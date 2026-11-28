---
<<<<<<< HEAD
uuid: 48813a03-0692-4ad1-b2d9-3586139f6889
share: false
---

=======
uuid: 7c070e5f-8ac2-4a88-a132-1a7f9957cd7a
share: false
---
>>>>>>> 5e37574f (Okay?)
CREATE THIS PROJECT FROM SCRATCH IN THIS FOLDER.
IGNORE ALL OTHER FOLDER AND GIT HISTORY

## Description

We are developing a backend application for Markdown applications like Obsidian and Logseq. We want all the version control

## Design Requirements

* Every Obsidian Note is a Meme Map
* We sha256 hash EVERY DAM LINE
* Each DID is a JSON Schema with a UUID of sorts
* Each document is a UUID with a list of DIDs
* We version control the Document using JSON-DIFF, we need to test that out
* We need do design this assuming Nostr Events as a backend, but we will just be a JSON-RPC interface to begin with

## Document JSON

``` JSON

{
  "uuid": "{{UUID}}",
  "metadata": "{{DAG-JSON-Hash}}"
  "dids" [
	  {
		  "kind": "sha256",
		  "content": "{{SHA-256}}"
	  }
  ]
}

```

## Links JSON

``` JSON

{
  "uuid": "{{UUID}}",
  "label": "{{Tuple of INTERNAL, WEBSITE, or ASSET}}",
  "from_document_id": "{{UUID}}",
  "to_document_id": "{{LINK_TEXT}}"
}

```

#### Tables Required

* last_scan_timestamp unix timestamp, (INT TYPE)
* dag_json_t
	* hash (VARCHAR TYPE)
	* content (JSON TYPE)
* sha256_hashes_t
	* hash (VARCHAR TYPE)
	* content (TEXT Type)
* document_data_t
	* id (UUID TYPE)
	* raw_markdown with YAML Stripped Out (TEXT TYPE)
	* relative_file_path (VARCHAR TYPE)
	* title (VARCHAR TYPE)
	* frontmatter_cid (VARCHAR TYPE)
	* frontmatter_json (JSON TYPE)
* links
	* id (VARCHAR TYPE)
	* label (VARCHAR TYPE)
		* options are website, assets, and internal 
	* from_document_id (VARCHAR TYPE)
	* to_document_id (VARCHAR TYPE)