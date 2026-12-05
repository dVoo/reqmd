# Package: search

<!-- reqmd: generated -->

## internal/search/bm25.go
### CODE-search-bm25B-9cfc8df: bm25B
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 18
x-reqmd.symbol-kind: const
trace: []
```

Field weights and BM25 constants. The weights are BM25F-style: they both
multiply a term's occurrence count and count toward the document length, so a
match in a requirement ID outweighs one buried in the body. weightDocTitle
sits below weightAttrsText because every record of a document carries the
document title, so a higher weight floods a search for it.

### CODE-search-bm25K1-c26dc4f: bm25K1
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 18
x-reqmd.symbol-kind: const
trace: []
```

Field weights and BM25 constants. The weights are BM25F-style: they both
multiply a term's occurrence count and count toward the document length, so a
match in a requirement ID outweighs one buried in the body. weightDocTitle
sits below weightAttrsText because every record of a document carries the
document title, so a higher weight floods a search for it.

### CODE-search-weightAttrsText-7a6b3b2: weightAttrsText
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 18
x-reqmd.symbol-kind: const
trace: []
```

Field weights and BM25 constants. The weights are BM25F-style: they both
multiply a term's occurrence count and count toward the document length, so a
match in a requirement ID outweighs one buried in the body. weightDocTitle
sits below weightAttrsText because every record of a document carries the
document title, so a higher weight floods a search for it.

### CODE-search-weightBody-466ba07: weightBody
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 18
x-reqmd.symbol-kind: const
trace: []
```

Field weights and BM25 constants. The weights are BM25F-style: they both
multiply a term's occurrence count and count toward the document length, so a
match in a requirement ID outweighs one buried in the body. weightDocTitle
sits below weightAttrsText because every record of a document carries the
document title, so a higher weight floods a search for it.

### CODE-search-weightDocTitle-f9f85fb: weightDocTitle
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 18
x-reqmd.symbol-kind: const
trace: []
```

Field weights and BM25 constants. The weights are BM25F-style: they both
multiply a term's occurrence count and count toward the document length, so a
match in a requirement ID outweighs one buried in the body. weightDocTitle
sits below weightAttrsText because every record of a document carries the
document title, so a higher weight floods a search for it.

### CODE-search-weightID-e0d59c2: weightID
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 18
x-reqmd.symbol-kind: const
trace: []
```

Field weights and BM25 constants. The weights are BM25F-style: they both
multiply a term's occurrence count and count toward the document length, so a
match in a requirement ID outweighs one buried in the body. weightDocTitle
sits below weightAttrsText because every record of a document carries the
document title, so a higher weight floods a search for it.

### CODE-search-weightRationale-ec80d4c: weightRationale
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 18
x-reqmd.symbol-kind: const
trace: []
```

Field weights and BM25 constants. The weights are BM25F-style: they both
multiply a term's occurrence count and count toward the document length, so a
match in a requirement ID outweighs one buried in the body. weightDocTitle
sits below weightAttrsText because every record of a document carries the
document title, so a higher weight floods a search for it.

### CODE-search-weightTitle-e21de47: weightTitle
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 18
x-reqmd.symbol-kind: const
trace: []
```

Field weights and BM25 constants. The weights are BM25F-style: they both
multiply a term's occurrence count and count toward the document length, so a
match in a requirement ID outweighs one buried in the body. weightDocTitle
sits below weightAttrsText because every record of a document carries the
document title, so a higher weight floods a search for it.

### CODE-search-defaultLimit-8237197: defaultLimit
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 31
x-reqmd.symbol-kind: const
trace: []
```

Query limits and boosts.

### CODE-search-exactIDBoost-309c46a: exactIDBoost
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 31
x-reqmd.symbol-kind: const
trace: []
```

Query limits and boosts.

### CODE-search-maxLimit-05dc646: maxLimit
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 31
x-reqmd.symbol-kind: const
trace: []
```

Query limits and boosts.

### CODE-search-maxPrefixTerms-d037772: maxPrefixTerms
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 31
x-reqmd.symbol-kind: const
trace: []
```

Query limits and boosts.

### CODE-search-prefixIDBoost-da32129: prefixIDBoost
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 31
x-reqmd.symbol-kind: const
trace: []
```

Query limits and boosts.

### CODE-search-prefixShare-46a0e9e: prefixShare
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 31
x-reqmd.symbol-kind: const
trace: []
```

Query limits and boosts.

### CODE-search-snippetFallbackLen-2c7ba45: snippetFallbackLen
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 44
x-reqmd.symbol-kind: const
trace: []
```

Snippet bounds.

### CODE-search-snippetLeadShare-b788975: snippetLeadShare
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 44
x-reqmd.symbol-kind: const
trace: []
```

Snippet bounds.

### CODE-search-snippetLen-fd2ba7f: snippetLen
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 44
x-reqmd.symbol-kind: const
trace: []
```

Snippet bounds.

### CODE-search-posting-fd7f34b: posting
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 52
x-reqmd.symbol-kind: type
trace: []
```

posting is one document's weighted term frequency.

### CODE-search-TextIndex-5b46e10: TextIndex
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 59
x-reqmd.symbol-kind: type
trace: []
```

TextIndex is an immutable BM25 index: built once from records and then read
concurrently by HTTP handlers without locking.

#### CODE-search-Len-935f799: Len
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 111
x-reqmd.symbol-kind: method
trace: []
```

Len returns the number of indexed records.

#### CODE-search-Records-82514cc: Records
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 114
x-reqmd.symbol-kind: method
trace: []
```

Records returns the indexed records in index order. Do not mutate the result.

#### CODE-search-Search-1524bfa: Search
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 118
x-reqmd.symbol-kind: method
trace: []
```

Search runs the query against the index. The zero-value Query returns no hits
and facets over every record.

#### CODE-search-search-38f06da: search
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 128
x-reqmd.symbol-kind: method
trace: []
```

search is Search with an explicit hit cap, so a hybrid can fuse more
candidates than /api/search is allowed to return. It also returns every
matched row in rank order: Hits is capped, while Total and Facets count the
whole matched set, and a hybrid needs that set to count a vector-only
neighbour on top of it without counting a cap-hidden text match twice.

#### CODE-search-scope-4ad6326: scope
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 243
x-reqmd.symbol-kind: method
trace: []
```

