package exporter

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/dVoo/reqmd/internal/model"
)

// CSV exports document content as comma-separated values. When verdicts
// are set via SetVerdicts, extra columns (Verdict, Verdict Source, Verdict
// Cases) are appended per row.
type CSV struct {
	verdicts map[string]VerdictInfo
}

// SetVerdicts stores verification verdicts for CSV export. When non-nil,
// extra columns (Verdict, Verdict Source, Verdict Cases) are appended to
// the output.
func (c *CSV) SetVerdicts(v map[string]VerdictInfo) {
	c.verdicts = v
}

func (c *CSV) Export(w io.Writer, doc model.Document, propOrder []string) (err error) {
	cw := csv.NewWriter(w)
	// csv.Writer buffers, so a write error only surfaces after Flush. Join it
	// into the returned error: dropping it would report a truncated export as
	// success.
	defer func() {
		cw.Flush()
		if flushErr := cw.Error(); flushErr != nil {
			err = errors.Join(err, fmt.Errorf("flushing CSV: %w", flushErr))
		}
	}()

	// Header: Type, ID, Title, properties..., Body, Rationale, [Verdict, Verdict Source, Verdict Cases]
	hasVerdicts := c.verdicts != nil
	header := make([]string, 0, 4+len(propOrder)+2+3)
	header = append(header, "Type", "ID", "Title")
	header = append(header, propertyColumns(propOrder, hasVerdicts)...)
	header = append(header, "Body", "Rationale")
	if hasVerdicts {
		header = append(header, "Verdict", "Verdict Source", "Verdict Cases")
	}
	if err := cw.Write(header); err != nil {
		return fmt.Errorf("writing CSV header: %w", err)
	}

	// Rows are emitted in document order for every node: requirements and
	// information items (containers + info blocks) alike.
	var writeNode func(n *model.Node) error
	writeNode = func(n *model.Node) error {
		row := make([]string, 0, len(header))
		row = append(row, n.Kind.String())
		if n.Kind == model.KindRequirement {
			row = append(row, n.ID, n.Title)
		} else {
			row = append(row, "", n.Title)
		}
		for _, prop := range propOrder {
			val := ""
			if n.Kind == model.KindRequirement {
				val = model.FormatAttr(n.Attrs[prop])
			}
			row = append(row, val)
		}
		row = append(row, n.Body, n.Rationale)
		if hasVerdicts {
			if v, ok := c.verdicts[n.ID]; ok {
				row = append(row, v.Outcome, v.Source, strings.Join(v.Cases, "; "))
			} else {
				row = append(row, "", "", "")
			}
		}
		if err := cw.Write(row); err != nil {
			return fmt.Errorf("writing CSV row for %s: %w", n.ID, err)
		}
		for _, child := range n.Children {
			if err := writeNode(child); err != nil {
				return err
			}
		}
		return nil
	}
	for _, n := range doc.Nodes {
		if err := writeNode(n); err != nil {
			return err
		}
	}
	return nil
}

// metaColumns are the fixed CSV headers, plus the verdict ones when they are
// active. A schema may declare a property with one of these names.
var metaColumns = map[string]struct{}{
	"Type": {}, "ID": {}, "Title": {}, "Body": {}, "Rationale": {},
	"Verdict": {}, "Verdict Source": {}, "Verdict Cases": {},
}

// propertyColumns renders the user-property headers. Two columns with the same
// header make every consumer's type inference and column selection ambiguous, so
// a property whose name collides with a fixed meta column is qualified with
// `attr:`. Only a colliding property is renamed: the ordinary column set is
// unchanged.
func propertyColumns(propOrder []string, hasVerdicts bool) []string {
	out := make([]string, len(propOrder))
	for i, name := range propOrder {
		if _, collides := metaColumns[name]; !collides {
			out[i] = name
			continue
		}
		if !hasVerdicts && strings.HasPrefix(name, "Verdict") {
			out[i] = name
			continue
		}
		out[i] = "attr:" + name
	}
	return out
}
