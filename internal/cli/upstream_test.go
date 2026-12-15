package cli

import (
	"errors"
	"strings"
	"testing"

	"github.com/dVoo/reqmd/internal/reporter"
)

// TestCheckCmd_UndeclaredUpstreamIgnoreAndSuppress pins the CLI gate: an
// undeclared cross-document trace is an ERROR, --ignore undeclared-upstream
// drops it before the exit code, and reqmd-suppress silences it per item.
func TestCheckCmd_UndeclaredUpstreamIgnoreAndSuppress(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "sys/schema.yaml", variantSchema+"\nx-reqmd:\n  document-id: sys\n  type: system-requirements\n")
	writeFile(t, root, "sys/sys.md", "# System\n\n"+mdReq("SYS-001", "Platform", "status: approved\nvariant: [Base]\n"))
	writeFile(t, root, "sw/schema.yaml", variantSchema+"\nx-reqmd:\n  document-id: sw\n  type: software-requirements\n")
	writeFile(t, root, "sw/sw.md", "# Software\n\n"+mdReq("SW-001", "Client", "status: approved\nvariant: [Base]\ntrace: [sys/SYS-001]\n"))

	out, err := runCmd(t, newCheckCmd(), root)
	if err == nil {
		t.Fatal("expected undeclared-upstream ERROR")
	}
	var exitErr *reporter.ExitCodeError
	if !errors.As(err, &exitErr) || exitErr.Code != 1 {
		t.Fatalf("error = %v, want ExitCodeError{Code: 1}", err)
	}
	if !strings.Contains(out, `traces to SYS-001 (document-id "sys", type "system-requirements"), but document "sw" declares no upstream targets (top boundary)`) {
		t.Errorf("check output missing the top-boundary message:\n%s", out)
	}

	if out, err := runCmd(t, newCheckCmd(), "--ignore", "undeclared-upstream", root); err != nil {
		t.Errorf("--ignore undeclared-upstream should clear the error: %v\n%s", err, out)
	}

	writeFile(t, root, "sw/sw.md", "# Software\n\n"+mdReq("SW-001", "Client", "status: approved\nvariant: [Base]\ntrace: [sys/SYS-001]\nreqmd-suppress: [undeclared-upstream]\n"))
	if out, err := runCmd(t, newCheckCmd(), root); err != nil {
		t.Errorf("reqmd-suppress should silence the finding: %v\n%s", err, out)
	}
}