scope returns the indexes of the records that pass every filter, in record
order.

#### CODE-search-addTermScore-cddf61f: addTermScore
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 292
x-reqmd.symbol-kind: method
trace: []
```

addTermScore accumulates one term's BM25 contribution, scaled by factor, for
every in-scope document.

#### CODE-search-addPrefixScores-a322ffa: addPrefixScores
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 313
x-reqmd.symbol-kind: method
trace: []
```

addPrefixScores scores the vocabulary terms that extend the last query term
at half weight, so typing "temperat" already finds "temperature".

#### CODE-search-facets-37f1dfa: facets
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 349
x-reqmd.symbol-kind: method
trace: []
```

facets counts the four dimensions over the given records.

### CODE-search-NewTextIndex-5b76e60: NewTextIndex
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 69
x-reqmd.symbol-kind: function
trace: []
```

NewTextIndex builds the immutable index over recs. The caller keeps ownership
of the slice but must not mutate it afterwards.

### CODE-search-candidate-21d92f4: candidate
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 157
x-reqmd.symbol-kind: type
trace: []
```

### CODE-search-clampLimit-6ab7c01: clampLimit
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 216
x-reqmd.symbol-kind: function
trace: []
```

clampLimit applies the documented default and maximum.

### CODE-search-recordLess-28f14db: recordLess
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 228
x-reqmd.symbol-kind: function
trace: []
```

recordLess is the canonical record order (DocID, Href, ID) of decision 2.1,
used to break score ties, so tied hits order as CompactScript does.

### CODE-search-hasAllTags-97eb459: hasAllTags
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 274
x-reqmd.symbol-kind: function
trace: []
```

hasAllTags reports whether every "path=value" filter is present in tags.

### CODE-search-inverseDocFreq-01722b7: inverseDocFreq
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 333
x-reqmd.symbol-kind: function
trace: []
```

inverseDocFreq is the BM25 idf, floored above zero for terms in most
documents.

### CODE-search-newFacets-2cda67b: newFacets
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 339
x-reqmd.symbol-kind: function
trace: []
```

newFacets returns the four facet dimensions with non-nil maps, so JSON always
carries the keys.

### CODE-search-countFacet-f281c6d: countFacet
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 362
x-reqmd.symbol-kind: function
trace: []
```

countFacet bumps one facet value, ignoring values a record does not carry.

### CODE-search-tokenize-aa4e782: tokenize
```yaml reqmd
status: approved
x-reqmd.heuristic-trace:
  - SYS-001
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 372
x-reqmd.symbol-kind: function
trace: []
```

tokenize lowercases and splits s into identifier runs plus their alnum
sub-tokens, so "SYS-001" also indexes "sys" and "001". The input is NFC
normalized first, so a decomposed "cafe" + U+0301 is the same term as "café".

### CODE-search-isIdentRune-bed5b9f: isIdentRune
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 403
x-reqmd.symbol-kind: function
trace: []
```

isIdentRune reports the identifier characters: letters, digits, hyphen,
underscore and slash. Everything else separates terms.

### CODE-search-appendIdentifier-3e25898: appendIdentifier
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 409
x-reqmd.symbol-kind: function
trace: []
```

appendIdentifier emits one identifier run whole and then its alphanumeric
sub-tokens, split on hyphen, underscore, slash and letter/digit transitions.

### CODE-search-normalizeTerm-f45af2c: normalizeTerm
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 461
x-reqmd.symbol-kind: function
trace: []
```

normalizeTerm applies the lightweight stemming: no single-character
non-numeric terms, no trailing plural "s". A possessive needs no trim here:
the apostrophe is not an identifier rune, so tokenize already splits it off.

### CODE-search-allDigits-faa8e90: allDigits
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 472
x-reqmd.symbol-kind: function
trace: []
```

allDigits reports whether s is a non-empty run of ASCII digits.

### CODE-search-hasPrefixFold-2fb6382: hasPrefixFold
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 485
x-reqmd.symbol-kind: function
trace: []
```

hasPrefixFold reports a case-insensitive prefix match.

### CODE-search-makeSnippet-cdf849a: makeSnippet
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 492
x-reqmd.symbol-kind: function
trace: []
```

makeSnippet returns plain text around the first query match, preferring the
body and falling back to the rationale, the attribute text, then the body
head.

### CODE-search-matchWindow-1fedd18: matchWindow
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 502
x-reqmd.symbol-kind: function
trace: []
```

matchWindow cuts a snippet around the earliest occurrence of any term.

### CODE-search-matchRuneOffset-c34ad77: matchRuneOffset
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 530
x-reqmd.symbol-kind: function
trace: []
```

matchRuneOffset returns the rune offset of the earliest case-insensitive term
occurrence in text, or false. The byte index comes from the lowered copy, so it
is converted to a rune offset before the caller slices the original: the window
never lands mid-character. strings.ToLower maps runes one to one, so the two
rune counts agree.

### CODE-search-clipRunes-eb81e9a: clipRunes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/bm25.go
x-reqmd.source-line: 549
x-reqmd.symbol-kind: function
trace: []
```

clipRunes returns at most max characters of s, ending with an ellipsis when it
had to cut.

## internal/search/doc.go
### CODE-search-Record-b316442: Record
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 19
x-reqmd.symbol-kind: type
trace: []
```

Record is one requirement's flattened, searchable form.

### CODE-search-Doc-ae4e8f7: Doc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 37
x-reqmd.symbol-kind: type
trace: []
```

Doc is the document context a requirement is projected into. Href and
Verdict may be nil (then Href is "" and Verdict is "none").

#### CODE-search-VerdictOf-3727abd: VerdictOf
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 47
x-reqmd.symbol-kind: method
trace: []
```

VerdictOf reports a requirement's verification state in record spelling: the
graph spells "no verdict" empty, the record and the client spell it "none".

### CODE-search-recordBodyLimit-a3ea245: recordBodyLimit
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 59
x-reqmd.symbol-kind: const
trace: []
```

Limits on the retained prose: the index is resident, so the body is capped at
a couple of pages of plain text and the rationale at a paragraph.

### CODE-search-recordRationaleLimit-bc42372: recordRationaleLimit
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 59
x-reqmd.symbol-kind: const
trace: []
```

Limits on the retained prose: the index is resident, so the body is capped at
a couple of pages of plain text and the rationale at a paragraph.

### CODE-search-verdictNone-ee15326: verdictNone
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 66
x-reqmd.symbol-kind: const
trace: []
```

