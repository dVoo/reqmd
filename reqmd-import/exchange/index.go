package exchange

import (
	"fmt"
	"path"
	"regexp"
	"strings"
)

var exchangeTokenPattern = regexp.MustCompile(`^[a-z0-9_-]+$`)

func isPathLikeToken(s string) bool {
	return strings.ContainsAny(s, `/\`) || strings.Contains(s, "..") || strings.HasPrefix(s, ".")
}

func checkToken(field, token string) error {
	if isPathLikeToken(token) {
		return fmt.Errorf("%s: invalid token %q: path-based links are not supported; use a document-id or document type token", field, token)
	}
	if !exchangeTokenPattern.MatchString(token) {
		return fmt.Errorf("%s: invalid token %q: must be lowercase alphanumeric+hyphen+underscore, matching ^[a-z0-9_-]+$", field, token)
	}
	return nil
}

type itemRef struct {
	// key is the producer's key. Only a keyed item is indexed, since only a key
	// can be linked to.
	key string
	// kind is the item kind, so a link can be rejected before it renders.
	kind string
	// id is the rendered requirement ID, empty for a section.
	id string
	// where is the item's path within its document, as the rules address it.
	where string
}

// docIndex is what the rest of the run knows about one document before any
// content rule runs: where it writes, how its IDs are formed, what qualifies a
// ref to it, and every key it defines.
type docIndex struct {
	// key is the document key the bundle declared.
	key string
	// dir is the output directory, cleaned, relative to the output root.
	dir string
	// rel is the .md output path relative to the output root: dir joined with the
	// cleaned file name.
	rel string
	// prefix is x-reqmd.id-prefix. Joining it with a requirement key is what
	// makes the requirement's ID, which indexItems does for every key it
	// indexes: the prefix is joined here and nowhere else.
	prefix string
	// documentID is x-reqmd.document-id.
	documentID string
	// typeName is x-reqmd.type.
	typeName string
	// qualifier is what a ref to this document from another one is prefixed
	// with: its declared document-id, or empty when it declares none (the
	// rendered ref is then bare, never directory-qualified).
	qualifier string
	// refs holds the keyed items, in document order, so a link resolves to
	// exactly the ref it renders as.
	refs []itemRef
	// byKey maps an item key to its entry in refs.
	byKey map[string]int
}

// item returns the indexed ref of a key.
func (di *docIndex) item(key string) (itemRef, bool) {
	j, ok := di.byKey[key]
	if !ok {
		return itemRef{}, false
	}
	return di.refs[j], true
}

// known reports whether document i owns its key, so the rules that depend on it
// should run: a document without a key cannot be linked to or named, and the
// duplicate-key rule already reported the second holder of a repeated key.
func (v *validator) known(i int) bool {
	k := v.index[i].key
	return k != "" && v.byDocKey[k] == i
}

// validate reports every violation and returns the files the bundle renders to.
func (v *validator) validate(b *Bundle) []File {
	if b.Schema != SchemaURL {
		v.addf("bundle $schema is %q, want %q", b.Schema, SchemaURL)
	}
	if len(b.Documents) == 0 {
		v.addf("bundle has no documents")
		return nil
	}
	v.indexDocuments(b)
	files := v.checkDocuments(b)
	if v.total > len(v.problems) {
		v.problems = append(v.problems, fmt.Sprintf("… and %d more (only the first %d violations are shown)",
			v.total-len(v.problems), maxProblems))
	}
	return files
}

// indexDocuments is the identity pass: it decides every document's key, output
// path and ref qualifier, and indexes every item key, before a content rule runs.
// A content rule may reference another document (a link, a bundle-wide ID
// collision), so the index has to be complete first — that is the second walk
// this pipeline cannot avoid.
func (v *validator) indexDocuments(b *Bundle) {
	v.index = make([]docIndex, len(b.Documents))
	v.byDocKey = make(map[string]int, len(b.Documents))
	v.indexDocKeys(b.Documents)
	v.indexOutputPaths(b.Documents)
	v.indexDocIdentities(b.Documents)
	v.indexItems(b.Documents)
}

// indexDocKeys checks document key identity and records each document's x-reqmd
// identity fields.
func (v *validator) indexDocKeys(docs []Document) {
	for i := range docs {
		d := &docs[i]
		di := &v.index[i]
		di.key = d.Key
		if d.XReqmd != nil {
			di.prefix = d.XReqmd.IDPrefix
			di.documentID = d.XReqmd.DocumentID
			di.typeName = d.XReqmd.Type
			v.checkOptionalToken(d, "x-reqmd.type", di.typeName)
			v.checkOptionalToken(d, "x-reqmd.document-id", di.documentID)
		}
		if d.Key == "" {
			v.addf("document %d has no key", i)
			continue
		}
		if strings.ContainsAny(d.Key, "/") || strings.ContainsAny(d.Key, " \t\n\r\v\f") {
			v.addf("document %q: key must not contain '/' or whitespace", d.Key)
			continue
		}
		if prev, dup := v.byDocKey[d.Key]; dup {
			v.addf("document key %q is used by both document %d and %d", d.Key, prev+1, i+1)
			continue
		}
		v.byDocKey[d.Key] = i
	}
}

// indexOutputPaths resolves where each document writes. A document claims one
// directory: schema.yaml is a fixed name, so a shared directory is always a
// collision, and distinct directories always give distinct .md paths. Only a
// document that owns its key takes part in the claim, so a duplicate document key
// is not also reported as a second writer of the first one's files.
func (v *validator) indexOutputPaths(docs []Document) {
	claim := make(map[string]int, len(docs))
	for i := range docs {
		d := &docs[i]
		di := &v.index[i]
		dir, err := cleanRelDir(d.Dir())
		if err != nil {
			v.addf("document %q: %v", docName(d), err)
			continue
		}
		name, err := cleanFileName(d.fileName())
		if err != nil {
			v.addf("document %q: %v", docName(d), err)
			continue
		}
		di.dir = dir
		di.rel = path.Join(dir, name)
		if !v.known(i) {
			continue
		}
		schema := path.Join(dir, "schema.yaml")
		if prev, dup := claim[schema]; dup {
			v.addf("output path %q is claimed by both document %q and document %q",
				schema, docName(&docs[prev]), docName(d))
			continue
		}
		claim[schema] = i
	}
}

// checkOptionalToken validates an optional document token (type/document-id).
func (v *validator) checkOptionalToken(d *Document, field, value string) {
	if value == "" {
		return
	}
	if err := checkToken(field, value); err != nil {
		v.addf("document %q: %v", docName(d), err)
	}
}

// checkTokenList validates one x-reqmd token list and rejects duplicate tokens.
func (v *validator) checkTokenList(d *Document, field string, tokens []string) {
	seen := make(map[string]struct{}, len(tokens))
	for _, token := range tokens {
		if err := checkToken(field, token); err != nil {
			v.addf("document %q: %v", docName(d), err)
			continue
		}
		if _, dup := seen[token]; dup {
			v.addf("document %q: %s: duplicate token %q", docName(d), field, token)
			continue
		}
		seen[token] = struct{}{}
	}
}

// indexDocIdentities resolves what qualifies a ref to each document and rejects
// the identity reqmd resolves refs through tree-wide: two documents may not share
// an id-prefix or a document-id, and document-id and type namespaces must be
// disjoint.
func (v *validator) indexDocIdentities(docs []Document) {
	byPrefix := make(map[string]int, len(docs))
	byDocumentID := make(map[string]int, len(docs))
	byType := make(map[string]int, len(docs))
	for i := range docs {
		di := &v.index[i]
		// reqmd resolves "<document-id>/<id>" by declared document-id only. A
		// document without one gets a bare (unqualified) ref; the output
		// directory is never used as a qualifier.
		di.qualifier = di.documentID
		if !v.known(i) {
			continue
		}
		d := &docs[i]
		if di.typeName != "" {
			if _, exists := byType[di.typeName]; !exists {
				byType[di.typeName] = i
			}
		}
		if di.prefix != "" {
			if prev, dup := byPrefix[di.prefix]; dup {
				v.addf("document %q: id-prefix %q is also used by document %q; reqmd rejects a prefix shared by two documents",
					docName(d), di.prefix, docName(&docs[prev]))
			} else {
				byPrefix[di.prefix] = i
			}
		}
		if di.documentID != "" {
			if prev, dup := byDocumentID[di.documentID]; dup {
				v.addf("document %q: document-id %q is also used by document %q; cross-document refs would be ambiguous",
					docName(d), di.documentID, docName(&docs[prev]))
			} else {
				byDocumentID[di.documentID] = i
			}
		}
	}
	for i := range docs {
		if !v.known(i) {
			continue
		}
		if id := v.index[i].documentID; id != "" {
			if typeDoc, clashes := byType[id]; clashes {
				v.addf("document %q: document-id %q collides with document type %q (document-id and type namespaces must be disjoint)",
					docName(&docs[i]), id, v.index[typeDoc].typeName)
			}
		}
	}
}

// indexItems is the item walk of the identity pass: it records each key's kind,
// rendered ID and path, so a link resolves to the exact ref it renders as and a
// duplicate rendered ID is caught before anything is written. A requirement ID is
// the document prefix joined with the key, here and nowhere else.
func (v *validator) indexItems(docs []Document) {
	// ids maps a rendered ID to the document-qualified item that produces it, so a
	// collision is reported once, against the item that repeats it.
	ids := make(map[string]string, len(docs))
	for i := range docs {
		d := &docs[i]
		di := &v.index[i]
		di.byKey = make(map[string]int, len(d.Items))
		var walk func(items []Item, itemPath []string)
		walk = func(items []Item, itemPath []string) {
			for j := range items {
				it := &items[j]
				here := append(append([]string(nil), itemPath...), itemLabel(it))
				ref := itemRef{key: it.Key, kind: it.Kind, where: strings.Join(here, "/")}
				if it.Kind == KindRequirement && it.Key != "" {
					ref.id = di.prefix + it.Key
					if err := checkRenderedID(ref.id); err != nil {
						v.addf("document %q: %q (key %q): %v", docName(d), ref.where, ref.key, err)
					}
				}
				// Only the first item to claim a key owns it: a repeated key is
				// reported by the content pass and must not also become a duplicate
				// ID here.
				if it.Key != "" {
					if _, dup := di.byKey[it.Key]; !dup {
						di.byKey[it.Key] = len(di.refs)
						di.refs = append(di.refs, ref)
						if ref.id != "" && v.known(i) {
							if prev, taken := ids[ref.id]; taken {
								v.addf("document %q: requirement %q produces the ID %q, which %q already produces",
									docName(d), ref.where, ref.id, prev)
							} else {
								ids[ref.id] = docName(d) + "/" + ref.where
							}
						}
					}
				}
				walk(it.Children, here)
			}
		}
		walk(d.Items, nil)
	}
}

// checkDocuments is the content pass: every document's rules, with each item
// rendered into its document as the rules accept it.
