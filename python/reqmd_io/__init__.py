"""reqmd_io — build reqmd exchange-format bundles from Python.

A thin, dependency-free helper for writing reqmd importers. It only produces
the JSON exchange format; reqmd-import is the single renderer that turns that
into reqmd documents (schema.yaml + .md). This library deliberately contains
no Markdown or YAML logic, so it cannot drift from the Go renderer.

The classes below mirror `reqmd-import/exchange` field for field, so a producer
cannot emit a key the renderer does not know (it rejects unknown fields).

Typical importer::

    from reqmd_io import Bundle, Document, Requirement, Section, XReqmd

    doc = Document(key="brakes", title="Brakes Module",
                   x_reqmd=XReqmd(id_prefix="DOORS-",
                                  level="stakeholder-requirements"),
                   properties={"priority": {"type": "string"}},
                   required=["priority"])

    doc.add(Section(title="Hydraulics", body="The hydraulic circuit."))
    for item in doors_module.objects:
        doc.add(
            Requirement(key=item.number, title=item.heading, body=item.text,
                        status=item.status, fields={"priority": item.priority},
                        links=[link.target_key for link in item.links],
                        refs=[link.external_id for link in item.external_links]),
            parent=item.parent_number,
        )

    Bundle([doc]).write("doors-brakes.json")

Then::

    reqmd-import doors-brakes.json -o spec/00-doors/
"""

from __future__ import annotations

import json
import re
import sys
from dataclasses import dataclass, field
from typing import Any

SCHEMA_URL = "https://reqmd.dev/exchange/v1/schema.json"

KIND_REQUIREMENT = "requirement"
KIND_SECTION = "section"

# The grammar reqmd accepts for every trace ref. It exists three times: here,
# in reqmd-import/exchange's TraceRefPattern, and as the published schema's
# `refs` pattern. The Go test asserts the first two agree and
# tests/test_reqmd_io.py asserts this copy does too, so a change to any one
# fails.
TRACE_REF_PATTERN = re.compile(
    r"^([a-z0-9_-]+/)?([A-Z][A-Z0-9]*(-[A-Z0-9]+)*-[A-Z]*[0-9]+"
    r"|[A-Z][A-Z0-9]*(-[A-Za-z0-9_]+){2,}-[0-9a-f]{7})(~[0-9]+)?$"
)

__all__ = [
    "SCHEMA_URL",
    "TRACE_REF_PATTERN",
    "KIND_REQUIREMENT",
    "KIND_SECTION",
    "Bundle",
    "Document",
    "Item",
    "Requirement",
    "Section",
    "Upstream",
    "XReqmd",
    "is_trace_ref",
]


def is_trace_ref(value: str) -> bool:
    """Report whether ``value`` is a trace ref reqmd accepts.

    Refs and resolved links land in the rendered ``trace:`` list, which reqmd
    validates as a whole — a ref outside this grammar makes the rendered tree
    invalid, after the import has already "succeeded". Check here first.
    """
    return TRACE_REF_PATTERN.fullmatch(value) is not None


def _clean(data: dict[str, Any]) -> dict[str, Any]:
    """Drop empty values so the emitted bundle stays small (mirrors the Go
    side's `omitempty`)."""
    return {k: v for k, v in data.items() if v not in ("", None, [], {})}


@dataclass
class Upstream:
    """A document's ``x-reqmd.upstream`` block."""

    sources: list[str] = field(default_factory=list)

    def to_dict(self) -> dict[str, Any]:
        return _clean({"sources": self.sources})


@dataclass
class XReqmd:
    """Every reqmd-specific decision for one document.

    A producer that only knows the neutral part of the format passes no
    ``x_reqmd`` at all; without ``id_prefix`` a requirement's ID is its bare
    key.
    """

    # Prepended to every requirement key to form the reqmd ID.
    id_prefix: str = ""
    # x-reqmd.level: the document's V-model level.
    level: str = ""
    # x-reqmd.document-id: qualifies emitted trace refs.
    document_id: str = ""
    upstream: Upstream | None = None
    # x-reqmd.requires-trace-from: the document-wide downstream coverage
    # expectation. None means "not declared"; an empty list is the explicit
    # opt-out ("no downstream coverage expected"), which is why the two states
    # stay distinct instead of collapsing into "no value".
    requires_trace_from: list[str] | None = None
    # A mirror of content authored elsewhere.
    external: bool = False
    # Output directory relative to the output root; defaults to the document key.
    dir: str = ""
    # The .md filename inside the document directory.
    file: str = ""
    # Import origin this document belongs to; the renderer defaults it from the
    # output directory's base name when a producer omits it.
    imported_from: str = ""

    def to_dict(self) -> dict[str, Any]:
        out: dict[str, Any] = {
            "id-prefix": self.id_prefix,
            "level": self.level,
            "document-id": self.document_id,
            "upstream": self.upstream.to_dict() if self.upstream is not None else None,
            "requires-trace-from": None
            if self.requires_trace_from is None
            else list(self.requires_trace_from),
            "external": self.external,
            "dir": self.dir,
            "file": self.file,
            "imported-from": self.imported_from,
        }
        return {k: v for k, v in out.items() if v is not None and v != "" and v is not False}