verdictNone is the record spelling of "no verification state" (the graph
reports that case as an empty string).

### CODE-search-attrImported-d38e3d8: attrImported
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 70
x-reqmd.symbol-kind: const
trace: []
```

attrImported marks a requirement imported from source code; imported proxies
are never indexed.

### CODE-search-resultPrefix-3db081e: resultPrefix
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 74
x-reqmd.symbol-kind: const
trace: []
```

Synthetic-ID prefixes: verification results and test cases are tool output,
not authored requirements.

### CODE-search-testCasePrefix-e82addf: testCasePrefix
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 74
x-reqmd.symbol-kind: const
trace: []
```

Synthetic-ID prefixes: verification results and test cases are tool output,
not authored requirements.

### CODE-search-RecordFrom-4266106: RecordFrom
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 81
x-reqmd.symbol-kind: function
trace: []
```

RecordFrom projects one content node. ok is false for sections, synthetic
RESULT:/TC: nodes, and requirements with x-reqmd.imported == true.

### CODE-search-recordKey-8c75229: recordKey
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 114
x-reqmd.symbol-kind: function
trace: []
```

recordKey names a requirement globally: two documents may share IDs.

### CODE-search-recordStatus-ec4674c: recordStatus
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 122
x-reqmd.symbol-kind: function
trace: []
```

recordStatus reads the status attribute, which defaults to approved.

### CODE-search-isImported-b1ca427: isImported
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 132
x-reqmd.symbol-kind: function
trace: []
```

isImported reports whether the requirement is a proxy imported from source
code. The attribute is schema-declared, so it arrives as a bool from YAML or
as a string from other producers.

### CODE-search-SortRecords-3f8399b: SortRecords
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 148
x-reqmd.symbol-kind: function
trace: []
```

SortRecords sorts in place by (DocID, Href, ID) then Key: the canonical
order that makes every emitted index byte-reproducible.

### CODE-search-attrsPromoted-a5aeae5: attrsPromoted
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 166
x-reqmd.symbol-kind: var
trace: []
```

Built-in attributes already carried by a dedicated Record field. Indexing them
as text would make `status approved` match nearly every requirement.

### CODE-search-maxAttrDepth-848e109: maxAttrDepth
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 179
x-reqmd.symbol-kind: const
trace: []
```

Attribute projection limits: the depth cap keeps a pathological schema from
exploding one record, and the tag value cap keeps high-cardinality prose out
of the facet vocabulary.

### CODE-search-maxTagValueLen-20e108d: maxTagValueLen
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 179
x-reqmd.symbol-kind: const
trace: []
```

Attribute projection limits: the depth cap keeps a pathological schema from
exploding one record, and the tag value cap keeps high-cardinality prose out
of the facet vocabulary.

### CODE-search-projectAttrs-8784e80: projectAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 187
x-reqmd.symbol-kind: function
trace: []
```

projectAttrs flattens a requirement's custom attributes into searchable text
and low-cardinality "path=value" tags. Output order is deterministic: maps are
walked in sorted key order and the tags are sorted and deduplicated.

### CODE-search-walkAttrs-e6c3c0a: walkAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 197
x-reqmd.symbol-kind: function
trace: []
```

walkAttrs projects one attribute value. Array indices are dropped from the
path so interfaces[0].protocol and interfaces[1].protocol share a path.

### CODE-search-walkScalar-5bf6d66: walkScalar
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 231
x-reqmd.symbol-kind: function
trace: []
```

walkScalar appends one scalar leaf: always to AttrsText, and to AttrTags only
when the value is low-cardinality (a bool or a short non-URL string).

### CODE-search-tagValueAllowed-3624f22: tagValueAllowed
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 251
x-reqmd.symbol-kind: function
trace: []
```

tagValueAllowed reports whether a string value is a facet-worthy tag rather
than prose or a link.

### CODE-search-joinPath-25d2934: joinPath
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 263
x-reqmd.symbol-kind: function
trace: []
```

joinPath appends one key to a dotted attribute path.

### CODE-search-sortedKeys-4724f16: sortedKeys
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 271
x-reqmd.symbol-kind: function
trace: []
```

sortedKeys returns the map's keys in sorted order (deterministic projection).

### CODE-search-sortedStringKeys-e7363cb: sortedStringKeys
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 281
x-reqmd.symbol-kind: function
trace: []
```

sortedStringKeys returns the map's keys in sorted order.

### CODE-search-dedupeStrings-aa9625a: dedupeStrings
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 291
x-reqmd.symbol-kind: function
trace: []
```

dedupeStrings drops consecutive duplicates from a sorted slice.

### CODE-search-truncateRunes-e192ce6: truncateRunes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 305
x-reqmd.symbol-kind: function
trace: []
```

truncateRunes cuts s to at most max characters on a rune boundary.

### CODE-search-StripMarkdown-22f8bc6: StripMarkdown
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 325
x-reqmd.symbol-kind: function
trace: []
```

StripMarkdown converts requirement prose to plain text: fenced mermaid blocks
are dropped entirely, then formatting syntax is removed (link text is kept,
URLs dropped), whitespace collapsed.

### CODE-search-stripInlineSyntax-1fefdad: stripInlineSyntax
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 357
x-reqmd.symbol-kind: function
trace: []
```

stripInlineSyntax removes one line's inline Markdown, keeping the text.

### CODE-search-fenceOpen-fa3c284: fenceOpen
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 376
x-reqmd.symbol-kind: function
trace: []
```

fenceOpen reports whether a trimmed line opens a code fence, returning its
fence character run and the info string.

### CODE-search-isFenceClose-5ef5964: isFenceClose
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 394
x-reqmd.symbol-kind: function
trace: []
```

isFenceClose reports whether a trimmed line closes the open fence run.

### CODE-search-firstWord-871dc2b: firstWord
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 412
x-reqmd.symbol-kind: function
trace: []
```

firstWord returns the first whitespace-separated word of s.

### CODE-search-stripBlockquote-97fb980: stripBlockquote
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 420
x-reqmd.symbol-kind: function
trace: []
```

stripBlockquote removes leading ">" markers.

