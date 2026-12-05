"""Tests for the reqmd_io exchange-bundle builder."""

from __future__ import annotations

import io
import json
import sys
import tempfile
import unittest
from contextlib import redirect_stdout
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))

from reqmd_io import (  # noqa: E402
    KIND_REQUIREMENT,
    KIND_SECTION,
    SCHEMA_URL,
    TRACE_REF_PATTERN,
    Bundle,
    Document,
    Item,
    Requirement,
    Section,
    Upstream,
    XReqmd,
    is_trace_ref,
)

SCHEMA_PATH = (
    Path(__file__).resolve().parents[2] / "site" / "static" / "exchange" / "v1" / "schema.json"
)


def published_schema() -> dict:
    return json.loads(SCHEMA_PATH.read_text())


class ItemTest(unittest.TestCase):
    def test_omits_empty_fields(self):
        self.assertEqual(Requirement(key="17").to_dict(), {"kind": "requirement", "key": "17"})

    def test_kind_distinguishes_content_from_structure(self):
        self.assertEqual(Requirement(key="1").to_dict()["kind"], KIND_REQUIREMENT)
        self.assertEqual(Section(title="S").to_dict()["kind"], KIND_SECTION)
        # A bare Item is a requirement: the default kind is the format's
        # "requirement" value, not a mirror of anything Go-side.
        self.assertEqual(Item(key="1").to_dict()["kind"], KIND_REQUIREMENT)

    def test_keeps_numbers_and_false_fields(self):
        req = Requirement(key="17", fields={"line": 12, "imported": False})
        self.assertEqual(req.to_dict()["fields"], {"line": 12, "imported": False})

    def test_maps_to_kebab_case(self):
        req = Requirement(key="42", links=["17"], refs=["SYS-001"])
        got = req.to_dict()
        self.assertEqual(got["links"], ["17"])
        self.assertEqual(got["refs"], ["SYS-001"])

    def test_nested_children_render(self):
        parent = Requirement(key="1", title="Parent")
        parent.children.append(Requirement(key="2", title="Child"))
        got = parent.to_dict()
        self.assertEqual(got["children"][0]["key"], "2")


class DocumentTest(unittest.TestCase):
    def test_requires_key_and_title(self):
        doc = Document(key="brakes", title="Brakes Module")
        got = doc.to_dict()
        self.assertEqual(got["key"], "brakes")
        self.assertEqual(got["title"], "Brakes Module")

    def test_matches_the_go_encoder_for_an_empty_body(self):
        """The wire shape is pinned against the Go encoder's own output.

        The expected string is what `json.Marshal` writes for
        `exchange.Document{Key: "d", Title: "D", Items: []exchange.Item{
        {Kind: "section", Title: "S"}}}` — Go's Document has no `omitempty` on
        `key`/`title` and drops the empty `body`, and Item drops its empty
        `key`. A tag change on either side of the contract fails here.
        """
        doc = Document(key="d", title="D", body="", items=[Section(title="S")])
        want = '{"key":"d","title":"D","items":[{"kind":"section","title":"S"}]}'
        self.assertEqual(json.dumps(doc.to_dict(), separators=(",", ":"), ensure_ascii=False), want)

    def test_key_and_title_survive_when_empty(self):
        """Go's Document declares neither field `omitempty`, so an empty one is
        still emitted; dropping it here would make the two encoders differ."""
        got = Document().to_dict()
        self.assertEqual(list(got), ["key", "title"])
        self.assertEqual(json.dumps(got, separators=(",", ":")), '{"key":"","title":""}')

    def test_x_reqmd_is_namespaced(self):
        doc = Document(
            key="brakes",
            title="Brakes",
            x_reqmd=XReqmd(id_prefix="DOORS-", level="stakeholder-requirements"),
        )
        got = doc.to_dict()
        self.assertEqual(got["x-reqmd"], {"id-prefix": "DOORS-", "level": "stakeholder-requirements"})
        self.assertNotIn("id-prefix", got)

    def test_absent_x_reqmd_is_omitted(self):
        self.assertNotIn("x-reqmd", Document(key="d", title="D").to_dict())

    def test_explicit_empty_requires_trace_from_survives(self):
        """An empty list is the format's "no downstream coverage" opt-out, so it
        must not be dropped like the other empty values."""
        doc = Document(key="d", title="D", x_reqmd=XReqmd(requires_trace_from=[]))
        self.assertEqual(doc.to_dict()["x-reqmd"]["requires-trace-from"], [])
        self.assertNotIn("requires-trace-from", Document(key="d", title="D", x_reqmd=XReqmd()).to_dict().get("x-reqmd", {}))

    def test_upstream_is_a_block(self):
        doc = Document(key="d", title="D", x_reqmd=XReqmd(upstream=Upstream(sources=["sys"])))
        self.assertEqual(doc.to_dict()["x-reqmd"]["upstream"], {"sources": ["sys"]})

    def test_imported_from_round_trips(self):
        """The document-level import origin survives the wire round-trip, and
        an empty one is omitted like the other optional x-reqmd fields."""
        doc = Document(key="d", title="D", x_reqmd=XReqmd(imported_from="00-doors"))
        self.assertEqual(doc.to_dict()["x-reqmd"]["imported-from"], "00-doors")
        self.assertNotIn("imported-from", Document(key="d", title="D", x_reqmd=XReqmd()).to_dict().get("x-reqmd", {}))

    def test_add_is_chainable(self):
        doc = Document(key="d", title="D")
        self.assertIs(doc.add(Requirement(key="1")), doc)
        self.assertEqual(doc.to_dict()["items"][0]["key"], "1")

    def test_add_nests_under_parent_key(self):
        doc = Document(key="d", title="D")
        doc.add(Section(title="Hydraulics"))
        doc.add(Requirement(key="1", title="Brake request"))
        doc.add(Requirement(key="2", title="Pressure"), parent="1")
        items = doc.to_dict()["items"]
        self.assertEqual(len(items), 2)
        self.assertEqual(items[0]["kind"], KIND_SECTION)
        self.assertEqual(items[1]["children"][0]["key"], "2")

    def test_add_resolves_a_parent_added_later(self):
        """A flat source table may list a child before its parent."""
        doc = Document(key="d", title="D")
        doc.add(Requirement(key="2", title="Child"), parent="1")
        doc.add(Requirement(key="1", title="Parent"))
        items = doc.to_dict()["items"]
        self.assertEqual([i["key"] for i in items], ["1"])
        self.assertEqual([c["key"] for c in items[0]["children"]], ["2"])

    def test_add_keeps_sibling_order(self):
        doc = Document(key="d", title="D")
        doc.add(Requirement(key="3", title="Last"), parent="1")
        doc.add(Requirement(key="2", title="First"), parent="1")
        doc.add(Requirement(key="1", title="Parent"))
        children = doc.to_dict()["items"][0]["children"]
        self.assertEqual([c["key"] for c in children], ["3", "2"])

    def test_add_unknown_parent_raises_when_rendered(self):
        doc = Document(key="d", title="D")
        doc.add(Requirement(key="2"), parent="missing")
        with self.assertRaises(KeyError):
            doc.to_dict()

    def test_add_nests_below_the_top_level(self):
        """Parent lookup walks the whole tree, not just the top level."""
        doc = Document(key="d", title="D")
        doc.add(Section(key="chapter", title="Chapter"))
        doc.add(Section(key="sub", title="Sub"), parent="chapter")
        doc.add(Requirement(key="9"), parent="sub")
        chapter = doc.to_dict()["items"][0]
        self.assertEqual(chapter["children"][0]["children"][0]["key"], "9")


