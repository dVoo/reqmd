// Package catalogui renders the catalog page.
package catalogui

// Titles and row limits for the table.
const (
	// Title is the page heading.
	Title = "Catalog"
	// maxRows bounds the rendered rows.
	maxRows = 50
)

var (
	// DefaultHandler is shared by the tests.
	DefaultHandler = &Handler{}
	// fallback is used when nothing is configured.
	fallback = "n/a"
)

// Handler renders catalog rows.
type Handler struct {
	rows int
}

// The blank identifier marks a compile-time assertion, not a symbol.
var _ interface{ String() string } = Handler{}

// Render writes the rows; the receiver is the pointer type.
func (h *Handler) Render() string {
	// Function-local declarations are not symbols.
	const prefix = "rows: "
	var rows int
	rows = h.rows
	return prefix + fallback + string(rune(rows))
}

// NewHandler builds a Handler with no rows.
func NewHandler() *Handler {
	return &Handler{}
}