### CODE-search-stripHeading-aa52a0f: stripHeading
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 428
x-reqmd.symbol-kind: function
trace: []
```

stripHeading removes leading "#" markers.

### CODE-search-stripListMarker-f4e74b1: stripListMarker
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 443
x-reqmd.symbol-kind: function
trace: []
```

stripListMarker removes a leading bullet or ordered-list marker.

### CODE-search-stripLinks-aa59e54: stripLinks
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 463
x-reqmd.symbol-kind: function
trace: []
```

stripLinks rewrites markdown links and images to their text, dropping URLs.

### CODE-search-stripEmphasis-a7a834d: stripEmphasis
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 490
x-reqmd.symbol-kind: function
trace: []
```

stripEmphasis drops "*" markers and "_" markers that delimit emphasis, while
leaving intra-word underscores (snake_case, CAN_FRAME) intact.

### CODE-search-isWordRune-223c06b: isWordRune
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 510
x-reqmd.symbol-kind: function
trace: []
```

isWordRune reports whether r belongs to an identifier rather than emphasis
syntax.

### CODE-search-isTableSeparator-3d0c4a0: isTableSeparator
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 515
x-reqmd.symbol-kind: function
trace: []
```

isTableSeparator reports whether a line is a table's |---|---| rule row.

### CODE-search-collapseSpaces-a08c4a7: collapseSpaces
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/doc.go
x-reqmd.source-line: 532
x-reqmd.symbol-kind: function
trace: []
```

collapseSpaces rewrites every whitespace run as one space and trims.

## internal/search/query.go
### CODE-search-Query-07e94c1: Query
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/query.go
x-reqmd.source-line: 7
x-reqmd.symbol-kind: type
trace: []
```

Query is one search request: free text plus optional AND-combined filters.
Limit is clamped by the index (default 20, max 50).

### CODE-search-Hit-c611204: Hit
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/query.go
x-reqmd.source-line: 19
x-reqmd.symbol-kind: type
trace: []
```

Hit is one result row, spelled as the client reads it. Snippet is plain text;
the client escapes and highlights it, so no HTML ever leaves Go.

### CODE-search-Semantic-0262143: Semantic
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/query.go
x-reqmd.source-line: 34
x-reqmd.symbol-kind: type
trace: []
```

Semantic reports the state of the optional semantic engine. CS1 only ever
reports the disabled state.

### CODE-search-Facets-bc6d6ab: Facets
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/query.go
x-reqmd.source-line: 42
x-reqmd.symbol-kind: type
trace: []
```

Facets holds the counts per facet dimension: doc, level, status, verdict.

### CODE-search-Response-3d4c080: Response
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/query.go
x-reqmd.source-line: 45
x-reqmd.symbol-kind: type
trace: []
```

Response is the /api/search envelope.

### CODE-search-CompactRecord-56cf7f9: CompactRecord
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/query.go
x-reqmd.source-line: 55
x-reqmd.symbol-kind: type
trace: []
```

CompactRecord is the export-index form: metadata and tags only, with no body,
rationale or attribute text.

### CODE-search-compactScriptPrefix-cce34fb: compactScriptPrefix
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/query.go
x-reqmd.source-line: 68
x-reqmd.symbol-kind: const
trace: []
```

compactScriptPrefix assigns the index to the window global the client reads.

### CODE-search-CompactScript-910f527: CompactScript
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/query.go
x-reqmd.source-line: 72
x-reqmd.symbol-kind: function
trace: []
```

CompactScript renders "window.__REQMD_SEARCH_INDEX__=<json>;\n", sorted and
byte-deterministic (json.Marshal escapes <,>,& so </script> cannot break out).

## internal/search/search\_test.go
### CODE-search-testDoc-7512b73: testDoc
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/search_test.go
x-reqmd.source-line: 15
x-reqmd.symbol-kind: function
trace: []
```

testDoc is the document context the projection tests use.

### CODE-search-TestRecordFromExclusions-800a99b: TestRecordFromExclusions
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/search_test.go
x-reqmd.source-line: 27
x-reqmd.symbol-kind: function
trace:
  - CODE-search-RecordFrom-4266106
```

### CODE-search-TestRecordFromDefaults-747c04c: TestRecordFromDefaults
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/search_test.go
x-reqmd.source-line: 60
x-reqmd.symbol-kind: function
trace:
  - CODE-search-RecordFrom-4266106
```

### CODE-search-TestRecordFromProseLimits-fc511d1: TestRecordFromProseLimits
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/search_test.go
x-reqmd.source-line: 114
x-reqmd.symbol-kind: function
trace:
  - CODE-search-RecordFrom-4266106
```

### CODE-search-TestProjectAttrs-6a3849c: TestProjectAttrs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/search_test.go
x-reqmd.source-line: 135
x-reqmd.symbol-kind: function
trace:
  - CODE-search-projectAttrs-8784e80
```

### CODE-search-sortedAndUnique-7b07ec8: sortedAndUnique
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/search_test.go
x-reqmd.source-line: 222
x-reqmd.symbol-kind: function
trace: []
```

sortedAndUnique reports whether tags are sorted with no duplicates.

### CODE-search-TestStripMarkdown-83583a2: TestStripMarkdown
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/search_test.go
x-reqmd.source-line: 231
x-reqmd.symbol-kind: function
trace:
  - CODE-search-StripMarkdown-22f8bc6
```

### CODE-search-TestSortRecordsDeterministic-487692b: TestSortRecordsDeterministic
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/search_test.go
x-reqmd.source-line: 298
x-reqmd.symbol-kind: function
trace:
  - CODE-search-SortRecords-3f8399b
```

### CODE-search-TestSearchTieBreakCanonicalOrder-597c6bc: TestSearchTieBreakCanonicalOrder
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/search_test.go
x-reqmd.source-line: 338
x-reqmd.symbol-kind: function
trace:
  - CODE-search-Search-1524bfa
```

### CODE-search-hitIDs-17d396e: hitIDs
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/search_test.go
x-reqmd.source-line: 362
x-reqmd.symbol-kind: function
trace: []
```

hitIDs joins a response's hit IDs for order comparisons.

### CODE-search-sameRecords-fffd095: sameRecords
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/search_test.go
x-reqmd.source-line: 372
x-reqmd.symbol-kind: function
trace: []
```

sameRecords reports whether two record slices hold the same records in the
same order.