class BundleTest(unittest.TestCase):
    def test_declares_the_schema_url(self):
        got = Bundle([Document(key="d", title="D")]).to_dict()
        self.assertEqual(got["$schema"], SCHEMA_URL)

    def test_to_json_is_valid_json(self):
        bundle = Bundle([Document(key="d", title="D").add(Requirement(key="1", title="R"))])
        self.assertEqual(json.loads(bundle.to_json())["documents"][0]["key"], "d")

    def test_write_to_file(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "bundle.json"
            Bundle([Document(key="d", title="D")]).write(str(path))
            self.assertEqual(json.loads(path.read_text())["$schema"], SCHEMA_URL)

    def test_write_to_stdout(self):
        buf = io.StringIO()
        with redirect_stdout(buf):
            Bundle([Document(key="d", title="D")]).write()
        self.assertEqual(json.loads(buf.getvalue())["documents"][0]["key"], "d")


class TraceRefGrammarTest(unittest.TestCase):
    """The grammar exists three times (this package, exchange.TraceRefPattern in
    reqmd-import, and the published schema). Go asserts the first two agree; this
    closes the third copy."""

    def test_pattern_is_the_published_one(self):
        published = published_schema()["$defs"]["item"]["properties"]["refs"]["items"]["pattern"]
        self.assertEqual(TRACE_REF_PATTERN.pattern, published)

    def test_verdicts(self):
        for ref in ("SYS-BRAKE-001", "SYS-001", "DOORS-SYS-001", "SYS-BRAKE-001~2",
                    "brakes/SYS-BRAKE-001", "GOPKG-EXPORT-DRIVE-0f3a2b1"):
            self.assertTrue(is_trace_ref(ref), ref)
        for not_a_ref in ("17", "sys-001", "abc1234", "SYS-BRAKE", "SYS-BRAKE-001 ",
                          " SYS-001", "a/b/SYS-001", "SYS-BRAKE-001\n", ""):
            self.assertFalse(is_trace_ref(not_a_ref), repr(not_a_ref))

    def test_the_schema_pattern_rejects_the_same_strings(self):
        import re

        published = published_schema()["$defs"]["item"]["properties"]["refs"]["items"]["pattern"]
        for ref in ("SYS-BRAKE-001", "SYS-001", "SYS-BRAKE-001~2", "brakes/SYS-BRAKE-001"):
            self.assertTrue(re.fullmatch(published, ref), ref)
        for not_a_ref in ("17", "sys-001", "SYS-BRAKE"):
            self.assertIsNone(re.fullmatch(published, not_a_ref), not_a_ref)


class PublishedSchemaTest(unittest.TestCase):
    """The neutrality proof, runnable without `jsonschema`: every key the builder
    emits is declared by the published schema, and every required key is
    present. A field added to `to_dict()` without a matching schema change fails
    here."""

    def setUp(self):
        self.schema = published_schema()
        self.defs = self.schema["$defs"]

    def assert_declared(self, value: dict, node: dict, where: str) -> dict:
        declared = node.get("properties", {})
        extra = sorted(set(value) - set(declared))
        self.assertFalse(extra, f"{where}: key(s) not in the published schema: {extra}")
        missing = sorted(set(node.get("required", ())) - set(value))
        self.assertFalse(missing, f"{where}: missing required key(s): {missing}")
        return declared

    def check_item(self, item: dict) -> None:
        self.assert_declared(item, self.defs["item"], f"item {item.get('key', '?')!r}")
        if item.get("kind") == KIND_REQUIREMENT:
            for key in ("key", "title"):
                self.assertIn(key, item, f"requirement {item.get('key', '?')!r}")
        for child in item.get("children", ()):
            self.check_item(child)

    def check_bundle(self, bundle: dict) -> None:
        self.assert_declared(bundle, self.schema, "bundle")
        for doc in bundle["documents"]:
            self.assert_declared(doc, self.defs["document"], f"document {doc['key']!r}")
            if "x-reqmd" in doc:
                props = self.assert_declared(doc["x-reqmd"], self.defs["xreqmd"], "x-reqmd")
                if "upstream" in doc["x-reqmd"]:
                    self.assert_declared(doc["x-reqmd"]["upstream"],
                                         props["upstream"], "x-reqmd.upstream")
            for item in doc.get("items", ()):
                self.check_item(item)

    def test_builder_emits_only_published_keys(self):
        doc = Document(
            key="brakes",
            title="Brakes Module",
            body="Module intro.",
            properties={"priority": {"type": "string"}},
            required=["priority"],
            x_reqmd=XReqmd(
                id_prefix="DOORS-",
                level="stakeholder-requirements",
                document_id="SYS",
                upstream=Upstream(sources=["sys-spec"]),
                requires_trace_from=["SYS-001"],
                external=True,
                dir="brakes",
                file="package.md",
            ),
        )
        doc.add(Section(key="h", title="Hydraulics", body="The hydraulic circuit."))
        doc.add(Requirement(key="17", title="Brake request", body="Prose.",
                            fields={"priority": "High"}, status="Approved"))
        doc.add(Requirement(key="42", title="Pressure", links=["17"], refs=["SYS-BRAKE-001"],
                            fields={"priority": "Low"}), parent="17")
        doc.add(Requirement(key="43", title="External", refs=["SYS-BRAKE-001"]), parent="h")
        self.check_bundle(Bundle([doc]).to_dict())

    def test_an_undeclared_key_is_caught(self):
        doc = Document(key="d", title="D").to_dict()
        doc["not-in-the-schema"] = 1
        with self.assertRaises(AssertionError):
            self.assert_declared(doc, self.defs["document"], "document")


class JsonSchemaConformanceTest(unittest.TestCase):
    """Full schema validation, skipped when `jsonschema` is not installed (the
    published-schema walk above is the dependency-free gate)."""

    def setUp(self):
        try:
            import jsonschema  # noqa: F401
        except ImportError:  # pragma: no cover - environment dependent
            self.skipTest("jsonschema not installed")

    def test_generated_bundle_matches_schema(self):
        import jsonschema

        schema = published_schema()
        doc = Document(
            key="brakes",
            title="Brakes Module",
            body="Module intro.",
            properties={"priority": {"type": "string"}},
            required=["priority"],
            x_reqmd=XReqmd(id_prefix="DOORS-", level="stakeholder-requirements", dir="brakes"),
        )
        doc.add(Section(title="Hydraulics", body="The hydraulic circuit."))
        doc.add(Requirement(key="17", title="Brake request", fields={"priority": "High"}))
        doc.add(Requirement(key="42", title="Pressure", status="Approved", links=["17"]), parent="17")
        doc.add(Requirement(key="43", title="External", refs=["SYS-BRAKE-001"]))
        bundle = Bundle([doc]).to_dict()

        jsonschema.validate(bundle, schema)

        # The schema rejects a section that carries fields: sections are
        # structure and never own attributes.
        broken = Bundle(
            [Document(key="d", title="D", items=[Section(title="S", fields={"a": 1})])]
        ).to_dict()
        with self.assertRaises(jsonschema.ValidationError):
            jsonschema.validate(broken, schema)


if __name__ == "__main__":
    unittest.main()