@dataclass
class Item:
    """One content item.

    ``kind`` is the only difference between content and structure: a
    requirement renders a reqmd block, a section renders structure only. Items
    nest through ``children``; the flat ``parent`` argument of
    :meth:`Document.add` is resolved into that tree, so a producer that holds a
    flat table never has to build it by hand.
    """

    kind: str = KIND_REQUIREMENT
    key: str = ""
    title: str = ""
    body: str = ""
    fields: dict[str, Any] = field(default_factory=dict)
    status: str = ""
    links: list[str] = field(default_factory=list)
    refs: list[str] = field(default_factory=list)
    children: list[Item] = field(default_factory=list)

    def to_dict(self) -> dict[str, Any]:
        data = {
            "kind": self.kind,
            "key": self.key,
            "title": self.title,
            "body": self.body,
            "fields": self.fields,
            "status": self.status,
            "links": self.links,
            "refs": self.refs,
            "children": [c.to_dict() for c in self.children],
        }
        return _clean(data)


@dataclass
class Requirement(Item):
    """One imported requirement, identified by the source tool's own stable id.

    ``key`` and ``title`` are required: the rendered reqmd ID is the owning
    document's ``id_prefix`` + ``key``, and the block belongs to a heading, so a
    titleless requirement is rejected. ``links`` name other items by key
    (``"17"`` in the same document, ``"brakes/17"`` across documents). ``refs``
    hold external requirement IDs; they are passed through verbatim but must be
    valid reqmd IDs, because they land in the rendered trace list — see
    :func:`is_trace_ref`.
    """

    kind: str = KIND_REQUIREMENT


@dataclass
class Section(Item):
    """Structure: a heading with prose and children, never a reqmd block.

    A section carries no ``fields``, ``status``, ``links`` or ``refs``; all are
    rejected by the renderer, which has no block to put them in. An untitled
    section renders as a plain prose block.
    """

    kind: str = KIND_SECTION


@dataclass
class Document:
    """One reqmd document: a schema plus, when it has items, one Markdown file.

    ``key`` and ``title`` are required. Everything reqmd-specific lives in
    ``x_reqmd``; a producer that knows nothing about reqmd leaves it as None.
    """

    key: str = ""
    title: str = ""
    body: str = ""
    items: list[Item] = field(default_factory=list)
    properties: dict[str, Any] = field(default_factory=dict)
    required: list[str] = field(default_factory=list)
    x_reqmd: XReqmd | None = None
    # Pending (item, parent key) pairs; folded into `items` by `_resolve`.
    _adds: list[tuple[Item, str]] = field(default_factory=list, repr=False, compare=False)

    def add(self, item: Item, parent: str = "") -> Document:
        """Append an item, under ``parent`` when given. Returns self.

        ``parent`` may be added before or after this call: pending adds are
        folded into the tree by the first :meth:`to_dict`, so a flat source
        table (DOORS objects, CSV rows) stays one flat loop and no importer has
        to re-implement nesting.
        """
        self._adds.append((item, parent))
        return self

    def _resolve(self) -> list[Item]:
        """Fold the pending adds into the item tree, once."""
        if not self._adds:
            return self.items
        index: dict[str, Item] = {}

        def collect(items: list[Item]) -> None:
            for it in items:
                if it.key:
                    index.setdefault(it.key, it)
                collect(it.children)

        collect(self.items)
        # Index the pending items first: a parent may itself still be pending.
        collect([it for it, _ in self._adds])
        for item, parent in self._adds:
            if not parent:
                self.items.append(item)
                continue
            target = index.get(parent)
            if target is None:
                raise KeyError(f"document {self.key!r}: no item with key {parent!r}")
            target.children.append(item)
        self._adds.clear()
        return self.items

    def to_dict(self) -> dict[str, Any]:
        # `key` and `title` are emitted even when empty: the Go encoder declares
        # no `omitempty` on either, so a bundle built here stays byte-identical
        # to the extractor's for the same input. (Item's `key`/`title` do carry
        # `omitempty`, which is why Item.to_dict cleans them.)
        data: dict[str, Any] = {
            "body": self.body,
            "items": [i.to_dict() for i in self._resolve()],
            "properties": self.properties,
            "required": self.required,
            "x-reqmd": self.x_reqmd.to_dict() if self.x_reqmd is not None else None,
        }
        return {"key": self.key, "title": self.title, **_clean(data)}


@dataclass
class Bundle:
    """A list of documents: the root of the exchange format."""

    documents: list[Document] = field(default_factory=list)

    def add(self, document: Document) -> Bundle:
        """Append a document. Returns self so calls can be chained."""
        self.documents.append(document)
        return self

    def to_dict(self) -> dict[str, Any]:
        return {
            "$schema": SCHEMA_URL,
            "documents": [d.to_dict() for d in self.documents],
        }

    def to_json(self, indent: int = 2) -> str:
        return json.dumps(self.to_dict(), indent=indent, ensure_ascii=False) + "\n"

    def write(self, path: str = "-") -> None:
        """Write the bundle to ``path``; ``"-"`` (the default) writes to stdout."""
        if path in ("-", ""):
            sys.stdout.write(self.to_json())
            return
        try:
            with open(path, "w", encoding="utf-8") as fh:
                fh.write(self.to_json())
        except OSError as exc:
            raise OSError(f"cannot write bundle to {path}: {exc}") from exc