### CODE-search-sampleRecords-2cbcb51: sampleRecords
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/search_test.go
x-reqmd.source-line: 385
x-reqmd.symbol-kind: function
trace: []
```

sampleRecords is a small cross-document record set, in canonical order.

### CODE-search-TestSearchTokenize-e54371e: TestSearchTokenize
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/search_test.go
x-reqmd.source-line: 395
x-reqmd.symbol-kind: function
trace:
  - CODE-search-Search-1524bfa
```

### CODE-search-TestSearchUnicodeNormalization-9f44aef: TestSearchUnicodeNormalization
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/search_test.go
x-reqmd.source-line: 419
x-reqmd.symbol-kind: function
trace:
  - CODE-search-Search-1524bfa
```

### CODE-search-TestTextIndexRanking-3f6992e: TestTextIndexRanking
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/search_test.go
x-reqmd.source-line: 449
x-reqmd.symbol-kind: function
trace:
  - CODE-search-TextIndex-5b46e10
```

### CODE-search-TestSearchPrefixShare-35030f2: TestSearchPrefixShare
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/search_test.go
x-reqmd.source-line: 532
x-reqmd.symbol-kind: function
trace:
  - CODE-search-Search-1524bfa
```

### CODE-search-TestSearchPrefixTermCap-6793d17: TestSearchPrefixTermCap
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/search_test.go
x-reqmd.source-line: 554
x-reqmd.symbol-kind: function
trace:
  - CODE-search-Search-1524bfa
```

### CODE-search-TestClampLimit-ebe972d: TestClampLimit
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/search_test.go
x-reqmd.source-line: 572
x-reqmd.symbol-kind: function
trace:
  - CODE-search-clampLimit-6ab7c01
```

### CODE-search-TestSearchDocTitle-8e06b43: TestSearchDocTitle
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/search_test.go
x-reqmd.source-line: 609
x-reqmd.symbol-kind: function
trace:
  - CODE-search-Search-1524bfa
```

### CODE-search-TestSearchFiltersAndFacets-32147af: TestSearchFiltersAndFacets
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/search_test.go
x-reqmd.source-line: 671
x-reqmd.symbol-kind: function
trace:
  - CODE-search-Search-1524bfa
```

### CODE-search-TestSearchSnippets-af6fead: TestSearchSnippets
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/search_test.go
x-reqmd.source-line: 738
x-reqmd.symbol-kind: function
trace:
  - CODE-search-Search-1524bfa
```

### CODE-search-TestCompactScript-fd11d03: TestCompactScript
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/search_test.go
x-reqmd.source-line: 815
x-reqmd.symbol-kind: function
trace:
  - CODE-search-CompactScript-910f527
```

### CODE-search-TestResponseJSONShape-0a8a0a3: TestResponseJSONShape
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/search_test.go
x-reqmd.source-line: 874
x-reqmd.symbol-kind: function
trace:
  - CODE-search-Response-3d4c080
```

### CODE-search-TestSearchConcurrent-c6803ea: TestSearchConcurrent
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/search_test.go
x-reqmd.source-line: 890
x-reqmd.symbol-kind: function
trace:
  - CODE-search-Search-1524bfa
```

## internal/search/semantic.go
### CODE-search-semanticDisabledLimit-ac7e5ae: semanticDisabledLimit
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 14
x-reqmd.symbol-kind: const
trace: []
```

Semantic statuses reported by SemanticEngine.State.

### CODE-search-semanticDisabledMemory-aa4978c: semanticDisabledMemory
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 14
x-reqmd.symbol-kind: const
trace: []
```

Semantic statuses reported by SemanticEngine.State.

### CODE-search-semanticError-204f86b: semanticError
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 14
x-reqmd.symbol-kind: const
trace: []
```

Semantic statuses reported by SemanticEngine.State.

### CODE-search-semanticIndexing-832e707: semanticIndexing
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 14
x-reqmd.symbol-kind: const
trace: []
```

Semantic statuses reported by SemanticEngine.State.

### CODE-search-semanticOff-9337620: semanticOff
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 14
x-reqmd.symbol-kind: const
trace: []
```

Semantic statuses reported by SemanticEngine.State.

### CODE-search-semanticReady-7965b2a: semanticReady
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 14
x-reqmd.symbol-kind: const
trace: []
```

Semantic statuses reported by SemanticEngine.State.

### CODE-search-semanticCandidates-011d095: semanticCandidates
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 25
x-reqmd.symbol-kind: const
trace: []
```

Hybrid search tuning: candidates per side, reciprocal rank fusion k, and the
cosine floor below which a vector neighbour is not a candidate at all.

### CODE-search-semanticCosineMin-ce139cc: semanticCosineMin
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 25
x-reqmd.symbol-kind: const
trace: []
```

Hybrid search tuning: candidates per side, reciprocal rank fusion k, and the
cosine floor below which a vector neighbour is not a candidate at all.

### CODE-search-semanticRRFK-2b98abc: semanticRRFK
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 25
x-reqmd.symbol-kind: const
trace: []
```

Hybrid search tuning: candidates per side, reciprocal rank fusion k, and the
cosine floor below which a vector neighbour is not a candidate at all.

### CODE-search-semanticBatch-c627c15: semanticBatch
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 34
x-reqmd.symbol-kind: const
trace: []
```

Embedding batches and quantisation: the embedder is called with at most
semanticBatch texts at a time, and a vector is renormalised only when it is
more than semanticNormTolerance away from unit length.

### CODE-search-semanticInt8Scale-4429c96: semanticInt8Scale
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 34
x-reqmd.symbol-kind: const
trace: []
```

Embedding batches and quantisation: the embedder is called with at most
semanticBatch texts at a time, and a vector is renormalised only when it is
more than semanticNormTolerance away from unit length.

### CODE-search-semanticNormTolerance-f457e34: semanticNormTolerance
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 34
x-reqmd.symbol-kind: const
trace: []
```

Embedding batches and quantisation: the embedder is called with at most
semanticBatch texts at a time, and a vector is renormalised only when it is
more than semanticNormTolerance away from unit length.

### CODE-search-semanticRecordBytes-bd42af1: semanticRecordBytes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 34
x-reqmd.symbol-kind: const
trace: []
```

Embedding batches and quantisation: the embedder is called with at most
semanticBatch texts at a time, and a vector is renormalised only when it is
more than semanticNormTolerance away from unit length.

