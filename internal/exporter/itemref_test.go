package exporter

import (
	"strings"
	"testing"

	"github.com/dVoo/reqmd/internal/model"
)

func itemRefHTMLDocs() (source, target model.Document) {
	target = model.Document{
		Path:        "/power",
		SchemaTitle: "Power",
		Properties:  []string{"version"},
		XReqmd:      &model.XReqmd{DocumentID: "power", Type: "power-requirements"},
		Nodes: []*model.Node{{
			Kind:  model.KindRequirement,
			ID:    "POWER-001",
			Title: "Power",
			Attrs: map[string]any{"version": 3},
		}},
	}
	source = model.Document{
		Path:        "/sw",
		SchemaTitle: "Software",
		Properties:  []string{"depends-on", "related"},
		XReqmd:      &model.XReqmd{DocumentID: "sw", Type: "software-requirements"},
		ItemRefFields: []model.ItemRefField{
			{Segments: []string{"depends-on"}, Path: "depends-on"},
			{Segments: []string{"related"}, Path: "related", Array: true},
		},
		Nodes: []*model.Node{{
			Kind:  model.KindRequirement,
			ID:    "SW-001",
			Title: "Software",
			Attrs: map[string]any{
				"depends-on": "power/POWER-001~1",
				"related":    []any{"power/POWER-999"},
			},
		}},
	}
	return source, target
}

func TestHTMLExport_ItemRefForwardLinksAndBacklinks(t *testing.T) {
	source, target := itemRefHTMLDocs()
	g := graphFor(t, target, source)

	var buf strings.Builder
	if err := RenderDocPage(&buf, DocPageSpec{
		Graph:      g,
		Doc:        source,
		Properties: source.Properties,
		ResolveLink: func(id string) string {
			if id == "POWER-001" {
				return "power.html#POWER-001"
			}
			return "sw.html#" + id
		},
	}); err != nil {
		t.Fatalf("RenderDocPage(source): %v", err)
	}
	out := buf.String()
	for _, want := range []string{
		`class="link link--item-ref"`,
		`href="power.html#POWER-001"`,
		`<code>POWER-001</code>`,
		`link__pin--outdated`,
		`~1 → v3`,
		`link--broken`,
		`power/POWER-999`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("source page missing %q", want)
		}
	}

	var back strings.Builder
	if err := RenderDocPage(&back, DocPageSpec{
		Graph:       g,
		Doc:         target,
		Properties:  target.Properties,
		ResolveLink: func(id string) string { return "sw.html#" + id },
	}); err != nil {
		t.Fatalf("RenderDocPage(target): %v", err)
	}
	backOut := back.String()
	for _, want := range []string{
		"Referenced by (depends-on):",
		`href="sw.html#SW-001"`,
		`link--item-ref`,
	} {
		if !strings.Contains(backOut, want) {
			t.Errorf("target page missing %q", want)
		}
	}
}