### CODE-search-semanticAttrsLimit-d57119c: semanticAttrsLimit
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 47
x-reqmd.symbol-kind: const
trace: []
```

Limits on the text handed to the embedder: a couple of pages of prose plus
the attribute line, which caps the free-form attribute text.

### CODE-search-semanticTextLimit-4f20277: semanticTextLimit
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 47
x-reqmd.symbol-kind: const
trace: []
```

Limits on the text handed to the embedder: a couple of pages of prose plus
the attribute line, which caps the free-form attribute text.

### CODE-search-Embedder-fb4b1c7: Embedder
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 54
x-reqmd.symbol-kind: type
trace: []
```

Embedder turns text into one embedding vector per input. Dims is read once
per build; EncodeMany is the batched form used for indexing.

### CODE-search-SemanticConfig-7c079e1: SemanticConfig
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 63
x-reqmd.symbol-kind: type
trace: []
```

SemanticConfig configures the optional semantic engine. A nil Embedder means
semantic search is off; MemoryLimit nil means the process GOMEMLIMIT is read.

### CODE-search-cachedVec-a688291: cachedVec
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 72
x-reqmd.symbol-kind: type
trace: []
```

cachedVec is one record's quantised vector and the hash of the text it was
produced from, kept across builds so unchanged records are never re-embedded.

### CODE-search-semanticSnapshot-bad5563: semanticSnapshot
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 79
x-reqmd.symbol-kind: type
trace: []
```

semanticSnapshot is the immutable index Hybrid reads. Build publishes a new
snapshot instead of mutating the old one, so readers never lock a live index.

### CODE-search-SemanticEngine-d6c4b3d: SemanticEngine
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 90
x-reqmd.symbol-kind: type
trace: []
```

SemanticEngine is the optional vector half of the search: it embeds records in
the background and fuses vector neighbours with BM25 hits.

#### CODE-search-State-cd8ce02: State
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 118
x-reqmd.symbol-kind: method
trace: []
```

State returns the engine's current semantic status.

#### CODE-search-Build-315506f: Build
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 128
x-reqmd.symbol-kind: method
trace: []
```

Build rebuilds the vector index over recs and swaps it in. It never returns an
error and never panics: an oversized tree, a tight memory limit, a cancelled
context or a failing embedder all degrade to a documented state with the
previous snapshot either replaced by an empty one (hatches) or kept (cancel).

#### CODE-search-Hybrid-19b1f77: Hybrid
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 250
x-reqmd.symbol-kind: method
trace: []
```

Hybrid answers q from the text index, fusing vector neighbours in once the
engine is ready. A not-ready engine, an empty query, or a nil text index
degrades to plain full-text search.

#### CODE-search-Close-abdffdf: Close
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 270
x-reqmd.symbol-kind: method
trace: []
```

Close releases the embedder and drops the index. Later Build calls are no-ops.

#### CODE-search-hybrid-2418d97: hybrid
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 290
x-reqmd.symbol-kind: method
trace: []
```

hybrid fuses BM25 hits with vector neighbours by reciprocal rank.

#### CODE-search-allowedKeys-9470f67: allowedKeys
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 447
x-reqmd.symbol-kind: method
trace: []
```

allowedKeys is the set of record keys the query's filters accept. It reuses
the text index's scope so both fusion sides filter identically.

#### CODE-search-embedQuery-6c8aa3e: embedQuery
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 499
x-reqmd.symbol-kind: method
trace: []
```

embedQuery embeds and quantises the query, reporting false on failure so the
caller can fall back to full text.

#### CODE-search-textFallback-0bb1700: textFallback
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 512
x-reqmd.symbol-kind: method
trace: []
```

textFallback answers q from the text index alone.

#### CODE-search-degrade-ea83bd1: degrade
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 527
x-reqmd.symbol-kind: method
trace: []
```

degrade publishes a non-ready state with an empty vector store but keeps the
text index, so full-text search keeps answering through Hybrid.

#### CODE-search-memoryPressed-1aabbb0: memoryPressed
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 537
x-reqmd.symbol-kind: method
trace: []
```

memoryPressed reports whether the vector store would take more than a quarter
of the process memory limit.

#### CODE-search-isClosed-8f315f1: isClosed
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 549
x-reqmd.symbol-kind: method
trace: []
```

isClosed reports whether Close already ran.

### CODE-search-NewSemanticEngine-36233ed: NewSemanticEngine
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 105
x-reqmd.symbol-kind: function
trace: []
```

NewSemanticEngine returns an engine that reports "off" without an embedder and
"indexing" until the first Build completes with one.

### CODE-search-pending-58c55b2: pending
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 188
x-reqmd.symbol-kind: type
trace: []
```

### CODE-search-matchedRows-9f7eb08: matchedRows
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 394
x-reqmd.symbol-kind: function
trace: []
```

matchedRows maps the text index's matched rows onto snapshot rows, so the
fusion can tell a text match the hit cap hid from a vector-only neighbour.

### CODE-search-fusion-eda4803: fusion
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 406
x-reqmd.symbol-kind: type
trace: []
```

fusion is one record's position in the text list, the vector list, or both.

### CODE-search-semanticCandidate-123f0e4: semanticCandidate
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 414
x-reqmd.symbol-kind: type
trace: []
```

semanticCandidate is one vector neighbour: a record row and its cosine.

### CODE-search-semanticNeighbours-ef788f7: semanticNeighbours
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 421
x-reqmd.symbol-kind: function
trace: []
```

semanticNeighbours scans the flat vector store for the rows in scope whose
cosine clears the floor, best first.

### CODE-search-exactIDRow-ee09295: exactIDRow
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 461
x-reqmd.symbol-kind: function
trace: []
```

exactIDRow returns the first in-scope row whose ID matches the query exactly,
or -1. Rows are visited in index order so the pin is deterministic.

### CODE-search-fusionKind-e07d549: fusionKind
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 481
x-reqmd.symbol-kind: function
trace: []
```

fusionKind names how a fused candidate was found.

### CODE-search-rrfScore-a355643: rrfScore
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 493
x-reqmd.symbol-kind: function
trace: []
```

rrfScore is the reciprocal rank contribution of one list position.

### CODE-search-withSemantic-031de5b: withSemantic
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 520
x-reqmd.symbol-kind: function
trace: []
```

withSemantic overwrites the response's semantic block with the engine's state.

### CODE-search-countRecordFacets-d133047: countRecordFacets
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 556
x-reqmd.symbol-kind: function
trace: []
```

countRecordFacets bumps the four facet dimensions for one record.

### CODE-search-semanticKey-4ef189a: semanticKey
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 565
x-reqmd.symbol-kind: function
trace: []
```

semanticKey names a record in the vector store; hand-built records without a
key fall back to their hit identity so they are still indexed.

### CODE-search-recordIdent-89819ac: recordIdent
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 574
x-reqmd.symbol-kind: function
trace: []
```

recordIdent is the identity a text Hit carries, used to map BM25 hits back to
vector rows.

### CODE-search-hitIdent-42427de: hitIdent
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 579
x-reqmd.symbol-kind: function
trace: []
```

hitIdent spells a Hit's identity the same way recordIdent spells a Record's.

### CODE-search-BuildSemanticText-caaee8e: BuildSemanticText
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 587
x-reqmd.symbol-kind: function
trace: []
```

BuildSemanticText flattens a record into the text the embedder sees: the ID,
document title and title, the body, the rationale, then the attribute tags and
the head of the attribute text. Empty parts are omitted and the whole input is
capped.

### CODE-search-semanticAttrsLine-5f51c8f: semanticAttrsLine
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 611
x-reqmd.symbol-kind: function
trace: []
```

semanticAttrsLine joins the attribute tags with the capped attribute text.

### CODE-search-quantize-8bf165c: quantize
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 626
x-reqmd.symbol-kind: function
trace: []
```

quantize L2-normalises a vector when it is not already unit length and scales
it to the int8 range. An all-zero vector is the embedder's answer for text
whose tokens are all out of vocabulary: it quantises to a zero row, whose
cosine is 0 against everything and so never clears the neighbour floor, which
keeps one unreadable record from degrading the whole index. ok is false only
for a degenerate input — a wrong length or a non-finite component.

### CODE-search-cosine-b6a7540: cosine
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic.go
x-reqmd.source-line: 657
x-reqmd.symbol-kind: function
trace: []
```

cosine is the int8 dot product over the quantised scale, accumulated in int32.

## internal/search/semantic\_test.go
### CODE-search-fakeEmbedder-867a88a: fakeEmbedder
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 23
x-reqmd.symbol-kind: type
trace: []
```

fakeEmbedder is a deterministic stand-in for go-potion. Texts map to hashed
unit vectors unless a test pins an exact vector; counters are atomic so the
concurrency test can run under -race.

#### CODE-search-Dims-3b579a3: Dims
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 44
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-search-Encode-6cf6336: Encode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 49
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-search-EncodeMany-599b1e9: EncodeMany
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 54
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-search-Close-98447e8: Close
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 74
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-search-vector-80fe4f3: vector
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 79
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-search-pin-990f3a3: pin
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 94
x-reqmd.symbol-kind: method
trace: []
```

pin makes BuildSemanticText(rec) embed to v.

#### CODE-search-setErr-93a12bb: setErr
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 100
x-reqmd.symbol-kind: method
trace: []
```

### CODE-search-newFakeEmbedder-ea430da: newFakeEmbedder
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 40
x-reqmd.symbol-kind: function
trace: []
```

### CODE-search-closeGuardEmbedder-6aeaeba: closeGuardEmbedder
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 108
x-reqmd.symbol-kind: type
trace: []
```

closeGuardEmbedder records any Encode that runs after Close, the read/write
pair a race detector flags when the engine does not serialise them.

#### CODE-search-Encode-3be5b76: Encode
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 114
x-reqmd.symbol-kind: method
trace: []
```

#### CODE-search-Close-e948b28: Close
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 128
x-reqmd.symbol-kind: method
trace: []
```

### CODE-search-hashVector-2e15ef0: hashVector
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 135
x-reqmd.symbol-kind: function
trace: []
```

hashVector derives a deterministic unit vector from text (FNV-1a seeded
xorshift), so distinct texts are near-orthogonal without any randomness.

### CODE-search-basis-4953913: basis
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 159
x-reqmd.symbol-kind: function
trace: []
```

basis returns the i-th axis of the fake embedding space.

### CODE-search-testRecords-13c86e7: testRecords
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 166
x-reqmd.symbol-kind: function
trace: []
```

testRecords builds n synthetic requirements with stable keys and bodies.

### CODE-search-buildEngine-d6a4c67: buildEngine
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 185
x-reqmd.symbol-kind: function
trace: []
```

### CODE-search-TestBuildSemanticText-15ecada: TestBuildSemanticText
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 193
x-reqmd.symbol-kind: function
trace:
  - CODE-search-BuildSemanticText-caaee8e
```

### CODE-search-TestQuantizeCosineAccuracy-4eebca6: TestQuantizeCosineAccuracy
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 239
x-reqmd.symbol-kind: function
trace:
  - CODE-search-quantize-8bf165c
```

### CODE-search-TestSemanticVectorStoreSizes-ed748ed: TestSemanticVectorStoreSizes
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 295
x-reqmd.symbol-kind: function
trace:
  - CODE-search-Semantic-0262143
```

### CODE-search-TestSemanticIncrementalCache-4fe5cf1: TestSemanticIncrementalCache
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 324
x-reqmd.symbol-kind: function
trace:
  - CODE-search-Semantic-0262143
```

### CODE-search-TestSemanticMemoryHatchBoundary-60eacec: TestSemanticMemoryHatchBoundary
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 366
x-reqmd.symbol-kind: function
trace:
  - CODE-search-Semantic-0262143
```

TestSemanticEscapeHatches pins that every hatch trips before the embedder
runs, and that the memory hatch uses exactly the documented per-record
overhead: a quarter of the limit is the boundary, one byte less trips it.

### CODE-search-TestSemanticEscapeHatches-8fa8876: TestSemanticEscapeHatches
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 394
x-reqmd.symbol-kind: function
trace:
  - CODE-search-Semantic-0262143
```

### CODE-search-TestSemanticZeroVectorRecord-ef8f7c3: TestSemanticZeroVectorRecord
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 468
x-reqmd.symbol-kind: function
trace:
  - CODE-search-Semantic-0262143
```

TestSemanticZeroVectorRecord pins that one out-of-vocabulary record — which
go-potion embeds as all zeros — cannot degrade the whole index.

### CODE-search-TestSemanticCosineFloor-7a76efa: TestSemanticCosineFloor
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 508
x-reqmd.symbol-kind: function
trace:
  - CODE-search-Semantic-0262143
```

TestSemanticCosineFloor pins the neighbour floor: a vector just below it is
not a candidate, a vector just above it is.

### CODE-search-TestSemanticRRFConstant-7526ba7: TestSemanticRRFConstant
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 543
x-reqmd.symbol-kind: function
trace:
  - CODE-search-Semantic-0262143
```

TestSemanticRRFConstant pins reciprocal rank fusion: k is 60 and rank 1 is
worth 1/61.

### CODE-search-TestSemanticHybridLimitClamp-e942d8b: TestSemanticHybridLimitClamp
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 563
x-reqmd.symbol-kind: function
trace:
  - CODE-search-Semantic-0262143
```

TestSemanticHybridLimitClamp pins that a hybrid answer keeps the documented
default and maximum even when the query asks for more.

### CODE-search-TestSemanticMaxReqsBeforeDims-abcfa16: TestSemanticMaxReqsBeforeDims
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 592
x-reqmd.symbol-kind: function
trace:
  - CODE-search-Semantic-0262143
```

TestSemanticMaxReqsBeforeDims pins decision D7: the record-count hatch trips
before the model's dimensions are ever read.

### CODE-search-fusionRecords-0cbe2f3: fusionRecords
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 609
x-reqmd.symbol-kind: function
trace: []
```

fusionRecords is the fixture the fusion, filter and pinning tests share.

### CODE-search-nearVector-35a2772: nearVector
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 643
x-reqmd.symbol-kind: function
trace: []
```

nearVector returns a unit vector leaning toward axis primary at cosine want,
with the remaining magnitude on axis secondary.

### CODE-search-TestSemanticHybridFusion-7bae6dd: TestSemanticHybridFusion
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 650
x-reqmd.symbol-kind: function
trace:
  - CODE-search-Semantic-0262143
```

### CODE-search-TestSemanticHybridTotalMatchesTextPath-81106f6: TestSemanticHybridTotalMatchesTextPath
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 700
x-reqmd.symbol-kind: function
trace:
  - CODE-search-Semantic-0262143
```

### CODE-search-TestSemanticHybridTotalNoDoubleCount-04f30c6: TestSemanticHybridTotalNoDoubleCount
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 748
x-reqmd.symbol-kind: function
trace:
  - CODE-search-Semantic-0262143
```

TestSemanticHybridTotalNoDoubleCount pins that a text match the fusion's
candidate cap hid is still a text match: it may not be counted again as a
vector-only neighbour.

### CODE-search-facetSum-57b9415: facetSum
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 798
x-reqmd.symbol-kind: function
trace: []
```

facetSum adds up one facet dimension.

### CODE-search-TestSemanticHybridSemanticOnlyCounts-02c659b: TestSemanticHybridSemanticOnlyCounts
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 806
x-reqmd.symbol-kind: function
trace:
  - CODE-search-Semantic-0262143
```

### CODE-search-TestSemanticHybridFilters-e37ba0c: TestSemanticHybridFilters
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 836
x-reqmd.symbol-kind: function
trace:
  - CODE-search-Semantic-0262143
```

### CODE-search-TestSemanticHybridExactIDPinned-69e6d63: TestSemanticHybridExactIDPinned
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 886
x-reqmd.symbol-kind: function
trace:
  - CODE-search-Semantic-0262143
```

### CODE-search-TestSemanticHybridFallback-d2a643b: TestSemanticHybridFallback
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 931
x-reqmd.symbol-kind: function
trace:
  - CODE-search-Semantic-0262143
```

### CODE-search-TestSemanticHybridPunctuationQuery-afbb0dd: TestSemanticHybridPunctuationQuery
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 979
x-reqmd.symbol-kind: function
trace:
  - CODE-search-Semantic-0262143
```

### CODE-search-TestSemanticDuplicateKeys-2a8472c: TestSemanticDuplicateKeys
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 1007
x-reqmd.symbol-kind: function
trace:
  - CODE-search-Semantic-0262143
```

### CODE-search-TestSemanticSkipsImportedRecords-4ecda95: TestSemanticSkipsImportedRecords
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 1042
x-reqmd.symbol-kind: function
trace:
  - CODE-search-Semantic-0262143
```

### CODE-search-TestSemanticBuildCancellation-44aee16: TestSemanticBuildCancellation
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 1073
x-reqmd.symbol-kind: function
trace:
  - CODE-search-Semantic-0262143
```

### CODE-search-TestSemanticBuildCancelledDuringLastBatch-36bee8b: TestSemanticBuildCancelledDuringLastBatch
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 1095
x-reqmd.symbol-kind: function
trace:
  - CODE-search-Semantic-0262143
```

### CODE-search-TestSemanticClose-72a70ad: TestSemanticClose
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 1123
x-reqmd.symbol-kind: function
trace:
  - CODE-search-Semantic-0262143
```

### CODE-search-TestSemanticHybridConcurrentWithBuild-43c4f4c: TestSemanticHybridConcurrentWithBuild
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 1144
x-reqmd.symbol-kind: function
trace:
  - CODE-search-Semantic-0262143
```

### CODE-search-TestSemanticCloseConcurrentWithHybrid-32abbfa: TestSemanticCloseConcurrentWithHybrid
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 1181
x-reqmd.symbol-kind: function
trace:
  - CODE-search-Semantic-0262143
```

### CODE-search-randomUnit-4c688da: randomUnit
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 1228
x-reqmd.symbol-kind: function
trace: []
```

randomUnit returns a pseudo-random unit vector from rnd.

### CODE-search-floatCosine-5fae2bc: floatCosine
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 1244
x-reqmd.symbol-kind: function
trace: []
```

floatCosine is the float32 reference the quantised cosine is compared to.

### CODE-search-TestTextCandidateCapForHybrid-705268c: TestTextCandidateCapForHybrid
```yaml reqmd
status: approved
x-reqmd.imported: true
x-reqmd.source-file: internal/search/semantic_test.go
x-reqmd.source-line: 1255
x-reqmd.symbol-kind: function
trace: []
```

TestTextCandidateCapForHybrid pins the two caps: the exported Search keeps
the documented 50-hit ceiling, while the unexported cap lets the fusion see
semanticCandidates text rows.

